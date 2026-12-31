package admin_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestOpenAPISpec_RuntimeInMemoryComplete 验证纯内存运行时生成的 OpenAPI 3.0.3 文档覆盖全部 36 个管理端端点。
func TestOpenAPISpec_RuntimeInMemoryComplete(t *testing.T) {
	r := setupAdminRouter(t)

	// 1. 公开访问 /openapi.json（无需 JWT，无需本地文件）
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /openapi.json, got %d: %s", w.Code, w.Body.String())
	}

	var doc struct {
		OpenAPI    string                    `json:"openapi"`
		Paths      map[string]map[string]any `json:"paths"`
		Components struct {
			Schemas         map[string]any `json:"schemas"`
			SecuritySchemes map[string]any `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatalf("invalid openapi.json: %v", err)
	}
	if doc.OpenAPI != "3.0.3" {
		t.Fatalf("expected openapi 3.0.3, got %q", doc.OpenAPI)
	}
	if len(doc.Paths) != 36 {
		t.Fatalf("expected 36 runtime admin API paths, got %d", len(doc.Paths))
	}
	if _, ok := doc.Components.SecuritySchemes["BearerAuth"]; !ok {
		t.Fatalf("expected BearerAuth security scheme")
	}

	requiredPaths := []string{
		"/api/v1/auth/challenge",
		"/api/v1/auth/login",
		"/api/v1/migration_task/create",
		"/api/v1/gray_rule/create",
		"/api/v1/diff_rule/create",
		"/api/v1/diff_record/statistics",
		"/api/v1/alert-rules/create",
		"/api/v1/alert-templates/create",
		"/api/v1/sdk_token/create",
		"/api/v1/sdk_token/list",
	}
	for _, p := range requiredPaths {
		if _, ok := doc.Paths[p]; !ok {
			t.Fatalf("missing required path %q in runtime /openapi.json", p)
		}
	}

	// 2. 公开访问 /openapi.yaml
	wy := httptest.NewRecorder()
	r.ServeHTTP(wy, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
	if wy.Code != http.StatusOK {
		t.Fatalf("expected 200 from /openapi.yaml, got %d", wy.Code)
	}
	var yamlDoc map[string]any
	if err := yaml.Unmarshal(wy.Body.Bytes(), &yamlDoc); err != nil || yamlDoc["openapi"] != "3.0.3" {
		t.Fatalf("invalid openapi.yaml: err=%v doc=%v", err, yamlDoc["openapi"])
	}
}
