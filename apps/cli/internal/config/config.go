// Package config handles the .smuggle workspace config file and the ignore
// engine that decides which files are part of a workspace.
//
// Unlike git, the defaults do NOT ignore .env or other secret files — those are
// synced (encrypted) on purpose. The defaults only skip noise that should never
// travel (VCS internals, dependency/build output, logs) and smuggle's own state.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	ignore "github.com/sabhiram/go-gitignore"
)

// ConfigName is the per-workspace config file (a single TOML file at the root).
const ConfigName = ".smuggle"

// StateDir is the per-workspace directory holding local-only state (the index
// DB, device token). It is never synced.
const StateDir = ".smuggledata"

// DefaultIgnores are applied to every workspace, ahead of user patterns.
// Note the deliberate absence of .env — secrets are synced encrypted.
var DefaultIgnores = []string{
	".git/",
	"node_modules/",
	"dist/",
	"build/",
	"*.log",
	ConfigName, // local config, not synced
	StateDir + "/",
}

// Config is the parsed .smuggle file.
type Config struct {
	WorkspaceID string `toml:"workspace_id"`
	// Name is the human-readable workspace name shown in UIs. It's set at
	// init/clone time from what the server already knows it as — never
	// fetched separately — so it's empty for workspaces cloned by raw ID
	// (fetching it would need a dedicated lookup endpoint that doesn't
	// exist yet) and for any workspace created before this field existed.
	// Callers should fall back to WorkspaceID when it's empty.
	Name      string     `toml:"name,omitempty"`
	Remote    string     `toml:"remote"`
	Ignore    []string   `toml:"ignore"`
	LocalOnly []string   `toml:"local_only"`
	Sync      SyncConfig `toml:"sync"`
}

// SyncConfig holds tunables for the sync daemon.
type SyncConfig struct {
	DebounceMs int `toml:"debounce_ms"`
}

// DebounceMsOrDefault returns the configured debounce, or a sane default.
func (c *Config) DebounceMsOrDefault() int {
	if c.Sync.DebounceMs <= 0 {
		return 500
	}
	return c.Sync.DebounceMs
}

// Load reads and parses the .smuggle file at the root of the given workspace dir.
func Load(workspaceDir string) (*Config, error) {
	path := filepath.Join(workspaceDir, ConfigName)
	var c Config
	if _, err := toml.DecodeFile(path, &c); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return &c, nil
}

// Save writes the config to the .smuggle file at the root of workspaceDir.
func (c *Config) Save(workspaceDir string) error {
	path := filepath.Join(workspaceDir, ConfigName)
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	defer f.Close()
	if err := toml.NewEncoder(f).Encode(c); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	return nil
}

// Matcher decides whether workspace-relative paths are ignored or local-only.
type Matcher struct {
	ignore    *ignore.GitIgnore
	localOnly *ignore.GitIgnore
}

// NewMatcher builds a Matcher from a config, merging the default ignores with
// the user's patterns.
func NewMatcher(c *Config) *Matcher {
	lines := append(append([]string{}, DefaultIgnores...), c.Ignore...)
	m := &Matcher{ignore: ignore.CompileIgnoreLines(lines...)}
	if len(c.LocalOnly) > 0 {
		m.localOnly = ignore.CompileIgnoreLines(c.LocalOnly...)
	}
	return m
}

// IsIgnored reports whether a workspace-relative path should be excluded from
// the workspace entirely (not scanned, not synced).
func (m *Matcher) IsIgnored(relPath string) bool {
	return m.ignore.MatchesPath(filepath.ToSlash(relPath))
}

// IsLocalOnly reports whether a path is tracked locally but must never leave the
// device (not uploaded, and not deleted on pull).
func (m *Matcher) IsLocalOnly(relPath string) bool {
	if m.localOnly == nil {
		return false
	}
	return m.localOnly.MatchesPath(filepath.ToSlash(relPath))
}
