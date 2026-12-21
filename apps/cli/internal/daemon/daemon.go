// Package daemon runs the background sync loop: it watches the workspace tree
// for changes (debounced) to push promptly, and polls the server on an interval
// to pull changes made on other devices (the MVP has no server push channel).
package daemon

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/sync"
	"github.com/fsnotify/fsnotify"
)

// Logf is a simple logging callback.
type Logf func(format string, args ...any)

// Status describes the current state of one workspace's sync loop, reported
// after every sync attempt so a UI (or the ipc socket server) can show live
// state without re-deriving it from logs.
type Status struct {
	State string // "syncing", "idle", or "error"
	// At is when this report was generated — set on every terminal report
	// (idle or error) so a history of attempts can be ordered/timestamped
	// even for failed ones, unlike LastSyncedAt below.
	At           time.Time
	LastSyncedAt time.Time // only set when State == "idle": the last successful sync
	LastError    string
	LastResult   *sync.Result // nil until the first sync completes
}

// StatusFunc reports a workspace's sync status as it changes.
type StatusFunc func(Status)

// Options configures the daemon loop.
type Options struct {
	Debounce time.Duration // settle time after the last fs event before syncing
	Poll     time.Duration // interval to pull remote changes
	Log      Logf
	Status   StatusFunc
}

// Run watches the workspace and drives the engine until ctx is cancelled.
func Run(ctx context.Context, e *sync.Engine, matcher *config.Matcher, opts Options) error {
	if opts.Debounce <= 0 {
		opts.Debounce = 500 * time.Millisecond
	}
	if opts.Poll <= 0 {
		opts.Poll = 5 * time.Second
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {}
	}
	if opts.Status == nil {
		opts.Status = func(Status) {}
	}
	root := e.Store.Root()

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	addWatches(w, root, matcher, opts.Log)

	doSync := func(reason string) bool {
		opts.Status(Status{State: "syncing"})
		res, err := e.Sync(ctx)
		if err != nil {
			opts.Log("sync error (%s): %v", reason, err)
			opts.Status(Status{State: "error", At: time.Now(), LastError: err.Error()})
			return false
		}
		changed := res.Uploaded+res.Downloaded+res.Deleted+len(res.Conflicts) > 0 || res.Pushed
		if changed {
			opts.Log("synced (%s): up=%d down=%d del=%d conflicts=%d v%d",
				reason, res.Uploaded, res.Downloaded, res.Deleted, len(res.Conflicts), res.Version)
		}
		for _, c := range res.Conflicts {
			opts.Log("conflict: kept your version of %q as a conflicted copy", c)
		}
		now := time.Now()
		opts.Status(Status{State: "idle", At: now, LastSyncedAt: now, LastResult: res})
		return changed
	}

	doSync("startup")

	debounce := time.NewTimer(opts.Debounce)
	debounce.Stop()

	// Adaptive remote polling. A fixed 5s tick means every idle workspace
	// pokes the backend — and its database — forever, which is cheap on a
	// dev machine and expensive on a metered one. Back off geometrically
	// while polls come back empty; snap back to the base interval on any
	// sign of activity (local fs events or a sync that moved something).
	idlePolls := 0
	poll := time.NewTimer(pollIntervalFor(idlePolls, opts.Poll, maxPollInterval))
	defer poll.Stop()
	pending := false

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			rel, err := filepath.Rel(root, ev.Name)
			if err != nil || matcher.IsIgnored(filepath.ToSlash(rel)) {
				continue
			}
			// Watch newly created directories so nested changes are seen.
			if ev.Op&fsnotify.Create != 0 {
				addWatchIfDir(w, ev.Name, root, matcher)
			}
			debounce.Reset(opts.Debounce)
			pending = true
			// Local activity means the remote likely moved too: poll hot.
			idlePolls = 0
			poll.Stop()
			poll.Reset(pollIntervalFor(idlePolls, opts.Poll, maxPollInterval))
		case <-debounce.C:
			pending = false
			if doSync("local change") {
				idlePolls = 0
			}
		case <-poll.C:
			if !pending {
				if doSync("poll") {
					idlePolls = 0
				} else {
					idlePolls++
				}
			}
			poll.Stop()
			poll.Reset(pollIntervalFor(idlePolls, opts.Poll, maxPollInterval))
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			opts.Log("watch error: %v", err)
		}
	}
}

// maxPollInterval is the ceiling for adaptive remote polling: an idle
// workspace still checks in every 5 minutes, so a change on another machine
// surfaces promptly even on a laptop that has been asleep for hours.
const maxPollInterval = 5 * time.Minute

// pollIntervalFor returns the remote-poll delay after `idle` consecutive
// empty polls: the base interval, then base*3, base*9, ... capped at max.
func pollIntervalFor(idle int, base, max time.Duration) time.Duration {
	d := base
	for i := 0; i < idle; i++ {
		d *= 3
		if d >= max {
			return max
		}
	}
	return d
}

// addWatches walks the tree and watches every non-ignored directory.
func addWatches(w *fsnotify.Watcher, root string, matcher *config.Matcher, logf Logf) {
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if rel != "." && matcher.IsIgnored(rel) {
			return fs.SkipDir
		}
		if err := w.Add(path); err != nil {
			logf("watch add %s: %v", rel, err)
		}
		return nil
	})
}

func addWatchIfDir(w *fsnotify.Watcher, path, root string, matcher *config.Matcher) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return
	}
	rel, _ := filepath.Rel(root, path)
	if matcher.IsIgnored(filepath.ToSlash(rel)) {
		return
	}
	_ = w.Add(path)
}
