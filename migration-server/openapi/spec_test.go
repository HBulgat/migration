package openapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/openapi"
	"gopkg.in/yaml.v3"
)

type sampleReq struct {
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	Secret      string     `json:"-"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func TestSpec_RuntimeReflectionAndExport(t *testing.T) {
	spec := openapi.NewSpec("Test API", "2.0.0", "Runtime OpenAPI 3.0.3")
	spec.Register(openapi.Operation{
		Method:      http.MethodPost,
		Path:        "/api/v1/sdk_token/create",
		Tags:        []string{"sdk_token"},
		Summary:     "签发 SDK 凭证",
		RequireAuth: true,
		RequestBody: sampleReq{},
		Response:    model.Result[model.SDKTokenCreateResult]{},
	})
	spec.Register(openapi.Operation{
		Method:      http.MethodGet,
		Path:        "/api/v1/migration_task/list",
		Tags:        []string{"migration_task"},
		Summary:     "分页查询任务",
		RequireAuth: true,
		QueryParams: []openapi.QueryParam{
			{Name: "migration_key", Type: "string", Description: "关键词过滤"},
			{Name: "page", Type: "integer", Description: "页码"},
		},
		Response: model.Result[model.PageData[model.MigrationTask]]{},
	})

	rawJSON, err := spec.JSON()
	if err != nil {
		t.Fatalf("spec.JSON() failed: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(rawJSON, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["openapi"] != "3.0.3" {
		t.Fatalf("expected openapi 3.0.3, got %v", doc["openapi"])
	}

	paths := doc["paths"].(map[string]any)
	if _, ok := paths["/api/v1/sdk_token/create"]; !ok {
		t.Fatalf("missing /api/v1/sdk_token/create in paths")
	}

	// 验证 components.schemas 中包含 sampleReq，且忽略 json:"-" 字段，标记 required=["name"]
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	reqSchema, ok := schemas["sampleReq"].(map[string]any)
	if !ok {
		t.Fatalf("expected sampleReq in components.schemas, got keys: %v", schemas)
	}
	props := reqSchema["properties"].(map[string]any)
	if _, hasSecret := props["Secret"]; hasSecret {
		t.Fatalf("expected json:\"-\" field Secret to be excluded")
	}
	if _, hasExp := props["expires_at"]; !hasExp {
		t.Fatalf("expected expires_at field in sampleReq schema")
	}
	reqs := reqSchema["required"].([]any)
	if len(reqs) != 1 || reqs[0] != "name" {
		t.Fatalf("expected required=[name], got %v", reqs)
	}

	// 验证 YAML 输出同样合法
	rawYAML, err := spec.YAML()
	if err != nil {
		t.Fatalf("spec.YAML() failed: %v", err)
	}
	var yamlDoc map[string]any
	if err := yaml.Unmarshal(rawYAML, &yamlDoc); err != nil {
		t.Fatalf("invalid YAML: %v", err)
	}
	if yamlDoc["openapi"] != "3.0.3" {
		t.Fatalf("expected openapi 3.0.3 in YAML, got %v", yamlDoc["openapi"])
	}
}
