package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func syncCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Run a one-shot sync of the workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			ws, err := workspace.Open(dir)
			if err != nil {
				return err
			}
			res, err := ws.Engine.Sync(context.Background())
			if err != nil {
				return err
			}
			fmt.Printf("synced: up=%d down=%d del=%d conflicts=%d v%d\n",
				res.Uploaded, res.Downloaded, res.Deleted, len(res.Conflicts), res.Version)
			for _, c := range res.Conflicts {
				fmt.Printf("  conflict: kept your version of %q as a conflicted copy\n", c)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "C", ".", "workspace directory")
	return cmd
}
