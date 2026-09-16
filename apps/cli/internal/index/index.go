// Package index manages a workspace's local state directory (.smuggledata):
//
//   - state.json — machine state: which workspace this directory is
//     (workspace_id) and this machine's persistent device id (device, see
//     internal/device — the same id across every workspace this machine
//     touches), stamped onto a manifest as "last writer" attribution
//     whenever this device pushes a change. No secrets: the account token
//     and data key live in the OS keychain (see internal/keystore), not
//     here.
//   - base.json.gz — the last-synced manifest, used as the common ancestor
//     for three-way conflict detection, gzip-compressed. It's the one file
//     here whose size scales with the workspace (one entry per file), and
//     manifest JSON — mostly repeated field names and path prefixes —
//     compresses very well.
//
// For the MVP the base manifest is a JSON snapshot; it can be swapped for a
// SQLite-backed store later without changing this package's API.
package index

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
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
	// Device is this machine's persistent device id (internal/device.Get),
	// not generated per-workspace — the same physical machine keeps the
	// same Device value across every workspace it touches.
	Device string `json:"device"`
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

func (s *Store) statePath() string      { return filepath.Join(s.dir, "state.json") }
func (s *Store) basePath() string       { return filepath.Join(s.dir, "base.json.gz") }
func (s *Store) legacyBasePath() string { return filepath.Join(s.dir, "base.json") }

// NewDeviceID returns a fresh random device identifier, in the same shape as
// internal/device.Get's persistent id. Used to fabricate State/Manifest
// values in tests; real code should use internal/device instead, which
// persists the id across calls.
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

// SaveBase persists the last-synced manifest, gzip-compressed. Also removes
// a legacy uncompressed base.json left behind by a pre-compression version
// of smuggle, once the new file is safely written — LoadBase already reads
// whichever one exists, so this just finishes the migration instead of
// leaving stale duplicate data sitting in .smuggledata indefinitely.
func (s *Store) SaveBase(m *core.Manifest) error {
	if err := writeJSONGzip(s.basePath(), m, 0o600); err != nil {
		return err
	}
	if _, err := os.Stat(s.legacyBasePath()); err == nil {
		_ = os.Remove(s.legacyBasePath())
	}
	return nil
}

// LoadBase reads the last-synced manifest, returning an empty manifest if none
// exists yet (first sync). Reads the legacy uncompressed base.json if that's
// all that's there yet (a workspace last synced before compression) — the
// next SaveBase call migrates it.
func (s *Store) LoadBase() (*core.Manifest, error) {
	var m core.Manifest
	err := readJSONGzip(s.basePath(), &m)
	if os.IsNotExist(err) {
		err = readJSON(s.legacyBasePath(), &m)
	}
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

// writeJSONGzip writes compact (not indented — there's no reason to keep it
// human-readable once it's gzipped) JSON through a gzip writer. Compact JSON
// makes little difference to the compressed size on its own (gzip already
// squashes repeated whitespace), but there's no reason to pay for it either.
func writeJSONGzip(path string, v any, perm os.FileMode) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(data); err != nil {
		return err
	}
	if err := gw.Close(); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), perm); err != nil {
		return err
	}
	return os.Rename(tmp, path) // atomic replace
}

func readJSONGzip(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gr.Close()
	data, err := io.ReadAll(gr)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
