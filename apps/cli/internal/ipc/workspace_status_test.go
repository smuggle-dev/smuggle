package ipc

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/smuggle-dev/smuggle/internal/daemon"
	"github.com/smuggle-dev/smuggle/internal/sync"
)

// daemon.Status has no json tags of its own (it's not meant to cross a wire
// directly) — toWorkspaceStatus must translate it to the camelCase shape
// every client-side type in apps/gui/src/shared/rpc.ts expects, or fields
// like "state"/"lastSyncedAt" silently show up as undefined on the other end.
func TestWorkspaceStatusIsCamelCaseOnTheWire(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	st := daemon.Status{
		State:        "error",
		At:           now,
		LastSyncedAt: now,
		LastError:    "boom",
		LastResult:   &sync.Result{Uploaded: 1, Downloaded: 2, Deleted: 3, Pushed: true, Version: 7},
	}

	data, err := json.Marshal(toWorkspaceStatus(st))
	if err != nil {
		t.Fatal(err)
	}

	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"state", "at", "lastSyncedAt", "lastError", "lastResult"} {
		if _, ok := wire[key]; !ok {
			t.Errorf("missing camelCase key %q in %s", key, data)
		}
	}
	for _, key := range []string{"State", "At", "LastSyncedAt", "LastError", "LastResult"} {
		if _, ok := wire[key]; ok {
			t.Errorf("found raw Go field name %q in %s — should be camelCase only", key, data)
		}
	}

	result, ok := wire["lastResult"].(map[string]any)
	if !ok {
		t.Fatalf("lastResult is not an object: %s", data)
	}
	for _, key := range []string{"uploaded", "downloaded", "deleted", "pushed", "version"} {
		if _, ok := result[key]; !ok {
			t.Errorf("missing camelCase key %q in lastResult %v", key, result)
		}
	}
}

// A workspace the agent has never watched (e.g. still locked, or just never
// reconciled yet) has no history — handleWorkspaceHistory should say "none"
// with an empty array, not error.
func TestWorkspaceHistoryEmptyForUnknownDir(t *testing.T) {
	s := NewServer()
	RegisterWorkspaceMethods(s)

	out := call[[]workspaceStatus](t, s, "workspace.history", workspaceHistoryParams{Dir: "/never/watched"})
	if len(out) != 0 {
		t.Fatalf("expected no history, got %+v", out)
	}
}
