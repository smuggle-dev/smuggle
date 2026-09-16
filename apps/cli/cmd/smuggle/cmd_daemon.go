package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/smuggle-dev/smuggle/internal/agent"
	"github.com/smuggle-dev/smuggle/internal/daemon"
	"github.com/smuggle-dev/smuggle/internal/ipc"
	"github.com/smuggle-dev/smuggle/internal/workspace"
	"github.com/spf13/cobra"
)

func daemonCmd() *cobra.Command {
	var dir string
	var pollSeconds int
	var all bool
	cmd := &cobra.Command{
		Use:   "daemon",
		Short: "Continuously watch and sync workspaces",
		Long:  "Watch one workspace (-C), or every registered workspace (--all, used by the background service).",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			logf := func(f string, a ...any) { fmt.Printf(f+"\n", a...) }

			if all {
				fmt.Println("smuggle agent watching all registered workspaces (Ctrl-C to stop)")
				startControlSocket(ctx, logf)
				err := agent.RunAll(ctx, agent.Options{
					Poll: time.Duration(pollSeconds) * time.Second,
					Log:  logf,
				})
				if err == context.Canceled {
					return nil
				}
				return err
			}

			ws, err := workspace.Open(dir)
			if err != nil {
				return err
			}
			fmt.Printf("smuggle daemon watching %s (Ctrl-C to stop)\n", ws.Dir)
			err = daemon.Run(ctx, ws.Engine, ws.Matcher, daemon.Options{
				Debounce: time.Duration(ws.Cfg.DebounceMsOrDefault()) * time.Millisecond,
				Poll:     time.Duration(pollSeconds) * time.Second,
				Log:      logf,
			})
			if err == context.Canceled {
				return nil
			}
			return err
		},
	}
	cmd.Flags().StringVarP(&dir, "dir", "C", ".", "workspace directory (single-workspace mode)")
	cmd.Flags().BoolVar(&all, "all", false, "watch every registered workspace")
	cmd.Flags().IntVar(&pollSeconds, "poll", 5, "seconds between remote pull checks")
	return cmd
}

// startControlSocket starts the local JSON-RPC control socket a UI (or any
// other local client) can use to query and drive this agent, if one isn't
// already running. Failure is non-fatal — sync keeps working via polling and
// fs events either way, just without a local client able to see live status.
func startControlSocket(ctx context.Context, logf func(string, ...any)) {
	ln, err := ipc.Listen()
	if err != nil {
		logf("control socket unavailable: %v", err)
		return
	}
	srv := ipc.NewServer()
	srv.Log = logf
	ipc.RegisterAuthMethods(srv)
	ipc.RegisterWorkspaceMethods(srv)
	ipc.RegisterDeviceLinkMethods(srv)
	ipc.RegisterDeviceMethods(srv)
	go func() {
		if err := srv.Serve(ctx, ln); err != nil {
			logf("control socket: %v", err)
		}
	}()
}
