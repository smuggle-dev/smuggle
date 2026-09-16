package main

import (
	"context"
	"fmt"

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
			ws, res, err := workspace.Clone(context.Background(), remote, wsIDOrSlug, dir)
			if err != nil {
				return err
			}
			fmt.Printf("Cloned workspace %s into %s (downloaded %d file(s))\n", ws.State.WorkspaceID, ws.Dir, res.Downloaded)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
