package index

import (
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
