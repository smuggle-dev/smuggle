package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/core"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func statusCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show workspace sync status and pending local changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			ws, err := workspace.Open(dir)
			if err != nil {
				return err
			}
			base, err := ws.Store.LoadBase()
			if err != nil {
				return err
			}
			local, err := index.Scan(ws.Dir, ws.Matcher, ws.Engine.Keys, base)
			if err != nil {
				return err
			}

			fmt.Printf("Workspace: %s\n", ws.State.WorkspaceID)
			fmt.Printf("Remote:    %s\n", ws.Cfg.Remote)
			fmt.Printf("Device:    %s\n", ws.State.Device)
			fmt.Printf("Synced:    v%d, %d file(s)\n", base.Version, len(base.Entries))

			var add, mod, del int
			for _, c := range core.Diff(base, local) {
				switch c.Kind {
				case core.Added:
					add++
				case core.Modified:
					mod++
				case core.Deleted:
					del++
				}
			}
			if add+mod+del == 0 {
				fmt.Println("Pending:   none (up to date locally)")
			} else {
				fmt.Printf("Pending:   %d added, %d modified, %d deleted\n", add, mod, del)
			}

			// Best-effort remote version.
			if _, v, exists, err := ws.Engine.Client.GetManifest(context.Background()); err == nil && exists {
				fmt.Printf("Server:    v%d\n", v)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "C", ".", "workspace directory")
	return cmd
}
