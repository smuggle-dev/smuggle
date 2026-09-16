package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/spf13/cobra"
)

func setUsernameCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "set-username <username>",
		Short: "Set or update your account username",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			if err := api.UpdateProfile(ctx, remote, token, username, ""); err != nil {
				return err
			}
			fmt.Printf("Username set to: %s\n", username)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
