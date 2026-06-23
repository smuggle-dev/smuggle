// Package index manages a workspace's local state directory (.smuggledata):
//
//   - state.json — machine state: the public KDF salt, this device's id, and
//     the auth token. (The encryption key is never persisted; it is derived
//     from the passphrase at runtime.)
//   - base.json  — the last-synced manifest, used as the common ancestor for
//     three-way conflict detection.
//
// For the MVP the base manifest is a JSON snapshot; it can be swapped for a
// SQLite-backed store later without changing this package's API.
package index

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/core"
)

// State is the machine-local, per-workspace state. Secrets live in the OS
// keychain, not here: the account access token and the workspace data key are
// kept by the keystore package. The KDF salt lives on the server.
type State struct {
	WorkspaceID string `json:"workspace_id"`
	Device      string `json:"device"`
}

// Store provides access to a workspace's .smuggledata directory.
type Store struct {
	root string // workspace root
	dir  string // .smuggledata path
}

// Open returns a Store for the given workspace root, creating .smuggledata if
// necessary.
func Open(workspaceRoot string) (*Store, error) {
	dir := filepath.Join(workspaceRoot, config.StateDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("creating state dir: %w", err)
	}
	return &Store{root: workspaceRoot, dir: dir}, nil
}

// Root returns the workspace root directory.
func (s *Store) Root() string { return s.root }

func (s *Store) statePath() string { return filepath.Join(s.dir, "state.json") }
func (s *Store) basePath() string  { return filepath.Join(s.dir, "base.json") }

// NewDeviceID returns a fresh random device identifier.
func NewDeviceID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "dev_" + hex.EncodeToString(b)
}

// SaveState persists the machine state.
func (s *Store) SaveState(st *State) error {
	return writeJSON(s.statePath(), st, 0o600)
}

// LoadState reads the machine state.
func (s *Store) LoadState() (*State, error) {
	var st State
	if err := readJSON(s.statePath(), &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// SaveBase persists the last-synced manifest.
func (s *Store) SaveBase(m *core.Manifest) error {
	return writeJSON(s.basePath(), m, 0o600)
}

// LoadBase reads the last-synced manifest, returning an empty manifest if none
// exists yet (first sync).
func (s *Store) LoadBase() (*core.Manifest, error) {
	var m core.Manifest
	err := readJSON(s.basePath(), &m)
	if os.IsNotExist(err) {
		return core.NewManifest(), nil
	}
	if err != nil {
		return nil, err
	}
	if m.Entries == nil {
		m.Entries = map[string]core.Entry{}
	}
	return &m, nil
}

func writeJSON(path string, v any, perm os.FileMode) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path) // atomic replace
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
