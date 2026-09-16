package main

import (
	"context"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	var remote string
	cmd := &cobra.Command{
		Use:   "init <name> [dir]",
		Short: "Create a new workspace (requires you to be logged in)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			dir := "."
			if len(args) == 2 {
				dir = args[1]
			}
			ws, res, err := workspace.Init(context.Background(), remote, name, dir)
			if err != nil {
				return err
			}
			fmt.Printf("Initialized workspace %s (%s) in %s (uploaded %d file(s))\n", name, ws.State.WorkspaceID, ws.Dir, res.Uploaded)
			fmt.Println("On another machine: `smuggle login` (same account), then")
			fmt.Printf("  smuggle clone %s <dir> --remote %s\n", ws.State.WorkspaceID, remote)
			return nil
		},
	}
	cmd.Flags().StringVar(&remote, "remote", defaultRemote(), "backend base URL")
	return cmd
}
