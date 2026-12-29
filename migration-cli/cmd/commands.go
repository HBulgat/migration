package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func registerAuthCommands() {
	var user, pass string
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate against migration-server and save JWT locally",
		RunE: func(cmd *cobra.Command, args []string) error {
			c := newClient()
			tok, err := c.Login(user, pass)
			if err != nil {
				return err
			}
			saved := loadSavedConfig()
			if flagServer != "" {
				saved.Server = flagServer
			}
			saved.Token = tok
			if err := saveConfig(saved); err != nil {
				return err
			}
			return printMessage("Login succeeded and token saved to ~/.migration/config.json", map[string]any{"token": tok})
		},
	}
	loginCmd.Flags().StringVarP(&user, "username", "u", "admin", "username")
	loginCmd.Flags().StringVarP(&pass, "password", "p", "admin123", "password")

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Log out from migration-server and clear saved local JWT",
		RunE: func(cmd *cobra.Command, args []string) error {
			_ = newClient().Logout()
			saved := loadSavedConfig()
			saved.Token = ""
			if err := saveConfig(saved); err != nil {
				return err
			}
			return printMessage("Logged out and cleared local token", map[string]any{"logged_out": true})
		},
	}

	whoamiCmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show currently authenticated user",
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := newClient().WhoAmI()
			if err != nil {
				return err
			}
			return printOutput(info)
		},
	}

	rootCmd.AddCommand(loginCmd, logoutCmd, whoamiCmd)
}

func registerTaskCommands() {
	taskCmd := &cobra.Command{Use: "task", Short: "Manage migration tasks"}

	var keyword string
	var page, pageSize int
	var all bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List migration tasks (paginated or --all)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if all {
				tasks, err := newClient().ListTasks()
				if err != nil {
					return err
				}
				return printOutput(tasks)
			}
			res, err := newClient().ListTasksPage(keyword, page, pageSize)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	listCmd.Flags().BoolVar(&all, "all", false, "return all tasks without pagination (list_all)")
	listCmd.Flags().StringVar(&keyword, "key", "", "filter by migration_key substring")
	listCmd.Flags().IntVar(&page, "page", 1, "page number")
	listCmd.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	taskCmd.AddCommand(listCmd)

	taskCmd.AddCommand(&cobra.Command{
		Use:   "get <migration_key>",
		Short: "Get a migration task by key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			task, err := newClient().GetTask(args[0])
			if err != nil {
				return err
			}
			return printOutput(task)
		},
	})

	var createStatus int
	var createDesc string
	createCmd := &cobra.Command{
		Use:   "create <migration_key>",
		Short: "Create a new migration task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			task, err := newClient().CreateTask(args[0], createStatus, createDesc)
			if err != nil {
				return err
			}
			return printOutput(task)
		},
	}
	createCmd.Flags().IntVar(&createStatus, "status", 1, "initial status (1-7)")
	createCmd.Flags().StringVar(&createDesc, "desc", "", "task description")
	taskCmd.AddCommand(createCmd)

	var updateStatus int
	var updateDesc string
	updateCmd := &cobra.Command{
		Use:   "update <migration_key>",
		Short: "Update a migration task's description and/or status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			task, err := newClient().UpdateTask(args[0], updateStatus, updateDesc)
			if err != nil {
				return err
			}
			return printOutput(task)
		},
	}
	updateCmd.Flags().IntVar(&updateStatus, "status", 0, "optional new status (1-7)")
	updateCmd.Flags().StringVar(&updateDesc, "desc", "", "task description")
	taskCmd.AddCommand(updateCmd)

	taskCmd.AddCommand(&cobra.Command{
		Use:   "status <migration_key> <1-7>",
		Short: "Switch migration task stage (1=OLD .. 7=DECOMMISSIONING_ALL)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid status %q: %w", args[1], err)
			}
			task, err := newClient().UpdateTaskStatus(args[0], st)
			if err != nil {
				return err
			}
			return printOutput(task)
		},
	})

	taskCmd.AddCommand(&cobra.Command{
		Use:   "delete <migration_key>",
		Short: "Delete a migration task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := newClient().DeleteTask(args[0]); err != nil {
				return err
			}
			return printMessage("Deleted task "+args[0], map[string]any{"deleted": args[0]})
		},
	})

	rootCmd.AddCommand(taskCmd)
}

func registerGrayCommands() {
	grayCmd := &cobra.Command{Use: "gray", Short: "Manage grayscale rules"}

	grayCmd.AddCommand(&cobra.Command{
		Use:   "list <migration_key>",
		Short: "List grayscale rules for a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rules, err := newClient().ListGrayRules(args[0])
			if err != nil {
				return err
			}
			return printOutput(rules)
		},
	})

	var ruleType, ruleValue string
	var enable bool
	createCmd := &cobra.Command{
		Use:   "create <migration_key>",
		Short: "Create a grayscale rule (PERCENTAGE/WHITELIST/BLACKLIST/EXPRESSION)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := newClient().CreateGrayRule(args[0], ruleType, ruleValue, enable)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	}
	createCmd.Flags().StringVar(&ruleType, "type", "PERCENTAGE", "rule type")
	createCmd.Flags().StringVar(&ruleValue, "value", "10", "rule value")
	createCmd.Flags().BoolVar(&enable, "enable", true, "enable rule")
	grayCmd.AddCommand(createCmd)

	var uType, uValue string
	var uEnable bool
	updateCmd := &cobra.Command{
		Use:   "update <migration_key> <rule_id>",
		Short: "Update a grayscale rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := newClient().UpdateGrayRule(args[0], args[1], uType, uValue, uEnable)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	}
	updateCmd.Flags().StringVar(&uType, "type", "PERCENTAGE", "rule type")
	updateCmd.Flags().StringVar(&uValue, "value", "", "rule value")
	updateCmd.Flags().BoolVar(&uEnable, "enable", true, "enable rule")
	grayCmd.AddCommand(updateCmd)

	grayCmd.AddCommand(&cobra.Command{
		Use:   "enable <migration_key> <rule_id> <true|false>",
		Short: "Enable or disable a grayscale rule",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := strconv.ParseBool(args[2])
			if err != nil {
				return err
			}
			r, err := newClient().UpdateGrayRuleEnable(args[0], args[1], b)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	})

	grayCmd.AddCommand(&cobra.Command{
		Use:   "delete <migration_key> <rule_id>",
		Short: "Delete a grayscale rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := newClient().DeleteGrayRule(args[0], args[1]); err != nil {
				return err
			}
			return printMessage("Deleted gray rule "+args[1], map[string]any{"deleted": args[1]})
		},
	})

	rootCmd.AddCommand(grayCmd)
}

func registerDiffRuleCommands() {
	drCmd := &cobra.Command{Use: "diff-rule", Short: "Manage diff rules (IGNORE/TOLERANCE/SORT/SCRIPT)"}

	drCmd.AddCommand(&cobra.Command{
		Use:   "list <migration_key>",
		Short: "List diff rules for a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rules, err := newClient().ListDiffRules(args[0])
			if err != nil {
				return err
			}
			return printOutput(rules)
		},
	})

	var ruleType, fieldPath, ruleValue string
	var weight int
	var enable bool
	createCmd := &cobra.Command{
		Use:   "create <migration_key>",
		Short: "Create a diff rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := newClient().CreateDiffRule(args[0], ruleType, fieldPath, ruleValue, weight, enable)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	}
	createCmd.Flags().StringVar(&ruleType, "type", "IGNORE", "IGNORE|TOLERANCE|SORT|SCRIPT")
	createCmd.Flags().StringVar(&fieldPath, "path", "*", "JSON field path")
	createCmd.Flags().StringVar(&ruleValue, "value", "", "rule value or CEL expression")
	createCmd.Flags().IntVar(&weight, "weight", 10, "priority weight (higher runs first)")
	createCmd.Flags().BoolVar(&enable, "enable", true, "enable rule")
	drCmd.AddCommand(createCmd)

	var uType, uPath, uValue string
	var uWeight int
	var uEnable bool
	updateCmd := &cobra.Command{
		Use:   "update <migration_key> <rule_id>",
		Short: "Update a diff rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := newClient().UpdateDiffRule(args[0], args[1], uType, uPath, uValue, uWeight, uEnable)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	}
	updateCmd.Flags().StringVar(&uType, "type", "IGNORE", "IGNORE|TOLERANCE|SORT|SCRIPT")
	updateCmd.Flags().StringVar(&uPath, "path", "*", "JSON field path")
	updateCmd.Flags().StringVar(&uValue, "value", "", "rule value or CEL expression")
	updateCmd.Flags().IntVar(&uWeight, "weight", 10, "priority weight")
	updateCmd.Flags().BoolVar(&uEnable, "enable", true, "enable rule")
	drCmd.AddCommand(updateCmd)

	drCmd.AddCommand(&cobra.Command{
		Use:   "enable <migration_key> <rule_id> <true|false>",
		Short: "Enable or disable a diff rule",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := strconv.ParseBool(args[2])
			if err != nil {
				return err
			}
			r, err := newClient().UpdateDiffRuleEnable(args[0], args[1], b)
			if err != nil {
				return err
			}
			return printOutput(r)
		},
	})

	drCmd.AddCommand(&cobra.Command{
		Use:   "delete <migration_key> <rule_id>",
		Short: "Delete a diff rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := newClient().DeleteDiffRule(args[0], args[1]); err != nil {
				return err
			}
			return printMessage("Deleted diff rule "+args[1], map[string]any{"deleted": args[1]})
		},
	})

	rootCmd.AddCommand(drCmd)
}

func registerRecordCommands() {
	recCmd := &cobra.Command{Use: "record", Short: "Query diff records and statistics"}

	var key, traceID, hasDiff string
	var page, pageSize int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List diff records",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().ListDiffRecords(key, traceID, hasDiff, page, pageSize)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	listCmd.Flags().StringVar(&key, "key", "", "filter by migration_key")
	listCmd.Flags().StringVar(&traceID, "trace-id", "", "filter by trace_id")
	listCmd.Flags().StringVar(&hasDiff, "has-diff", "", "true|false")
	listCmd.Flags().IntVar(&page, "page", 1, "page number")
	listCmd.Flags().IntVar(&pageSize, "page-size", 20, "page size")
	recCmd.AddCommand(listCmd)

	recCmd.AddCommand(&cobra.Command{
		Use:   "detail <record_id>",
		Short: "Get full diff record detail by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return err
			}
			res, err := newClient().DiffRecordDetail(id)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	})

	var startTime, endTime string
	statsCmd := &cobra.Command{
		Use:   "stats [migration_key]",
		Short: "Show diff statistics (all tasks or a specific migration_key)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			k := ""
			if len(args) == 1 {
				k = args[0]
			}
			res, err := newClient().DiffStatistics(k, startTime, endTime)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	statsCmd.Flags().StringVar(&startTime, "start", "", "start time (RFC3339)")
	statsCmd.Flags().StringVar(&endTime, "end", "", "end time (RFC3339)")
	recCmd.AddCommand(statsCmd)

	rootCmd.AddCommand(recCmd)
}

func registerAlertCommands() {
	arCmd := &cobra.Command{Use: "alert-rule", Short: "Manage alert rules"}

	arCmd.AddCommand(&cobra.Command{
		Use:   "list <migration_key>",
		Short: "List alert rules for a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().ListAlertRules(args[0])
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	})

	var cName, cChannel, cTplKey string
	var cReceivers []string
	var cEnable bool
	arCreate := &cobra.Command{
		Use:   "create <migration_key>",
		Short: "Create an alert rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().CreateAlertRule(args[0], cName, cChannel, cTplKey, cReceivers, cEnable)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	arCreate.Flags().StringVar(&cName, "name", "", "rule name")
	arCreate.Flags().StringVar(&cChannel, "channel", "FEISHU", "alert channel (FEISHU)")
	arCreate.Flags().StringVar(&cTplKey, "template-key", "", "optional alert template key")
	arCreate.Flags().StringSliceVar(&cReceivers, "receiver", nil, "webhook URL (repeatable)")
	arCreate.Flags().BoolVar(&cEnable, "enable", true, "enable rule")
	_ = arCreate.MarkFlagRequired("name")
	arCmd.AddCommand(arCreate)

	var uName, uChannel, uTplKey string
	var uReceivers []string
	var uEnable bool
	arUpdate := &cobra.Command{
		Use:   "update <migration_key> <rule_id>",
		Short: "Update an alert rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().UpdateAlertRule(args[0], args[1], uName, uChannel, uTplKey, uReceivers, uEnable)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	arUpdate.Flags().StringVar(&uName, "name", "", "rule name")
	arUpdate.Flags().StringVar(&uChannel, "channel", "FEISHU", "alert channel")
	arUpdate.Flags().StringVar(&uTplKey, "template-key", "", "alert template key")
	arUpdate.Flags().StringSliceVar(&uReceivers, "receiver", nil, "webhook URL (repeatable)")
	arUpdate.Flags().BoolVar(&uEnable, "enable", true, "enable rule")
	arCmd.AddCommand(arUpdate)

	arCmd.AddCommand(&cobra.Command{
		Use:   "enable <migration_key> <rule_id> <true|false>",
		Short: "Enable or disable an alert rule",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := strconv.ParseBool(args[2])
			if err != nil {
				return err
			}
			res, err := newClient().UpdateAlertRuleEnable(args[0], args[1], b)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	})

	arCmd.AddCommand(&cobra.Command{
		Use:   "delete <migration_key> <rule_id>",
		Short: "Delete an alert rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := newClient().DeleteAlertRule(args[0], args[1]); err != nil {
				return err
			}
			return printMessage("Deleted alert rule "+args[1], map[string]any{"deleted": args[1]})
		},
	})

	atCmd := &cobra.Command{Use: "alert-tpl", Short: "Manage alert templates"}

	atCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List alert templates",
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().ListAlertTemplates()
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	})

	var tcName, tcChannel, tcBody string
	atCreate := &cobra.Command{
		Use:   "create <template_key>",
		Short: "Create an alert template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().CreateAlertTemplate(args[0], tcName, tcChannel, tcBody)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	atCreate.Flags().StringVar(&tcName, "name", "", "template name")
	atCreate.Flags().StringVar(&tcChannel, "channel", "FEISHU", "channel")
	atCreate.Flags().StringVar(&tcBody, "template", "", "JSON template body")
	_ = atCreate.MarkFlagRequired("name")
	_ = atCreate.MarkFlagRequired("template")
	atCmd.AddCommand(atCreate)

	var tuName, tuChannel, tuBody string
	atUpdate := &cobra.Command{
		Use:   "update <template_key>",
		Short: "Update an alert template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := newClient().UpdateAlertTemplate(args[0], tuName, tuChannel, tuBody)
			if err != nil {
				return err
			}
			return printOutput(res)
		},
	}
	atUpdate.Flags().StringVar(&tuName, "name", "", "template name")
	atUpdate.Flags().StringVar(&tuChannel, "channel", "FEISHU", "channel")
	atUpdate.Flags().StringVar(&tuBody, "template", "", "JSON template body")
	atCmd.AddCommand(atUpdate)

	rootCmd.AddCommand(arCmd, atCmd)
}
