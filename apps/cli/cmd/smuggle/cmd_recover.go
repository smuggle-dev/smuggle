package main

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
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

			recoverySaltB64, err := api.Prelogin(ctx, remote, email)
			if err != nil {
				return err
			}
			salt, err := base64.StdEncoding.DecodeString(recoverySaltB64)
			if err != nil {
				return err
			}
			recoveryAuth, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, salt)
			if err != nil {
				return err
			}

			newPassword, err := readPassword("New password: ", "SMUGGLE_NEW_PASSWORD", true)
			if err != nil {
				return err
			}
			if len(newPassword) < 8 {
				return fmt.Errorf("password must be at least 8 characters")
			}
			token, err := api.Recover(ctx, remote, api.RecoverReq{
				Email:            email,
				RecoveryVerifier: b64(recoveryAuth),
				NewPassword:      newPassword,
			})
			if err != nil {
				return fmt.Errorf("recovery failed (wrong recovery key?): %w", err)
			}

			// We hold the recovery key, so unlock this device while we're here.
			_, wrappedB64, err := api.GetAccount(ctx, remote, token)
			if err != nil {
				return err
			}
			wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
			if err != nil {
				return err
			}
			accountKey, err := crypto.Open(recoveryWrap, wrapped)
			if err != nil {
				return fmt.Errorf("recovery key did not unlock the account key")
			}
			if err := session.SaveToken(remote, token); err != nil {
				return err
			}
			if err := session.CacheAccountKey(ctx, remote, token, accountKey); err != nil {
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
