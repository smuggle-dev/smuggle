package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "init [dir]",
		Short: "Create a new workspace (requires you to be logged in)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			dir, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			if _, err := os.Stat(filepath.Join(dir, config.ConfigName)); err == nil {
				return fmt.Errorf("%s already exists here; already a workspace", config.ConfigName)
			}
			token, err := loadToken(remote)
			if err != nil {
				return err
			}
			accountKey, err := loadAccountKey(remote)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}

			// Random workspace data key, wrapped by the account key.
			dataKey, err := crypto.GenerateKey()
			if err != nil {
				return err
			}
			wrappedData, err := crypto.Seal(accountKey, dataKey)
			if err != nil {
				return err
			}
			ctx := context.Background()
			wsID, err := api.CreateWorkspace(ctx, remote, token, b64(wrappedData))
			if err != nil {
				return fmt.Errorf("registering workspace: %w", err)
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
			// Cache the unwrapped data key and register for the background agent.
			ks, err := keystore.Open()
			if err != nil {
				return err
			}
			if err := ks.Set(keystore.DataKeyKey(wsID), b64(dataKey)); err != nil {
				return err
			}
			if err := registry.Add(dir); err != nil {
				return err
			}

			ws, err := workspace.Open(dir)
			if err != nil {
				return err
			}
			res, err := ws.Engine.Sync(ctx)
			if err != nil {
				return err
			}
			fmt.Printf("Initialized workspace %s in %s (uploaded %d file(s))\n", wsID, dir, res.Uploaded)
			fmt.Println("On another machine: `smuggle login` (same account), then")
			fmt.Printf("  smuggle clone %s <dir> --remote %s\n", wsID, remote)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
