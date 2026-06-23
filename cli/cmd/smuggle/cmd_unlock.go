package main

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/spf13/cobra"
)

func unlockCmd() *cobra.Command {
	var remote, recoveryKey string
	cmd := &cobra.Command{
		Use:   "unlock",
		Short: "Unlock decryption on this device using your recovery key",
		Long: "Run once per device after `smuggle login`. Fetches your recovery-wrapped\naccount key and unlocks it with the recovery key, then caches it so future\ncommands need no prompt. Reads the key from --recovery-key or SMUGGLE_RECOVERY_KEY.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			recoverySaltB64, wrappedB64, err := api.GetAccount(ctx, remote, token)
			if err != nil {
				return err
			}
			if recoveryKey == "" {
				if recoveryKey, err = readLine("Recovery key: ", "SMUGGLE_RECOVERY_KEY"); err != nil {
					return err
				}
			}
			salt, err := base64.StdEncoding.DecodeString(recoverySaltB64)
			if err != nil {
				return err
			}
			_, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, salt)
			if err != nil {
				return err
			}
			wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
			if err != nil {
				return err
			}
			accountKey, err := crypto.Open(recoveryWrap, wrapped)
			if err != nil {
				return fmt.Errorf("wrong recovery key")
			}
			if err := cacheAccountKey(remote, accountKey); err != nil {
				return err
			}
			fmt.Println("Unlocked on this device. Your workspaces will sync now.")
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	cmd.Flags().StringVar(&recoveryKey, "recovery-key", "", "your recovery key (or SMUGGLE_RECOVERY_KEY)")
	return cmd
}
