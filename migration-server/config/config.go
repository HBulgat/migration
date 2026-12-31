package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ServiceNameAdmin = "bulgat.migration.admin"
	ServiceNameDiff  = "bulgat.migration.diff"
)

type Config struct {
	Server struct {
		Addr                   string `yaml:"addr"`
		Mode                   string `yaml:"mode"` // all | admin | diff
		ServiceName            string `yaml:"service_name"`
		StaticDir              string `yaml:"static_dir"`
		OpenAPIRateLimitPerMin int    `yaml:"openapi_rate_limit_per_min"`
	} `yaml:"server"`

	MySQL struct {
		DSN             string `yaml:"dsn"`
		MaxOpenConns    int    `yaml:"max_open_conns"`
		MaxIdleConns    int    `yaml:"max_idle_conns"`
		UseMemoryStore  bool   `yaml:"use_memory_store"`
		ConfigCacheTTL  int    `yaml:"config_cache_ttl_seconds"`
		RecordRetention int    `yaml:"record_retention_days"`
	} `yaml:"mysql"`

	Auth struct {
		Username          string `yaml:"username"`
		Password          string `yaml:"password"`
		DisplayName       string `yaml:"display_name"`
		JWTSecret         string `yaml:"jwt_secret"`
		JWTExpirationHour int    `yaml:"jwt_expiration_hours"`
		InternalToken     string `yaml:"internal_token"`
	} `yaml:"auth"`

	Alert struct {
		MaxPerMinute int    `yaml:"max_per_minute"`
		ConsoleURL   string `yaml:"console_url"`
	} `yaml:"alert"`

	Diff struct {
		NoDiffSampleRate float64 `yaml:"no_diff_sample_rate"`
	} `yaml:"diff"`
}

func Load(path string) (*Config, error) {
	cfg := &Config{}
	cfg.Server.Addr = ":8080"
	cfg.Server.Mode = "all"
	cfg.Server.OpenAPIRateLimitPerMin = 30
	cfg.MySQL.MaxOpenConns = 20
	cfg.MySQL.MaxIdleConns = 10
	cfg.MySQL.ConfigCacheTTL = 10
	cfg.MySQL.RecordRetention = 30
	cfg.Auth.DisplayName = "System Administrator"
	cfg.Auth.JWTExpirationHour = 24
	cfg.Alert.MaxPerMinute = 10
	cfg.Diff.NoDiffSampleRate = 1.0

	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		if err := yaml.Unmarshal(raw, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
	}

	applyEnv(&cfg.Server.Addr, "MIGRATION_ADDR")
	if os.Getenv("MIGRATION_ADDR") == "" {
		if port := os.Getenv("PORT"); port != "" {
			cfg.Server.Addr = ":" + port
		}
	}
	applyEnv(&cfg.Server.Mode, "MIGRATION_MODE")
	applyEnv(&cfg.Server.ServiceName, "MIGRATION_SERVICE_NAME")
	applyEnv(&cfg.Server.StaticDir, "MIGRATION_STATIC_DIR")
	if v := os.Getenv("MIGRATION_OPENAPI_RATE_LIMIT_PER_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Server.OpenAPIRateLimitPerMin = n
		}
	}
	applyEnv(&cfg.MySQL.DSN, "MIGRATION_MYSQL_DSN")
	if cfg.MySQL.DSN == "" {
		if host := os.Getenv("MYSQL_HOST"); host != "" {
			port := os.Getenv("MYSQL_PORT")
			if port == "" {
				port = "3306"
			}
			user := os.Getenv("MYSQL_USERNAME")
			if user == "" {
				user = os.Getenv("MYSQL_USER")
			}
			if user == "" {
				user = "root"
			}
			pass := os.Getenv("MYSQL_PASSWORD")
			dbName := os.Getenv("MYSQL_DATABASE")
			if dbName == "" {
				dbName = "zeabur"
			}
			cfg.MySQL.DSN = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, pass, host, port, dbName)
		}
	}
	applyEnv(&cfg.Auth.Username, "MIGRATION_AUTH_USERNAME")
	applyEnv(&cfg.Auth.Password, "MIGRATION_AUTH_PASSWORD")
	applyEnv(&cfg.Auth.JWTSecret, "MIGRATION_AUTH_JWT_SECRET")
	applyEnv(&cfg.Auth.InternalToken, "MIGRATION_AUTH_INTERNAL_TOKEN")
	applyEnv(&cfg.Alert.ConsoleURL, "RENDER_EXTERNAL_URL")
	applyEnv(&cfg.Alert.ConsoleURL, "MIGRATION_CONSOLE_URL")
	if v := os.Getenv("MIGRATION_USE_MEMORY_STORE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.MySQL.UseMemoryStore = b
		}
	}
	if v := os.Getenv("MIGRATION_NO_DIFF_SAMPLE_RATE"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			cfg.Diff.NoDiffSampleRate = f
		}
	}

	return cfg, nil
}

// Validate 在启动时校验必填的安全配置与运行参数约束。
func (c *Config) Validate() error {
	mode := c.Server.Mode
	if mode != "all" && mode != "admin" && mode != "diff" {
		return fmt.Errorf("invalid server.mode %q (expected all|admin|diff)", mode)
	}
	if mode == "all" || mode == "admin" {
		if c.Auth.Username == "" || c.Auth.Password == "" {
			return fmt.Errorf("auth.username and auth.password must not be empty")
		}
		if len(c.Auth.JWTSecret) < 32 {
			return fmt.Errorf("auth.jwt_secret must be at least 32 bytes")
		}
	}
	if c.Auth.InternalToken == "" {
		return fmt.Errorf("auth.internal_token must not be empty")
	}
	if c.Diff.NoDiffSampleRate < 0 || c.Diff.NoDiffSampleRate > 1 {
		return fmt.Errorf("diff.no_diff_sample_rate must be within [0, 1]")
	}
	return nil
}

// ServiceName 根据运行模式解析标准服务名，除非通过环境变量显式覆盖。
func (c *Config) ServiceName() string {
	if c.Server.ServiceName != "" {
		return c.Server.ServiceName
	}
	if c.Server.Mode == "diff" {
		return ServiceNameDiff
	}
	return ServiceNameAdmin
}

func (c *Config) CacheTTL() time.Duration {
	if c.MySQL.ConfigCacheTTL <= 0 {
		return 10 * time.Second
	}
	return time.Duration(c.MySQL.ConfigCacheTTL) * time.Second
}

func applyEnv(dst *string, key string) {
	if v := os.Getenv(key); v != "" {
		*dst = v
	}
}
