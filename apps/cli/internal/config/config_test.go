package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	in := &Config{
		WorkspaceID: "wsp_abc",
		Name:        "my-project",
		Remote:      "http://localhost:8787",
		Ignore:      []string{"*.tmp", `weird "quoted" pattern.txt`},
		LocalOnly:   []string{"secrets.prod.env"},
		Sync:        SyncConfig{DebounceMs: 250},
	}
	if err := in.Save(dir); err != nil {
		t.Fatalf("Save: %v", err)
	}
	out, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out.WorkspaceID != in.WorkspaceID || out.Remote != in.Remote || out.Name != in.Name {
		t.Fatalf("mismatch: %+v", out)
	}
	if out.DebounceMsOrDefault() != 250 {
		t.Fatalf("debounce: %d", out.DebounceMsOrDefault())
	}
	if len(out.Ignore) != 2 || out.Ignore[1] != `weird "quoted" pattern.txt` {
		t.Fatalf("ignore patterns (incl. one needing escaping) did not round-trip: %+v", out.Ignore)
	}
	if len(out.LocalOnly) != 1 || out.LocalOnly[0] != "secrets.prod.env" {
		t.Fatalf("local_only did not round-trip: %+v", out.LocalOnly)
	}
}

func TestSavedConfigIsCommentedAndReadable(t *testing.T) {
	dir := t.TempDir()
	in := &Config{WorkspaceID: "wsp_abc", Remote: "https://smuggle.dev", Sync: SyncConfig{DebounceMs: 500}}
	if err := in.Save(dir); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ConfigName))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, want := range []string{
		"# smuggle workspace config",
		"never sync",       // the ignore field's explanatory comment
		"THIS device only", // the local_only field's explanatory comment
		"debounce_ms = 500",
		`workspace_id = "wsp_abc"`,
	} {
		if !strings.Contains(content, want) {
			t.Errorf("generated config missing expected content %q\n---\n%s", want, content)
		}
	}
	// A workspace with no name set shouldn't get an empty `name = ""` line.
	if strings.Contains(content, "name =") {
		t.Errorf("expected no name field when Name is empty:\n%s", content)
	}
}

func TestSavedConfigOmitsEmptyName(t *testing.T) {
	// Cloning by raw workspace ID (not an "owner/name" slug) leaves Name
	// empty — confirm that path still produces valid, loadable TOML.
	dir := t.TempDir()
	in := &Config{WorkspaceID: "wsp_raw", Remote: "https://smuggle.dev"}
	if err := in.Save(dir); err != nil {
		t.Fatalf("Save: %v", err)
	}
	out, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out.Name != "" {
		t.Fatalf("expected empty name, got %q", out.Name)
	}
}

func TestEnvIsNotIgnoredByDefault(t *testing.T) {
	m := NewMatcher(&Config{})
	if m.IsIgnored(".env") {
		t.Fatal(".env must be synced by default (the differentiator vs git)")
	}
	if m.IsIgnored(filepath.Join("config", ".env.production")) {
		t.Fatal(".env.production must not be ignored")
	}
}

func TestDefaultIgnores(t *testing.T) {
	m := NewMatcher(&Config{})
	for _, p := range []string{
		"node_modules/react/index.js",
		".git/HEAD",
		"dist/bundle.js",
		"app.log",
		".smuggle",
		".smuggledata/index.db",
	} {
		if !m.IsIgnored(p) {
			t.Errorf("expected %q to be ignored", p)
		}
	}
}

func TestUserIgnoreAndLocalOnly(t *testing.T) {
	m := NewMatcher(&Config{
		Ignore:    []string{"*.tmp"},
		LocalOnly: []string{"secrets.prod.env"},
	})
	if !m.IsIgnored("scratch.tmp") {
		t.Error("user ignore *.tmp not applied")
	}
	if !m.IsLocalOnly("secrets.prod.env") {
		t.Error("local_only not matched")
	}
	if m.IsLocalOnly(".env") {
		t.Error(".env should not be local-only here")
	}
	// local-only files are not globally ignored (they are still tracked locally).
	if m.IsIgnored("secrets.prod.env") {
		t.Error("local_only file should not be hard-ignored")
	}
}
