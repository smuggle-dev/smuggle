package main

import (
	"context"

	"github.com/smuggle-dev/smuggle/internal/session"
	"github.com/spf13/cobra"
)

func unlockCmd() *cobra.Command {
	var remote, recoveryKey string
	cmd := &cobra.Command{
		Use:   "unlock",
		Short: "Unlock decryption on this device using your recovery key",
		Long:  "Run once per device after `smuggle login`. Fetches your recovery-wrapped\naccount key and unlocks it with the recovery key, then caches it so future\ncommands need no prompt. Reads the key from --recovery-key or SMUGGLE_RECOVERY_KEY.",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			if recoveryKey == "" {
				var err error
				if recoveryKey, err = readLine("Recovery key: ", "SMUGGLE_RECOVERY_KEY"); err != nil {
					return err
				}
			}
			if err := session.UnlockWithKey(ctx, remote, recoveryKey); err != nil {
				return err
			}
			cmd.Println("Unlocked on this device. Your workspaces will sync now.")
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	cmd.Flags().StringVar(&recoveryKey, "recovery-key", "", "your recovery key (or SMUGGLE_RECOVERY_KEY)")
	return cmd
}
