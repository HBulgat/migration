package config_test

import (
	"testing"

	"github.com/HBulgat/migration-server/config"
)

func TestConfig_ValidateSecurityConstraints(t *testing.T) {
	t.Run("rejects weak jwt secret and empty internal token", func(t *testing.T) {
		cfg := &config.Config{}
		cfg.Server.Mode = "all"
		cfg.Auth.Username = "admin"
		cfg.Auth.Password = "pass"
		cfg.Auth.JWTSecret = "short"
		cfg.Auth.InternalToken = ""

		if err := cfg.Validate(); err == nil {
			t.Fatalf("expected Validate to fail for short jwt_secret / empty internal_token")
		}
	})

	t.Run("accepts valid config", func(t *testing.T) {
		cfg := &config.Config{}
		cfg.Server.Mode = "all"
		cfg.Auth.Username = "admin"
		cfg.Auth.Password = "pass"
		cfg.Auth.JWTSecret = "0123456789abcdef0123456789abcdef"
		cfg.Auth.InternalToken = "tok-123"
		cfg.Diff.NoDiffSampleRate = 0.5

		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid config, got %v", err)
		}
	})
}

func TestConfig_LoadPaaSEnvFallback(t *testing.T) {
	t.Setenv("MIGRATION_ADDR", "")
	t.Setenv("PORT", "9090")
	t.Setenv("MIGRATION_MYSQL_DSN", "")
	t.Setenv("MYSQL_HOST", "mysql.zeabur.internal")
	t.Setenv("MYSQL_PORT", "3306")
	t.Setenv("MYSQL_USERNAME", "root")
	t.Setenv("MYSQL_PASSWORD", "secret")
	t.Setenv("MYSQL_DATABASE", "zeabur")
	t.Setenv("MIGRATION_STATIC_DIR", "/app/web")

	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Server.Addr != ":9090" {
		t.Fatalf("expected addr :9090 from PORT env, got %q", cfg.Server.Addr)
	}
	wantDSN := "root:secret@tcp(mysql.zeabur.internal:3306)/zeabur?charset=utf8mb4&parseTime=True&loc=Local"
	if cfg.MySQL.DSN != wantDSN {
		t.Fatalf("expected DSN %q, got %q", wantDSN, cfg.MySQL.DSN)
	}
	if cfg.Server.StaticDir != "/app/web" {
		t.Fatalf("expected StaticDir /app/web, got %q", cfg.Server.StaticDir)
	}
}

func TestConfig_ServiceNameByMode(t *testing.T) {
	cases := []struct {
		mode     string
		override string
		want     string
	}{
		{mode: "admin", want: "bulgat.migration.admin"},
		{mode: "diff", want: "bulgat.migration.diff"},
		{mode: "all", want: "bulgat.migration.admin"},
		{mode: "all", override: "bulgat.migration.custom", want: "bulgat.migration.custom"},
	}
	for _, tc := range cases {
		t.Setenv("MIGRATION_MODE", tc.mode)
		t.Setenv("MIGRATION_SERVICE_NAME", tc.override)
		cfg, err := config.Load("")
		if err != nil {
			t.Fatalf("Load(%s): %v", tc.mode, err)
		}
		if got := cfg.ServiceName(); got != tc.want {
			t.Fatalf("mode=%q override=%q: want service name %q, got %q", tc.mode, tc.override, tc.want, got)
		}
	}
}

func TestConfig_ConsoleURLPriority(t *testing.T) {
	// 1. 未设置 MIGRATION_CONSOLE_URL 时，自动回退到 Render 官方环境变量 RENDER_EXTERNAL_URL
	t.Setenv("MIGRATION_CONSOLE_URL", "")
	t.Setenv("RENDER_EXTERNAL_URL", "https://bulgat-migration.onrender.com")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Alert.ConsoleURL != "https://bulgat-migration.onrender.com" {
		t.Fatalf("expected fallback to RENDER_EXTERNAL_URL, got %q", cfg.Alert.ConsoleURL)
	}

	// 2. 显式设置 MIGRATION_CONSOLE_URL 时优先生效
	t.Setenv("MIGRATION_CONSOLE_URL", "https://custom.migration.dev")
	cfg2, err := config.Load("")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg2.Alert.ConsoleURL != "https://custom.migration.dev" {
		t.Fatalf("expected MIGRATION_CONSOLE_URL override, got %q", cfg2.Alert.ConsoleURL)
	}
}
