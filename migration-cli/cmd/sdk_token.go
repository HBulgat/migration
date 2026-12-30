package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

// registerSDKTokenCommands 注册线上服务 SDK 凭证管理相关的 CLI 子命令。
func registerSDKTokenCommands() {
	stCmd := &cobra.Command{
		Use:   "sdk-token",
		Short: "Manage dedicated SDK tokens for online services",
	}

	stCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all issued SDK tokens (masked prefix only)",
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := newClient().ListSDKTokens()
			if err != nil {
				return err
			}
			return printOutput(list)
		},
	})

	var desc, expiresAt string
	createCmd := &cobra.Command{
		Use:   "create <service_name>",
		Short: "Generate a new SDK token for an online service (prints plaintext once)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().CreateSDKToken(args[0], desc, expiresAt)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	createCmd.Flags().StringVar(&desc, "desc", "", "token description / purpose")
	createCmd.Flags().StringVar(&expiresAt, "expires-at", "", "optional RFC3339 expiration timestamp")
	stCmd.AddCommand(createCmd)

	stCmd.AddCommand(&cobra.Command{
		Use:   "enable <token_id> <true|false>",
		Short: "Enable or disable an SDK token",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := strconv.ParseBool(args[1])
			if err != nil {
				return err
			}
			res, err := newClient().UpdateSDKTokenEnable(args[0], b)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	})

	stCmd.AddCommand(&cobra.Command{
		Use:   "delete <token_id>",
		Short: "Permanently revoke and delete an SDK token",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := newClient().DeleteSDKToken(args[0]); err != nil {
				return err
			}
			return printMessage("Deleted SDK token "+args[0], map[string]any{"deleted": args[0]})
		},
	})

	rootCmd.AddCommand(stCmd)
}
