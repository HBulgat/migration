package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HBulgat/migration-cli/client"
)

func TestAdminClient_LoginTaskAndStats(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/challenge":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200, "message": "success",
				"data": map[string]any{"nonce": "nonce-123", "expires_in": 60},
			})
		case "/api/v1/auth/login":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, hasPlain := body["password"]; hasPlain {
				t.Errorf("CLI login must not send plaintext password")
			}
			if body["nonce"] != "nonce-123" || body["password_hash"] == "" {
				t.Errorf("expected nonce and password_hash, got %+v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200, "message": "success",
				"data": map[string]any{"token": "jwt-xyz", "username": "admin", "display_name": "Admin"},
			})
		case "/api/v1/migration_task/list_all":
			if r.Header.Get("Authorization") != "Bearer jwt-xyz" {
				_ = json.NewEncoder(w).Encode(map[string]any{"code": 401, "message": "unauthorized"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200, "message": "success",
				"data": []map[string]any{{"migration_key": "order-detail-query", "status": 2}},
			})
		case "/api/v1/migration_task/update_status":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200, "message": "success",
				"data": map[string]any{"migration_key": "order-detail-query", "status": 5},
			})
		case "/api/v1/diff_record/statistics":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 200, "message": "success",
				"data": map[string]any{"total_count": 19, "diff_count": 11, "diff_rate": 0.57},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := client.New(srv.URL, "")
	tok, err := c.Login("admin", "admin123")
	if err != nil || tok != "jwt-xyz" {
		t.Fatalf("Login failed: tok=%q err=%v", tok, err)
	}
	c.SetToken(tok)

	tasks, err := c.ListTasks()
	if err != nil || len(tasks) != 1 || tasks[0]["migration_key"] != "order-detail-query" {
		t.Fatalf("ListTasks failed: tasks=%+v err=%v", tasks, err)
	}

	updated, err := c.UpdateTaskStatus("order-detail-query", 5)
	if err != nil || updated["status"].(float64) != 5 {
		t.Fatalf("UpdateTaskStatus failed: updated=%+v err=%v", updated, err)
	}

	stats, err := c.DiffStatistics("order-detail-query", "", "")
	if err != nil || stats["total_count"].(float64) != 19 {
		t.Fatalf("DiffStatistics failed: stats=%+v err=%v", stats, err)
	}
}

func TestAdminClient_FullEndpointCoverage(t *testing.T) {
	called := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called[r.Method+" "+r.URL.Path] = true
		switch r.URL.Path {
		case "/api/v1/auth/logout",
			"/api/v1/alert-rules/delete":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "message": "success", "data": true})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "message": "success", "data": map[string]any{"ok": true}})
		}
	}))
	defer srv.Close()

	c := client.New(srv.URL, "tok")

	if err := c.Logout(); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, err := c.ListTasksPage("order", 1, 20); err != nil {
		t.Fatalf("ListTasksPage failed: %v", err)
	}
	if _, err := c.UpdateTask("k1", 3, "desc"); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	if _, err := c.UpdateGrayRule("k1", "gr-1", "PERCENTAGE", "50", true); err != nil {
		t.Fatalf("UpdateGrayRule failed: %v", err)
	}
	if _, err := c.UpdateGrayRuleEnable("k1", "gr-1", false); err != nil {
		t.Fatalf("UpdateGrayRuleEnable failed: %v", err)
	}
	if _, err := c.UpdateDiffRule("k1", "dr-1", "IGNORE", "$.meta.*", "", 10, true); err != nil {
		t.Fatalf("UpdateDiffRule failed: %v", err)
	}
	if _, err := c.UpdateDiffRuleEnable("k1", "dr-1", false); err != nil {
		t.Fatalf("UpdateDiffRuleEnable failed: %v", err)
	}
	if _, err := c.CreateAlertRule("k1", "alert1", "FEISHU", "tpl1", []string{"https://hook"}, true); err != nil {
		t.Fatalf("CreateAlertRule failed: %v", err)
	}
	if _, err := c.UpdateAlertRule("k1", "ar-1", "alert1", "FEISHU", "tpl1", []string{"https://hook"}, false); err != nil {
		t.Fatalf("UpdateAlertRule failed: %v", err)
	}
	if _, err := c.UpdateAlertRuleEnable("k1", "ar-1", true); err != nil {
		t.Fatalf("UpdateAlertRuleEnable failed: %v", err)
	}
	if err := c.DeleteAlertRule("k1", "ar-1"); err != nil {
		t.Fatalf("DeleteAlertRule failed: %v", err)
	}
	if _, err := c.CreateAlertTemplate("tpl1", "Tpl", "FEISHU", `{}`); err != nil {
		t.Fatalf("CreateAlertTemplate failed: %v", err)
	}
	if _, err := c.UpdateAlertTemplate("tpl1", "Tpl2", "FEISHU", `{}`); err != nil {
		t.Fatalf("UpdateAlertTemplate failed: %v", err)
	}

	expected := []string{
		"POST /api/v1/auth/logout",
		"GET /api/v1/migration_task/list",
		"POST /api/v1/migration_task/update",
		"POST /api/v1/gray_rule/update",
		"POST /api/v1/gray_rule/update_enable",
		"POST /api/v1/diff_rule/update",
		"POST /api/v1/diff_rule/update_enable",
		"POST /api/v1/alert-rules/create",
		"POST /api/v1/alert-rules/update",
		"POST /api/v1/alert-rules/update-enable",
		"POST /api/v1/alert-rules/delete",
		"POST /api/v1/alert-templates/create",
		"POST /api/v1/alert-templates/update",
	}
	for _, ep := range expected {
		if !called[ep] {
			t.Fatalf("expected endpoint %q to be called", ep)
		}
	}
}
