package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/smuggle-dev/smuggle/internal/service"
	"github.com/spf13/cobra"
)

func serviceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "service",
		Short: "Manage the background sync agent (starts at login)",
		Long: "Install smuggle as a per-user background service that watches all your\n" +
			"workspaces and starts automatically at login (launchd on macOS, systemd\n" +
			"user unit on Linux, Task Scheduler on Windows).",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "install",
			Short: "Install and start the background agent (runs at every login)",
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := service.Install(); err != nil {
					return err
				}
				fmt.Println("Background agent installed and started. It watches all")
				fmt.Println("registered workspaces and will start automatically at login.")
				fmt.Println("Check it with: smuggle service status")
				return nil
			},
		},
		&cobra.Command{
			Use:   "uninstall",
			Short: "Stop and remove the background agent",
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := service.Uninstall(); err != nil {
					return err
				}
				fmt.Println("Background agent stopped and removed.")
				return nil
			},
		},
		serviceStatusCmd(),
	)
	return cmd
}

func serviceStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show whether the background agent is installed and running",
		RunE: func(cmd *cobra.Command, args []string) error {
			if asJSON {
				info, err := service.StatusJSON()
				if err != nil {
					return err
				}
				return json.NewEncoder(os.Stdout).Encode(info)
			}
			s, err := service.Status()
			if err != nil {
				return err
			}
			fmt.Println(s)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "machine-readable output (for callers like the desktop app)")
	return cmd
}
