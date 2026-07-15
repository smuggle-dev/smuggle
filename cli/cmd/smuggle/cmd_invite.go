package main

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/spf13/cobra"
)

func inviteCmd() *cobra.Command {
	var remote string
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

			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}

			// Load the index to find the workspace ID.
			st, err := loadWorkspaceState(dir)
			if err != nil {
				return err
			}
			wsID := st.WorkspaceID

			// Retrieve the cached data key — workspace must already be open.
			ks, err := keystore.Open()
			if err != nil {
				return err
			}
			dkB64, ok, err := ks.Get(keystore.DataKeyKey(wsID))
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("workspace is locked on this device: run `smuggle unlock` then open the workspace first")
			}
			dataKey, err := base64.StdEncoding.DecodeString(dkB64)
			if err != nil {
				return err
			}

			// Fetch the target user's X25519 public key.
			userID, pubKeyB64, err := api.GetUserPubKey(ctx, remote, token, targetUsername)
			if err != nil {
				return fmt.Errorf("fetching public key for %s: %w", targetUsername, err)
			}
			recipientPubKey, err := base64.StdEncoding.DecodeString(pubKeyB64)
			if err != nil {
				return fmt.Errorf("decoding recipient public key: %w", err)
			}

			// ECIES-seal the data key for the recipient.
			wrappedForRecipient, err := crypto.SealForRecipient(recipientPubKey, dataKey, crypto.InviteInfo)
			if err != nil {
				return fmt.Errorf("encrypting data key for recipient: %w", err)
			}

			// Store the member record server-side.
			if err := api.AddMember(ctx, remote, token, wsID, userID, b64(wrappedForRecipient), "member"); err != nil {
				return fmt.Errorf("adding member: %w", err)
			}

			fmt.Printf("Invited %s to workspace %s.\n", targetUsername, wsID)
			fmt.Printf("They can clone it with:\n  smuggle clone %s <dir>\n", wsID)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}

func revokeCmd() *cobra.Command {
	var remote string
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

			ctx := context.Background()
			token, err := loadToken(remote)
			if err != nil {
				return err
			}

			st, err := loadWorkspaceState(dir)
			if err != nil {
				return err
			}
			wsID := st.WorkspaceID

			// Resolve username to user ID.
			userID, err := api.GetUser(ctx, remote, token, targetUsername)
			if err != nil {
				return fmt.Errorf("resolving user %s: %w", targetUsername, err)
			}

			if err := api.RemoveMember(ctx, remote, token, wsID, userID); err != nil {
				return fmt.Errorf("revoking access: %w", err)
			}

			fmt.Printf("Revoked %s's access to workspace %s.\n", targetUsername, wsID)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}

// loadWorkspaceState opens the index store for a workspace directory and returns
// the persisted state (workspace ID, device ID, etc.).
func loadWorkspaceState(dir string) (*index.State, error) {
	store, err := index.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("not a smuggle workspace: %w", err)
	}
	st, err := store.LoadState()
	if err != nil {
		return nil, fmt.Errorf("loading workspace state: %w", err)
	}
	return st, nil
}
