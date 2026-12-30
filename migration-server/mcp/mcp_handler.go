package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// HandlerDeps 封装 MCP 处理器所需的应用服务与服务元信息（不包含传输层鉴权配置）。
type HandlerDeps struct {
	TaskService     *service.TaskService
	RuleService     *service.RuleService
	AlertService    *service.AlertService
	RecordService   *service.RecordService
	SDKTokenService *service.SDKTokenService
	ServiceName     string
	Version         string
}

const (
	defaultProtocolVersion = "2025-03-26"
	defaultServiceName     = "bulgat.migration.admin"
)

// toolDefinition 描述单个 MCP 工具的名称、参数 Schema 与处理函数。
type toolDefinition struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     func(ctx context.Context, args map[string]any) (any, error)
}

// resourceDefinition 描述单个 MCP 只读资源及其读取器。
type resourceDefinition struct {
	URI         string
	Name        string
	Description string
	MimeType    string
	Reader      func(ctx context.Context) (any, error)
}

// MCPHandler 处理 MCP JSON-RPC 2.0 请求解析、方法分发与工具调用。
type MCPHandler struct {
	deps      HandlerDeps
	tools     []toolDefinition
	toolMap   map[string]toolDefinition
	resources []resourceDefinition
	resMap    map[string]resourceDefinition
}

// NewMCPHandler 创建 MCP JSON-RPC 处理器并注册全部工具与只读资源。
func NewMCPHandler(deps HandlerDeps) *MCPHandler {
	if deps.ServiceName == "" {
		deps.ServiceName = defaultServiceName
	}
	if deps.Version == "" {
		deps.Version = "2.0.0"
	}
	h := &MCPHandler{
		deps:    deps,
		toolMap: make(map[string]toolDefinition),
		resMap:  make(map[string]resourceDefinition),
	}
	h.registerTaskTools()
	h.registerGrayRuleTools()
	h.registerDiffRuleTools()
	h.registerRecordTools()
	h.registerAlertRuleTools()
	h.registerAlertTemplateTools()
	h.registerSDKTokenTools()
	h.registerAllResources()
	return h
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

func (h *MCPHandler) addTool(t toolDefinition) {
	h.tools = append(h.tools, t)
	h.toolMap[t.Name] = t
}

func (h *MCPHandler) addResource(r resourceDefinition) {
	h.resources = append(h.resources, r)
	h.resMap[r.URI] = r
}

// HandlePost 接收 Streamable HTTP POST /mcp 请求并返回 JSON-RPC 2.0 响应。
func (h *MCPHandler) HandlePost(c *gin.Context) {
	var req jsonRPCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32700, Message: "parse error: " + err.Error()},
		})
		return
	}

	// JSON-RPC 通知无 ID，按 Streamable HTTP 规范返回 202 Accepted 空体。
	if (len(req.ID) == 0 || string(req.ID) == "null") && strings.HasPrefix(req.Method, "notifications/") {
		c.Status(http.StatusAccepted)
		return
	}

	resp := h.dispatch(c.Request.Context(), req)
	c.JSON(http.StatusOK, resp)
}

func (h *MCPHandler) dispatch(ctx context.Context, req jsonRPCRequest) jsonRPCResponse {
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
					"name":    h.deps.ServiceName,
					"version": h.deps.Version,
				},
			},
		}

	case "ping":
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}

	case "tools/list":
		list := make([]map[string]any, 0, len(h.tools))
		for _, t := range h.tools {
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
		tool, ok := h.toolMap[params.Name]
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
		list := make([]map[string]any, 0, len(h.resources))
		for _, r := range h.resources {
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
		res, ok := h.resMap[params.URI]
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
