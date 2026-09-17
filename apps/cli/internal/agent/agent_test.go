package agent

import (
	"sync"
	"testing"

	"github.com/smuggle-dev/smuggle/internal/daemon"
)

func TestSnapshotEmpty(t *testing.T) {
	// Package-level state, so reset it: other tests in this package (if any
	// are added later) must not leak status between them.
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	snap := Snapshot()
	if len(snap) != 0 {
		t.Fatalf("expected empty snapshot, got %+v", snap)
	}
}

func TestSetStatusAndSnapshot(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	setStatus("/ws/a", daemon.Status{State: "syncing"})
	setStatus("/ws/b", daemon.Status{State: "idle"})

	snap := Snapshot()
	if len(snap) != 2 {
		t.Fatalf("expected 2 entries, got %+v", snap)
	}
	if snap["/ws/a"].State != "syncing" {
		t.Fatalf("expected /ws/a to be syncing, got %+v", snap["/ws/a"])
	}
	if snap["/ws/b"].State != "idle" {
		t.Fatalf("expected /ws/b to be idle, got %+v", snap["/ws/b"])
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	setStatus("/ws/a", daemon.Status{State: "idle"})
	snap := Snapshot()
	snap["/ws/a"] = daemon.Status{State: "error", LastError: "mutated by caller"}

	if got := Snapshot()["/ws/a"]; got.State != "idle" {
		t.Fatalf("internal state was mutated via the returned snapshot: %+v", got)
	}
}

func TestClearStatus(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	setStatus("/ws/a", daemon.Status{State: "idle"})
	clearStatus("/ws/a")

	if snap := Snapshot(); len(snap) != 0 {
		t.Fatalf("expected status to be cleared, got %+v", snap)
	}
	if h := History("/ws/a"); len(h) != 0 {
		t.Fatalf("expected history to be cleared too, got %+v", h)
	}
}

func TestHistorySkipsSyncingRecordsTerminal(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	setStatus("/ws/a", daemon.Status{State: "syncing"})
	setStatus("/ws/a", daemon.Status{State: "idle"})
	setStatus("/ws/a", daemon.Status{State: "syncing"})
	setStatus("/ws/a", daemon.Status{State: "error", LastError: "boom"})

	h := History("/ws/a")
	if len(h) != 2 {
		t.Fatalf("expected 2 terminal entries (idle, error), got %+v", h)
	}
	if h[0].State != "idle" || h[1].State != "error" {
		t.Fatalf("expected [idle, error] oldest first, got %+v", h)
	}
}

func TestHistoryIsCappedAndACopy(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	for i := 0; i < maxHistory+5; i++ {
		setStatus("/ws/a", daemon.Status{State: "idle", LastError: shortName("/ws/x")})
	}
	h := History("/ws/a")
	if len(h) != maxHistory {
		t.Fatalf("expected history capped at %d, got %d", maxHistory, len(h))
	}

	h[0] = daemon.Status{State: "mutated"}
	if got := History("/ws/a")[0]; got.State == "mutated" {
		t.Fatal("internal history was mutated via the returned slice")
	}
}

func TestStatusConcurrentAccess(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
	history = map[string][]daemon.Status{}
	statusMu.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			setStatus(shortName("/ws/x"), daemon.Status{State: "syncing"})
			_ = Snapshot()
		}(i)
	}
	wg.Wait()
}
