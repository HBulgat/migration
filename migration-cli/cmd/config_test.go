package cmd_test

import (
	"testing"

	"github.com/HBulgat/migration-cli/cmd"
)

func TestGitStyleConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	// 1. key=value syntax: migration config url=https://a.example.com/
	if err := cmd.SetConfigKV("url", "https://a.example.com/"); err != nil {
		t.Fatalf("SetConfigKV url failed: %v", err)
	}
	got, err := cmd.GetConfigValue("url")
	if err != nil || got != "https://a.example.com" {
		t.Fatalf("expected https://a.example.com, got %q err=%v", got, err)
	}

	// 2. alias base_url also reads/writes the same server URL
	if err := cmd.SetConfigKV("base_url", "http://127.0.0.1:8080"); err != nil {
		t.Fatalf("SetConfigKV base_url failed: %v", err)
	}
	got2, err := cmd.GetConfigValue("url")
	if err != nil || got2 != "http://127.0.0.1:8080" {
		t.Fatalf("expected http://127.0.0.1:8080, got %q err=%v", got2, err)
	}

	// 3. unset removes value
	if err := cmd.UnsetConfigKey("url"); err != nil {
		t.Fatalf("UnsetConfigKey failed: %v", err)
	}
	after, err := cmd.GetConfigValue("url")
	if err != nil || after != "" {
		t.Fatalf("expected empty url after unset, got %q err=%v", after, err)
	}
}
