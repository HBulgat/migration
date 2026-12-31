package openapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// QueryParam 描述单个 URL Query 参数的 OpenAPI 元信息。
type QueryParam struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

// Operation 描述单个 HTTP 端点的 OpenAPI 3.0.3 运行时元信息。
type Operation struct {
	Method      string
	Path        string
	Tags        []string
	Summary     string
	Description string
	RequireAuth bool
	QueryParams []QueryParam
	RequestBody any
	Response    any
}

// Spec 在进程内存中维护 OpenAPI 3.0.3 文档，完全由运行时路由与 Go 类型反射生成，不依赖任何本地文件。
type Spec struct {
	mu          sync.RWMutex
	title       string
	version     string
	description string
	paths       map[string]map[string]any
	schemas     map[string]map[string]any
	visiting    map[string]bool
	cachedJSON  []byte
	cachedYAML  []byte
}

// NewSpec 创建空的运行时 OpenAPI 3.0.3 规范构建器。
func NewSpec(title, version, description string) *Spec {
	return &Spec{
		title:       title,
		version:     version,
		description: description,
		paths:       make(map[string]map[string]any),
		schemas:     make(map[string]map[string]any),
		visiting:    make(map[string]bool),
	}
}

// Register 将单个 HTTP 端点及其强类型请求/响应结构体登记到内存 OpenAPI 文档中。
func (s *Spec) Register(op Operation) {
	s.mu.Lock()
	defer s.mu.Unlock()

	method := strings.ToLower(strings.TrimSpace(op.Method))
	if method == "" || op.Path == "" {
		return
	}
	if s.paths[op.Path] == nil {
		s.paths[op.Path] = make(map[string]any)
	}

	item := map[string]any{
		"summary": op.Summary,
	}
	if op.Description != "" {
		item["description"] = op.Description
	}
	if len(op.Tags) > 0 {
		item["tags"] = op.Tags
	}
	if op.RequireAuth {
		item["security"] = []map[string][]string{{"BearerAuth": {}}}
	}
	if len(op.QueryParams) > 0 {
		params := make([]map[string]any, 0, len(op.QueryParams))
		for _, qp := range op.QueryParams {
			t := qp.Type
			if t == "" {
				t = "string"
			}
			p := map[string]any{
				"name":     qp.Name,
				"in":       "query",
				"required": qp.Required,
				"schema":   map[string]any{"type": t},
			}
			if qp.Description != "" {
				p["description"] = qp.Description
			}
			params = append(params, p)
		}
		item["parameters"] = params
	}
	if op.RequestBody != nil {
		item["requestBody"] = map[string]any{
			"required": true,
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": s.schemaFor(reflect.TypeOf(op.RequestBody)),
				},
			},
		}
	}

	respSchema := map[string]any{"type": "object"}
	if op.Response != nil {
		respSchema = s.schemaFor(reflect.TypeOf(op.Response))
	}
	item["responses"] = map[string]any{
		"200": map[string]any{
			"description": "OK",
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": respSchema,
				},
			},
		},
	}

	s.paths[op.Path][method] = item
	s.cachedJSON = nil
	s.cachedYAML = nil
}

func (s *Spec) buildDocumentLocked() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       s.title,
			"version":     s.version,
			"description": s.description,
		},
		"paths": s.paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"BearerAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
					"description":  "管理员登录后获取的 Bearer JWT",
				},
			},
			"schemas": s.schemas,
		},
	}
}

// JSON 返回格式化后的 OpenAPI 3.0.3 JSON 字节切片。
func (s *Spec) JSON() ([]byte, error) {
	s.mu.RLock()
	if s.cachedJSON != nil {
		out := s.cachedJSON
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cachedJSON != nil {
		return s.cachedJSON, nil
	}
	raw, err := json.MarshalIndent(s.buildDocumentLocked(), "", "  ")
	if err != nil {
		return nil, err
	}
	s.cachedJSON = raw
	return raw, nil
}

// YAML 返回 OpenAPI 3.0.3 YAML 字节切片。
func (s *Spec) YAML() ([]byte, error) {
	s.mu.RLock()
	if s.cachedYAML != nil {
		out := s.cachedYAML
		s.mu.RUnlock()
		return out, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cachedYAML != nil {
		return s.cachedYAML, nil
	}
	raw, err := yaml.Marshal(s.buildDocumentLocked())
	if err != nil {
		return nil, err
	}
	s.cachedYAML = raw
	return raw, nil
}

var timeType = reflect.TypeOf(time.Time{})

func (s *Spec) schemaFor(t reflect.Type) map[string]any {
	if t == nil {
		return map[string]any{"type": "object"}
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == timeType {
		return map[string]any{"type": "string", "format": "date-time"}
	}

	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{
			"type":  "array",
			"items": s.schemaFor(t.Elem()),
		}
	case reflect.Map:
		return map[string]any{
			"type":                 "object",
			"additionalProperties": s.schemaFor(t.Elem()),
		}
	case reflect.Interface:
		return map[string]any{}
	case reflect.Struct:
		return s.structSchema(t)
	default:
		return map[string]any{"type": "string"}
	}
}

func (s *Spec) structSchema(t reflect.Type) map[string]any {
	name := sanitizeSchemaName(t.Name())
	if name == "" {
		return s.buildStructProps(t)
	}
	if _, exists := s.schemas[name]; !exists && !s.visiting[name] {
		s.visiting[name] = true
		s.schemas[name] = s.buildStructProps(t)
		delete(s.visiting, name)
	}
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

func (s *Spec) buildStructProps(t reflect.Type) map[string]any {
	props := make(map[string]any)
	var required []string

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		jsonTag := f.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}
		fieldName := f.Name
		if jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}
		props[fieldName] = s.schemaFor(f.Type)
		if strings.Contains(f.Tag.Get("binding"), "required") {
			required = append(required, fieldName)
		}
	}

	out := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func sanitizeSchemaName(raw string) string {
	if raw == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"github.com/HBulgat/migration-server/", "",
		"/", "_",
		".", "_",
		"[", "_",
		"]", "",
		"*", "",
		" ", "",
	)
	return replacer.Replace(raw)
}
