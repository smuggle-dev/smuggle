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
	statusMu.Unlock()

	snap := Snapshot()
	if len(snap) != 0 {
		t.Fatalf("expected empty snapshot, got %+v", snap)
	}
}

func TestSetStatusAndSnapshot(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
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
	statusMu.Unlock()

	setStatus("/ws/a", daemon.Status{State: "idle"})
	clearStatus("/ws/a")

	if snap := Snapshot(); len(snap) != 0 {
		t.Fatalf("expected status to be cleared, got %+v", snap)
	}
}

func TestStatusConcurrentAccess(t *testing.T) {
	statusMu.Lock()
	statuses = map[string]daemon.Status{}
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
