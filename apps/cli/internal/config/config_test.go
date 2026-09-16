package config

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	in := &Config{
		WorkspaceID: "wsp_abc",
		Remote:      "http://localhost:8787",
		Ignore:      []string{"*.tmp"},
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
	if out.WorkspaceID != in.WorkspaceID || out.Remote != in.Remote {
		t.Fatalf("mismatch: %+v", out)
	}
	if out.DebounceMsOrDefault() != 250 {
		t.Fatalf("debounce: %d", out.DebounceMsOrDefault())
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
