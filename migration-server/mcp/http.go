package mcp

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const defaultProtocolVersion = "2025-03-26"

// Deps holds the in-process dependencies injected into the MCP HTTP server.
type Deps struct {
	ConfigStore    configstore.Store
	RecordStore    recordstore.Store
	DiffEngine     *diff.Engine
	TokenBlacklist *middleware.TokenBlacklist
	JWTSecret      string
	InternalToken  string
	Version        string
}

type toolDefinition struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     func(ctx context.Context, args map[string]any) (any, error)
}

type resourceDefinition struct {
	URI         string
	Name        string
	Description string
	MimeType    string
	Reader      func(ctx context.Context) (any, error)
}

type server struct {
	deps      Deps
	tools     []toolDefinition
	toolMap   map[string]toolDefinition
	resources []resourceDefinition
	resMap    map[string]resourceDefinition
}

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

// RegisterHTTP mounts the Streamable HTTP MCP endpoint at POST /mcp.
func RegisterHTTP(r *gin.Engine, deps Deps) {
	if deps.Version == "" {
		deps.Version = "2.0.0"
	}
	srv := &server{
		deps:    deps,
		toolMap: make(map[string]toolDefinition),
		resMap:  make(map[string]resourceDefinition),
	}
	srv.registerAllTools()
	srv.registerAllResources()

	authMw := mcpAuthMiddleware(deps.JWTSecret, deps.InternalToken, deps.TokenBlacklist)

	r.POST("/mcp", authMw, srv.handlePost)
	r.GET("/mcp", authMw, func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "use POST /mcp for MCP JSON-RPC requests"})
	})
}

func mcpAuthMiddleware(jwtSecret, internalToken string, blacklist *middleware.TokenBlacklist) gin.HandlerFunc {
	key := []byte(jwtSecret)
	return func(c *gin.Context) {
		// 1. Check X-Internal-Token
		if tok := c.GetHeader("X-Internal-Token"); tok != "" && internalToken != "" {
			if subtle.ConstantTimeCompare([]byte(tok), []byte(internalToken)) == 1 {
				c.Next()
				return
			}
		}

		// 2. Check Authorization: Bearer <jwt>
		auth := c.GetHeader("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			raw := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			if blacklist == nil || !blacklist.IsRevoked(raw) {
				parsed, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, jwt.ErrSignatureInvalid
					}
					return key, nil
				})
				if err == nil && parsed.Valid {
					c.Next()
					return
				}
			}
		}

		c.Header("WWW-Authenticate", `Bearer realm="migration-mcp"`)
		c.AbortWithStatusJSON(http.StatusUnauthorized, jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32001, Message: "unauthorized: provide Authorization: Bearer <jwt> or X-Internal-Token"},
		})
	}
}

func (s *server) addTool(t toolDefinition) {
	s.tools = append(s.tools, t)
	s.toolMap[t.Name] = t
}

func (s *server) addResource(r resourceDefinition) {
	s.resources = append(s.resources, r)
	s.resMap[r.URI] = r
}

func (s *server) handlePost(c *gin.Context) {
	var req jsonRPCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32700, Message: "parse error: " + err.Error()},
		})
		return
	}

	// JSON-RPC notifications have no ID and receive 202 Accepted with empty body per Streamable HTTP spec.
	if (len(req.ID) == 0 || string(req.ID) == "null") && strings.HasPrefix(req.Method, "notifications/") {
		c.Status(http.StatusAccepted)
		return
	}

	resp := s.dispatch(c.Request.Context(), req)
	c.JSON(http.StatusOK, resp)
}

func (s *server) dispatch(ctx context.Context, req jsonRPCRequest) jsonRPCResponse {
	switch req.Method {
	case "initialize":
		proto := defaultProtocolVersion
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 && json.Unmarshal(req.Params, &p) == nil && p.ProtocolVersion != "" {
			proto = p.ProtocolVersion
		}
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": proto,
				"capabilities": map[string]any{
					"tools":     map[string]any{"listChanged": false},
					"resources": map[string]any{"subscribe": false, "listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "bulgat.migration.admin",
					"version": s.deps.Version,
				},
			},
		}

	case "ping":
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}

	case "tools/list":
		list := make([]map[string]any, 0, len(s.tools))
		for _, t := range s.tools {
			list = append(list, map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"inputSchema": t.InputSchema,
			})
		}
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": list}}

	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		tool, ok := s.toolMap[params.Name]
		if !ok {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  toolErrorResult(fmt.Sprintf("unknown tool: %s", params.Name)),
			}
		}
		if params.Arguments == nil {
			params.Arguments = map[string]any{}
		}
		data, err := tool.Handler(ctx, params.Arguments)
		if err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  toolErrorResult(err.Error()),
			}
		}
		pretty, _ := json.MarshalIndent(data, "", "  ")
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": string(pretty)},
				},
				"isError": false,
			},
		}

	case "resources/list":
		list := make([]map[string]any, 0, len(s.resources))
		for _, r := range s.resources {
			list = append(list, map[string]any{
				"uri":         r.URI,
				"name":        r.Name,
				"description": r.Description,
				"mimeType":    r.MimeType,
			})
		}
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"resources": list}}

	case "resources/read":
		var params struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		res, ok := s.resMap[params.URI]
		if !ok {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32002, Message: "resource not found: " + params.URI},
			}
		}
		data, err := res.Reader(ctx)
		if err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &jsonRPCError{Code: -32603, Message: err.Error()},
			}
		}
		pretty, _ := json.MarshalIndent(data, "", "  ")
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"contents": []map[string]any{
					{
						"uri":      res.URI,
						"mimeType": res.MimeType,
						"text":     string(pretty),
					},
				},
			},
		}

	default:
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &jsonRPCError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func toolErrorResult(msg string) map[string]any {
	return map[string]any{
		"content": []map[string]any{
			{"type": "text", "text": msg},
		},
		"isError": true,
	}
}
