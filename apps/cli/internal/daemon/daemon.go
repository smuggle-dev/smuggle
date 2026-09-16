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

// Options configures the daemon loop.
type Options struct {
	Debounce time.Duration // settle time after the last fs event before syncing
	Poll     time.Duration // interval to pull remote changes
	Log      Logf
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
	root := e.Store.Root()

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	addWatches(w, root, matcher, opts.Log)

	doSync := func(reason string) {
		res, err := e.Sync(ctx)
		if err != nil {
			opts.Log("sync error (%s): %v", reason, err)
			return
		}
		if res.Uploaded+res.Downloaded+res.Deleted+len(res.Conflicts) > 0 || res.Pushed {
			opts.Log("synced (%s): up=%d down=%d del=%d conflicts=%d v%d",
				reason, res.Uploaded, res.Downloaded, res.Deleted, len(res.Conflicts), res.Version)
		}
		for _, c := range res.Conflicts {
			opts.Log("conflict: kept your version of %q as a conflicted copy", c)
		}
	}

	doSync("startup")

	debounce := time.NewTimer(opts.Debounce)
	debounce.Stop()
	poll := time.NewTicker(opts.Poll)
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
		case <-debounce.C:
			pending = false
			doSync("local change")
		case <-poll.C:
			if !pending {
				doSync("poll")
			}
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			opts.Log("watch error: %v", err)
		}
	}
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
