package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func cloneCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "clone <workspace-id-or-slug> <dir>",
		Short: "Materialize an existing workspace on this machine",
		Long: `Clone an existing workspace onto this machine.

The first argument can be either a workspace ID (e.g. wsp_abc123) or a
username/workspace slug (e.g. alice/my-project). Slug resolution requires
the caller to be logged in.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			wsIDOrSlug, dir := args[0], args[1]
			dir, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			if _, err := os.Stat(filepath.Join(dir, config.ConfigName)); err == nil {
				return fmt.Errorf("%s already a workspace", dir)
			}
			// Must be logged in: the account key (from login) unwraps the
			// workspace key — no recovery key needed here.
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			if _, err := loadAccountKey(remote); err != nil {
				return err
			}

			ctx := context.Background()
			var wsID string
			if strings.Contains(wsIDOrSlug, "/") {
				parts := strings.SplitN(wsIDOrSlug, "/", 2)
				wsID, err = api.ResolveSlug(ctx, remote, token, parts[0], parts[1])
				if err != nil {
					return fmt.Errorf("resolving workspace slug: %w", err)
				}
			} else {
				wsID = wsIDOrSlug
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}

			cfg := &config.Config{
				WorkspaceID: wsID,
				Remote:      remote,
				Ignore:      []string{},
				LocalOnly:   []string{},
				Sync:        config.SyncConfig{DebounceMs: 500},
			}
			if err := cfg.Save(dir); err != nil {
				return err
			}
			store, err := index.Open(dir)
			if err != nil {
				return err
			}
			if err := store.SaveState(&index.State{WorkspaceID: wsID, Device: index.NewDeviceID()}); err != nil {
				return err
			}
			if err := registry.Add(dir); err != nil {
				return err
			}

			// Open unwraps + caches the data key (via the account key) and syncs.
			ws, err := workspace.Open(dir)
			if err != nil {
				return err
			}
			res, err := ws.Engine.Sync(context.Background())
			if err != nil {
				return fmt.Errorf("initial sync: %w", err)
			}
			fmt.Printf("Cloned workspace %s into %s (downloaded %d file(s))\n", wsID, dir, res.Downloaded)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
