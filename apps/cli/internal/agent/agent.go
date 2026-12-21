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

// maxHistory bounds each workspace's in-memory sync history — a recent-
// activity list for a UI, not an audit log, so it doesn't need to grow
// without limit or survive a daemon restart.
const maxHistory = 20

var (
	statusMu sync.Mutex
	statuses = map[string]daemon.Status{}   // workspace dir -> last-reported status
	history  = map[string][]daemon.Status{} // workspace dir -> recent terminal reports, oldest first
)

// Snapshot returns the current status of every workspace the agent is
// actively watching, keyed by workspace directory. Workspaces that are
// registered but not yet watched (e.g. still locked, pending `smuggle
// unlock`) have no entry here — callers that need to show those too should
// cross-reference registry.List().
func Snapshot() map[string]daemon.Status {
	statusMu.Lock()
	defer statusMu.Unlock()
	out := make(map[string]daemon.Status, len(statuses))
	for dir, s := range statuses {
		out[dir] = s
	}
	return out
}

// History returns the most recent terminal (non-"syncing") status reports
// for a workspace, oldest first, capped at maxHistory. Like Snapshot, this
// is in-memory only — it resets when the daemon restarts.
func History(dir string) []daemon.Status {
	statusMu.Lock()
	defer statusMu.Unlock()
	h := history[dir]
	out := make([]daemon.Status, len(h))
	copy(out, h)
	return out
}

func setStatus(dir string, s daemon.Status) {
	statusMu.Lock()
	statuses[dir] = s
	// "syncing" is a transient in-progress marker, not an outcome — only
	// terminal reports (idle-with-result or error) belong in history, or
	// every sync would show up twice.
	if s.State != "syncing" {
		h := append(history[dir], s)
		if len(h) > maxHistory {
			h = h[len(h)-maxHistory:]
		}
		history[dir] = h
	}
	statusMu.Unlock()
}

// Record reports a sync outcome for a workspace from outside a watch loop.
// The ipc server's workspace.syncNow runs its own engine Sync (so the caller
// gets a result immediately); without this, that outcome would never reach
// the status/history the UI reads, and "Sync now" would appear to do nothing.
func Record(dir string, s daemon.Status) { setStatus(dir, s) }

func clearStatus(dir string) {
	statusMu.Lock()
	delete(statuses, dir)
	delete(history, dir)
	statusMu.Unlock()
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
					Status:   func(s daemon.Status) { setStatus(dir, s) },
				})
				if err != nil && !errors.Is(err, context.Canceled) {
					opts.Log("[%s] stopped: %v", shortName(dir), err)
				}
				// Allow it to be picked up again on the next reconcile, and
				// drop its status so a stale snapshot doesn't linger for a
				// workspace that's no longer being watched.
				mu.Lock()
				delete(running, dir)
				mu.Unlock()
				clearStatus(dir)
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
