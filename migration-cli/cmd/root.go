package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/HBulgat/migration-cli/client"
	"github.com/spf13/cobra"
)

var (
	flagServer string
	flagToken  string
	flagJSON   bool
)

var rootCmd = &cobra.Command{
	Use:   "migration",
	Short: "CLI for managing the Migration platform (tasks, gray rules, diff rules, records, alerts)",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagServer, "server", "", "migration-server base URL (env: MIGRATION_SERVER_URL)")
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "JWT bearer token (env: MIGRATION_TOKEN)")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "output structured JSON (ideal for Agents & scripts)")

	registerAuthCommands()
	registerConfigCommands()
	registerTaskCommands()
	registerGrayCommands()
	registerDiffRuleCommands()
	registerRecordCommands()
	registerAlertCommands()
	registerSDKTokenCommands()
	registerVersionCommand()
}

func configFilePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".migration", "config.json")
}

func loadSavedConfig() SavedConfig {
	var cfg SavedConfig
	raw, err := os.ReadFile(configFilePath())
	if err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	return cfg
}

func saveConfig(cfg SavedConfig) error {
	p := configFilePath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, raw, 0o600)
}

func newClient() *client.Client {
	saved := loadSavedConfig()
	server := flagServer
	if server == "" {
		server = os.Getenv("MIGRATION_SERVER_URL")
	}
	if server == "" {
		server = saved.Server
	}
	if server == "" {
		server = "http://127.0.0.1:8080"
	}

	token := flagToken
	if token == "" {
		token = os.Getenv("MIGRATION_TOKEN")
	}
	if token == "" {
		token = saved.Token
	}
	return client.New(server, token)
}

func printOutput(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func printMessage(msg string, data any) error {
	if flagJSON {
		return printOutput(data)
	}
	fmt.Println(msg)
	return nil
}
