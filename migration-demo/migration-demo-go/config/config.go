package config

import "os"

type AppConfig struct {
	Port          string
	ServerAddr    string
	InternalToken string
}

func Load() AppConfig {
	return AppConfig{
		Port:          envOr("DEMO_GO_PORT", "9001"),
		ServerAddr:    envOr("MIGRATION_SERVER_ADDR", "http://127.0.0.1:8080"),
		InternalToken: envOr("MIGRATION_INTERNAL_TOKEN", "MIGRATION_DEFAULT_SDK_TOKEN"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
