package client_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/HBulgat/migration-cli/client"
)

// TestAdminClient_RealServerEndToEnd 直连真实 migration-server 验证登录、全量管理接口与登出撤销。
func TestAdminClient_RealServerEndToEnd(t *testing.T) {
	addr := os.Getenv("TEST_SERVER_ADDR")
	user := os.Getenv("TEST_ADMIN_USER")
	pass := os.Getenv("TEST_ADMIN_PASS")
	if addr == "" || user == "" || pass == "" {
		t.Skip("TEST_SERVER_ADDR / TEST_ADMIN_USER / TEST_ADMIN_PASS not set; skipping real server CLI test")
	}

	c := client.New(addr, "")
	tok, err := c.Login(user, pass)
	if err != nil || tok == "" {
		t.Fatalf("Login failed: tok=%q err=%v", tok, err)
	}
	c.SetToken(tok)

	who, err := c.WhoAmI()
	if err != nil || who["username"] != user {
		t.Fatalf("WhoAmI failed: who=%+v err=%v", who, err)
	}

	key := fmt.Sprintf("cli-e2e-%d", time.Now().UnixNano()%1000000)
	if _, err := c.CreateTask(key, 1, "cli real e2e"); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	defer func() { _ = c.DeleteTask(key) }()

	updated, err := c.UpdateTaskStatus(key, 2)
	if err != nil || int(updated["status"].(float64)) != 2 {
		t.Fatalf("UpdateTaskStatus failed: updated=%+v err=%v", updated, err)
	}

	gr, err := c.CreateGrayRule(key, "PERCENTAGE", "50", true)
	if err != nil || gr["rule_id"] == "" {
		t.Fatalf("CreateGrayRule failed: gr=%+v err=%v", gr, err)
	}
	grID := gr["rule_id"].(string)
	if _, err := c.UpdateGrayRuleEnable(key, grID, false); err != nil {
		t.Fatalf("UpdateGrayRuleEnable failed: %v", err)
	}
	if err := c.DeleteGrayRule(key, grID); err != nil {
		t.Fatalf("DeleteGrayRule failed: %v", err)
	}

	dr, err := c.CreateDiffRule(key, "IGNORE", "$.timestamp", "", 10, true)
	if err != nil || dr["rule_id"] == "" {
		t.Fatalf("CreateDiffRule failed: dr=%+v err=%v", dr, err)
	}
	drID := dr["rule_id"].(string)
	if err := c.DeleteDiffRule(key, drID); err != nil {
		t.Fatalf("DeleteDiffRule failed: %v", err)
	}

	if _, err := c.DiffStatistics(key, "", ""); err != nil {
		t.Fatalf("DiffStatistics failed: %v", err)
	}

	// 登出后原 JWT 必须立即失效
	if err := c.Logout(); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, err := c.WhoAmI(); err == nil {
		t.Fatalf("expected WhoAmI to fail after Logout revoked JWT")
	}
}
