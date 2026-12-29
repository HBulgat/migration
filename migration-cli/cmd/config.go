package cmd

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

// SavedConfig represents the local CLI configuration persisted in ~/.migration/config.json.
type SavedConfig struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

func normalizeConfigKey(key string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "url", "base_url", "baseurl", "server":
		return "url", nil
	case "token":
		return "token", nil
	default:
		return "", fmt.Errorf("unknown config key %q (supported: url, token)", key)
	}
}

func SetConfigKV(key, value string) error {
	norm, err := normalizeConfigKey(key)
	if err != nil {
		return err
	}
	cfg := loadSavedConfig()
	switch norm {
	case "url":
		trimmed := strings.TrimRight(strings.TrimSpace(value), "/")
		u, err := url.Parse(trimmed)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("invalid url %q (expected http:// or https://)", value)
		}
		cfg.Server = trimmed
	case "token":
		cfg.Token = strings.TrimSpace(value)
	}
	return saveConfig(cfg)
}

func GetConfigValue(key string) (string, error) {
	norm, err := normalizeConfigKey(key)
	if err != nil {
		return "", err
	}
	cfg := loadSavedConfig()
	switch norm {
	case "url":
		return cfg.Server, nil
	case "token":
		return cfg.Token, nil
	default:
		return "", nil
	}
}

func UnsetConfigKey(key string) error {
	norm, err := normalizeConfigKey(key)
	if err != nil {
		return err
	}
	cfg := loadSavedConfig()
	switch norm {
	case "url":
		cfg.Server = ""
	case "token":
		cfg.Token = ""
	}
	return saveConfig(cfg)
}

func registerConfigCommands() {
	var listFlag bool
	var unsetKey string
	var showToken bool

	cfgCmd := &cobra.Command{
		Use:   "config [key[=value] | key value]",
		Short: "Get and set CLI options (git config style: url, token)",
		Example: `  migration config url=http://127.0.0.1:8080
  migration config url http://127.0.0.1:8080
  migration config url
  migration config --list
  migration config --unset url`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if listFlag {
				cfg := loadSavedConfig()
				tok := ""
				if cfg.Token != "" {
					if showToken {
						tok = cfg.Token
					} else {
						tok = "*** (set)"
					}
				}
				if flagJSON {
					return printOutput(map[string]any{
						"config_file": configFilePath(),
						"url":         cfg.Server,
						"token":       tok,
					})
				}
				fmt.Printf("url=%s\n", cfg.Server)
				if tok != "" {
					fmt.Printf("token=%s\n", tok)
				}
				return nil
			}

			if unsetKey != "" {
				if err := UnsetConfigKey(unsetKey); err != nil {
					return err
				}
				return printMessage("unset "+unsetKey, map[string]any{"unset": unsetKey})
			}

			if len(args) == 0 {
				return cmd.Help()
			}

			// Form 1: migration config url=http://...
			if len(args) == 1 && strings.Contains(args[0], "=") {
				parts := strings.SplitN(args[0], "=", 2)
				if err := SetConfigKV(parts[0], parts[1]); err != nil {
					return err
				}
				val, _ := GetConfigValue(parts[0])
				return printMessage(parts[0]+"="+val, map[string]any{parts[0]: val})
			}

			// Form 2: migration config url (get)
			if len(args) == 1 {
				val, err := GetConfigValue(args[0])
				if err != nil {
					return err
				}
				if flagJSON {
					return printOutput(map[string]any{args[0]: val})
				}
				fmt.Println(val)
				return nil
			}

			// Form 3: migration config url http://... (set)
			if err := SetConfigKV(args[0], args[1]); err != nil {
				return err
			}
			val, _ := GetConfigValue(args[0])
			return printMessage(args[0]+"="+val, map[string]any{args[0]: val})
		},
	}

	cfgCmd.Flags().BoolVarP(&listFlag, "list", "l", false, "list all config entries")
	cfgCmd.Flags().StringVar(&unsetKey, "unset", "", "remove a config entry (url|token)")
	cfgCmd.Flags().BoolVar(&showToken, "show-token", false, "show raw token in --list output")

	rootCmd.AddCommand(cfgCmd)
}
