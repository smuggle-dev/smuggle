package sync

import (
	"sort"
	"testing"

	"github.com/smuggle-dev/smuggle/internal/core"
)

func man(entries ...core.Entry) *core.Manifest {
	m := core.NewManifest()
	for _, e := range entries {
		m.Entries[e.Path] = e
	}
	return m
}

func e(path, blob string) core.Entry { return core.Entry{Path: path, BlobID: blob} }

func TestReconcileLocalOnlyChange(t *testing.T) {
	base := man(e("a", "1"))
	local := man(e("a", "2")) // edited locally
	remote := man(e("a", "1"))
	merged, p := reconcile(base, local, remote)
	if merged.Entries["a"].BlobID != "2" {
		t.Fatal("expected local edit to win")
	}
	if len(p.diskWrite) != 0 || len(p.conflicts) != 0 {
		t.Fatal("no disk writes or conflicts expected")
	}
}

func TestReconcileRemoteOnlyChange(t *testing.T) {
	base := man(e("a", "1"))
	local := man(e("a", "1"))
	remote := man(e("a", "2")) // edited on another device
	merged, p := reconcile(base, local, remote)
	if merged.Entries["a"].BlobID != "2" {
		t.Fatal("expected remote edit to win")
	}
	if _, ok := p.diskWrite["a"]; !ok {
		t.Fatal("expected disk write for a")
	}
}

func TestReconcileConflict(t *testing.T) {
	base := man(e("a", "1"))
	local := man(e("a", "local"))
	remote := man(e("a", "remote"))
	merged, p := reconcile(base, local, remote)
	if merged.Entries["a"].BlobID != "remote" {
		t.Fatal("remote should win on disk")
	}
	if len(p.conflicts) != 1 || p.conflicts[0] != "a" {
		t.Fatalf("expected conflict on a, got %v", p.conflicts)
	}
	if _, ok := p.diskWrite["a"]; !ok {
		t.Fatal("expected disk write of remote version")
	}
}

func TestReconcileConvergentChange(t *testing.T) {
	// Both devices made the same edit independently — not a conflict.
	base := man(e("a", "1"))
	local := man(e("a", "same"))
	remote := man(e("a", "same"))
	_, p := reconcile(base, local, remote)
	if len(p.conflicts) != 0 {
		t.Fatal("identical edits must not conflict")
	}
}

func TestReconcileLocalAddAndRemoteAdd(t *testing.T) {
	base := core.NewManifest()
	local := man(e("local.txt", "L"))
	remote := man(e("remote.txt", "R"))
	merged, p := reconcile(base, local, remote)
	if len(merged.Entries) != 2 {
		t.Fatalf("expected both files merged, got %v", keys(merged))
	}
	if _, ok := p.diskWrite["remote.txt"]; !ok {
		t.Fatal("remote.txt should be written to disk")
	}
}

func TestReconcileLocalDeletePropagates(t *testing.T) {
	base := man(e("a", "1"))
	local := core.NewManifest() // deleted locally
	remote := man(e("a", "1"))
	merged, p := reconcile(base, local, remote)
	if _, ok := merged.Entries["a"]; ok {
		t.Fatal("deleted file should be absent from merged")
	}
	if len(p.diskWrite) != 0 {
		t.Fatal("no disk write for a delete")
	}
}

func TestReconcileRemoteDeleteAppliesToDisk(t *testing.T) {
	base := man(e("a", "1"))
	local := man(e("a", "1"))
	remote := core.NewManifest() // deleted on another device
	merged, p := reconcile(base, local, remote)
	if _, ok := merged.Entries["a"]; ok {
		t.Fatal("a should be removed from merged")
	}
	if _, ok := p.diskDelete["a"]; !ok {
		t.Fatal("expected disk delete of a")
	}
}

func keys(m *core.Manifest) []string {
	var ks []string
	for k := range m.Entries {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
