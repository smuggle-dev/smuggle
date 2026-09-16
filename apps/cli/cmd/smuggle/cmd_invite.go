package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func inviteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "invite <username> [dir]",
		Short: "Invite a user to collaborate on this workspace",
		Long: `Invite another Smuggle user to this workspace.

The invitee's X25519 public key is fetched from the server and used to
encrypt a copy of this workspace's data key. The encrypted key is stored
server-side so the invitee can clone and sync the workspace.

The workspace must be open (data key cached) on this device. Run
'smuggle unlock' if decryption is not yet available.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetUsername := args[0]
			dir := "."
			if len(args) == 2 {
				dir = args[1]
			}
			wsID, err := workspaceID(dir)
			if err != nil {
				return err
			}
			if err := workspace.Invite(context.Background(), dir, targetUsername); err != nil {
				return err
			}
			fmt.Printf("Invited %s to workspace %s.\n", targetUsername, wsID)
			fmt.Printf("They can clone it with:\n  smuggle clone %s <dir>\n", wsID)
			return nil
		},
	}
	return cmd
}

func revokeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "revoke <username> [dir]",
		Short: "Revoke a user's access to this workspace",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetUsername := args[0]
			dir := "."
			if len(args) == 2 {
				dir = args[1]
			}
			wsID, err := workspaceID(dir)
			if err != nil {
				return err
			}
			if err := workspace.Revoke(context.Background(), dir, targetUsername); err != nil {
				return err
			}
			fmt.Printf("Revoked %s's access to workspace %s.\n", targetUsername, wsID)
			return nil
		},
	}
	return cmd
}

// workspaceID reads just the workspace ID from a directory's local index
// state, for status messages — cheaper than opening the whole workspace.
func workspaceID(dir string) (string, error) {
	st, err := loadWorkspaceState(dir)
	if err != nil {
		return "", err
	}
	return st.WorkspaceID, nil
}
