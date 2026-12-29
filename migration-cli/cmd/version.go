package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func registerVersionCommand() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print migration CLI version information",
		RunE: func(cmd *cobra.Command, args []string) error {
			info := map[string]string{
				"version": Version,
				"commit":  Commit,
				"date":    Date,
				"go":      runtime.Version(),
				"os_arch": runtime.GOOS + "/" + runtime.GOARCH,
			}
			return printMessage(
				fmt.Sprintf("migration %s (commit=%s, date=%s, %s)", Version, Commit, Date, info["os_arch"]),
				info,
			)
		},
	})
}
