package index

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/core"
)

// fakeHasher returns the content prefixed, so blob ids are deterministic and
// readable in assertions.
type fakeHasher struct{}

func (fakeHasher) BlobID(p []byte) string { return "h:" + string(p) }

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanHonoursIgnoresAndKeepsEnv(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".env", "SECRET=1")
	write(t, root, "src/app.go", "package main")
	write(t, root, "node_modules/pkg/index.js", "x")
	write(t, root, "debug.log", "noise")
	write(t, root, "local.secret", "nope")

	cfg := &config.Config{Ignore: nil, LocalOnly: []string{"local.secret"}}
	m := config.NewMatcher(cfg)

	man, err := Scan(root, m, fakeHasher{}, core.NewManifest())
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if _, ok := man.Entries[".env"]; !ok {
		t.Error(".env must be in the manifest (synced)")
	}
	if _, ok := man.Entries["src/app.go"]; !ok {
		t.Error("src/app.go missing")
	}
	if _, ok := man.Entries["node_modules/pkg/index.js"]; ok {
		t.Error("node_modules should be pruned")
	}
	if _, ok := man.Entries["debug.log"]; ok {
		t.Error("*.log should be ignored")
	}
	if _, ok := man.Entries["local.secret"]; ok {
		t.Error("local_only files must not be in the manifest")
	}
	if man.Entries[".env"].BlobID != "h:SECRET=1" {
		t.Errorf("unexpected blob id: %s", man.Entries[".env"].BlobID)
	}
}

func TestStateAndBaseRoundtrip(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	st := &State{WorkspaceID: "wsp", Device: NewDeviceID()}
	if err := s.SaveState(st); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if got.WorkspaceID != "wsp" || got.Device != st.Device {
		t.Fatalf("state mismatch: %+v", got)
	}

	// LoadBase on a fresh store returns an empty manifest, not an error.
	base, err := s.LoadBase()
	if err != nil {
		t.Fatalf("LoadBase fresh: %v", err)
	}
	if len(base.Entries) != 0 {
		t.Fatal("expected empty base")
	}
	base.Entries["a"] = core.Entry{Path: "a", BlobID: "1"}
	base.Version = 5
	if err := s.SaveBase(base); err != nil {
		t.Fatal(err)
	}
	got2, _ := s.LoadBase()
	if got2.Version != 5 || got2.Entries["a"].BlobID != "1" {
		t.Fatalf("base mismatch: %+v", got2)
	}
}

func TestBaseIsActuallyCompressedOnDisk(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	base := core.NewManifest()
	// A repetitive manifest — the realistic case (many similar paths/fields)
	// where gzip should do real work, not a handful of bytes where overhead
	// could dominate.
	for i := 0; i < 500; i++ {
		p := filepath.Join("src", "pkg", fmt.Sprintf("file%03d.go", i))
		base.Entries[p] = core.Entry{Path: p, BlobID: "deadbeefdeadbeefdeadbeefdeadbeef", Size: 1234}
	}
	if err := s.SaveBase(base); err != nil {
		t.Fatal(err)
	}

	gz, err := os.ReadFile(s.basePath())
	if err != nil {
		t.Fatalf("reading base.json.gz: %v", err)
	}
	if len(gz) < 2 || gz[0] != 0x1f || gz[1] != 0x8b {
		t.Fatal("base.json.gz does not have a gzip header — it isn't actually compressed")
	}
	uncompressed, _ := json.Marshal(base)
	if len(gz) >= len(uncompressed) {
		t.Fatalf("expected real compression: gz=%d bytes, uncompressed=%d bytes", len(gz), len(uncompressed))
	}

	// And it still round-trips correctly.
	got, err := s.LoadBase()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 500 {
		t.Fatalf("expected 500 entries after round-trip, got %d", len(got.Entries))
	}
}

func TestLoadBaseMigratesLegacyUncompressedFile(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Simulate a workspace last synced by a pre-compression smuggle: a plain
	// base.json with no base.json.gz next to it.
	legacy := core.NewManifest()
	legacy.Version = 3
	legacy.Entries["old.txt"] = core.Entry{Path: "old.txt", BlobID: "abc"}
	data, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.legacyBasePath(), data, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := s.LoadBase()
	if err != nil {
		t.Fatalf("LoadBase should transparently read the legacy file: %v", err)
	}
	if got.Version != 3 || got.Entries["old.txt"].BlobID != "abc" {
		t.Fatalf("legacy manifest not read correctly: %+v", got)
	}

	// The next save should migrate: write the new compressed file and clean
	// up the old one, rather than leaving both sitting in .smuggledata.
	if err := s.SaveBase(got); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.basePath()); err != nil {
		t.Fatalf("expected base.json.gz to exist after migration: %v", err)
	}
	if _, err := os.Stat(s.legacyBasePath()); !os.IsNotExist(err) {
		t.Fatalf("expected the legacy base.json to be removed after migration, stat err = %v", err)
	}
}
