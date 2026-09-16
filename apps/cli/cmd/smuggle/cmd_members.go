package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func membersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "members [dir]",
		Short: "List collaborators on this workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			members, err := workspace.Members(context.Background(), dir)
			if err != nil {
				return err
			}
			if len(members) == 0 {
				fmt.Println("No collaborators.")
				return nil
			}
			fmt.Printf("%-20s  %-30s  %s\n", "Username", "Email", "Role")
			fmt.Println(strings.Repeat("-", 60))
			for _, m := range members {
				fmt.Printf("%-20s  %-30s  %s\n", m.Username, m.Email, m.Role)
			}
			return nil
		},
	}
	return cmd
}
