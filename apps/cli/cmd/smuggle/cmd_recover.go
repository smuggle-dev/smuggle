package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/session"
	"github.com/spf13/cobra"
)

func recoverCmd() *cobra.Command {
	var remote, email, recoveryKey string
	cmd := &cobra.Command{
		Use:   "recover",
		Short: "Reset a forgotten password using your recovery key",
		Long:  "Proves the recovery key, sets a new password, and unlocks this device.\nReads inputs from flags or SMUGGLE_EMAIL / SMUGGLE_RECOVERY_KEY / SMUGGLE_NEW_PASSWORD.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			var err error
			if email == "" {
				if email, err = readLine("Email: ", "SMUGGLE_EMAIL"); err != nil {
					return err
				}
			}
			if recoveryKey == "" {
				if recoveryKey, err = readLine("Recovery key: ", "SMUGGLE_RECOVERY_KEY"); err != nil {
					return err
				}
			}
			newPassword, err := readPassword("New password: ", "SMUGGLE_NEW_PASSWORD", true)
			if err != nil {
				return err
			}
			if len(newPassword) < 8 {
				return fmt.Errorf("password must be at least 8 characters")
			}
			if err := session.Recover(ctx, remote, email, recoveryKey, newPassword); err != nil {
				return err
			}
			fmt.Println("Password reset and device unlocked. Your workspaces are accessible again.")
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	cmd.Flags().StringVar(&email, "email", "", "account email (or SMUGGLE_EMAIL)")
	cmd.Flags().StringVar(&recoveryKey, "recovery-key", "", "your recovery key (or SMUGGLE_RECOVERY_KEY)")
	return cmd
}
