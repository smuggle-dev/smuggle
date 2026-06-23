// Package agent runs the multi-workspace background sync agent: it watches every
// registered workspace at once and periodically reconciles against the registry
// so newly added workspaces start syncing without a restart, and workspaces that
// were temporarily locked (not yet unlocked on this device) get retried.
package agent

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/smuggle-dev/smuggle/internal/daemon"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/workspace"
)

// Logf is a simple logging callback.
type Logf func(format string, args ...any)

// Options configures the agent.
type Options struct {
	Poll      time.Duration // remote pull interval per workspace
	Reconcile time.Duration // how often to re-scan the registry for new workspaces
	Log       Logf
}

// RunAll watches all registered workspaces until ctx is cancelled.
func RunAll(ctx context.Context, opts Options) error {
	if opts.Poll <= 0 {
		opts.Poll = 5 * time.Second
	}
	if opts.Reconcile <= 0 {
		opts.Reconcile = 10 * time.Second
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	running := map[string]bool{} // workspace dir -> currently watched

	reconcile := func() {
		paths, err := registry.List()
		if err != nil {
			opts.Log("registry: %v", err)
			return
		}
		for _, dir := range paths {
			mu.Lock()
			already := running[dir]
			if !already {
				running[dir] = true
			}
			mu.Unlock()
			if already {
				continue
			}

			ws, err := workspace.Open(dir)
			if err != nil {
				// Not logged in / locked / not a workspace yet — retry next tick.
				mu.Lock()
				delete(running, dir)
				mu.Unlock()
				if !errors.Is(err, workspace.ErrNotLoggedIn) && !errors.Is(err, workspace.ErrLocked) {
					opts.Log("skip %s: %v", dir, err)
				}
				continue
			}

			opts.Log("watching %s", dir)
			wg.Add(1)
			go func(dir string, ws *workspace.Workspace) {
				defer wg.Done()
				err := daemon.Run(ctx, ws.Engine, ws.Matcher, daemon.Options{
					Debounce: time.Duration(ws.Cfg.DebounceMsOrDefault()) * time.Millisecond,
					Poll:     opts.Poll,
					Log:      func(f string, a ...any) { opts.Log("["+shortName(dir)+"] "+f, a...) },
				})
				if err != nil && !errors.Is(err, context.Canceled) {
					opts.Log("[%s] stopped: %v", shortName(dir), err)
				}
				// Allow it to be picked up again on the next reconcile.
				mu.Lock()
				delete(running, dir)
				mu.Unlock()
			}(dir, ws)
		}
	}

	reconcile() // start immediately
	ticker := time.NewTicker(opts.Reconcile)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		case <-ticker.C:
			reconcile()
		}
	}
}

func shortName(dir string) string {
	for i := len(dir) - 1; i >= 0; i-- {
		if dir[i] == '/' || dir[i] == '\\' {
			return dir[i+1:]
		}
	}
	return dir
}
