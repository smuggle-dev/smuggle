package core

import "testing"

func m(entries ...Entry) *Manifest {
	mm := NewManifest()
	for _, e := range entries {
		mm.Entries[e.Path] = e
	}
	return mm
}

func TestDiff(t *testing.T) {
	from := m(
		Entry{Path: "a.txt", BlobID: "1"},
		Entry{Path: "b.txt", BlobID: "2"},
		Entry{Path: "gone.txt", BlobID: "3"},
	)
	to := m(
		Entry{Path: "a.txt", BlobID: "1"},   // unchanged
		Entry{Path: "b.txt", BlobID: "2new"}, // modified
		Entry{Path: "new.txt", BlobID: "4"},   // added
	)
	got := map[string]ChangeKind{}
	for _, c := range Diff(from, to) {
		got[c.Path] = c.Kind
	}
	want := map[string]ChangeKind{
		"b.txt":    Modified,
		"new.txt":  Added,
		"gone.txt": Deleted,
	}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for p, k := range want {
		if got[p] != k {
			t.Errorf("%s: got %v want %v", p, got[p], k)
		}
	}
}

func TestChanged(t *testing.T) {
	a := m(Entry{Path: "x", BlobID: "1"})
	b := m(Entry{Path: "x", BlobID: "2"})
	if !Changed(a, b, "x") {
		t.Error("expected x changed")
	}
	if Changed(a, a, "x") {
		t.Error("x unchanged vs self")
	}
	if !Changed(a, NewManifest(), "x") {
		t.Error("deletion should count as changed")
	}
}
