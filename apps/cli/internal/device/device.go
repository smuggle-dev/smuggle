// Package device manages this machine's persistent identity: a stable random
// ID plus a human-readable name, generated once and reused by every
// workspace smuggle touches on this machine. It lives in the same OS config
// directory as internal/registry — a machine-level file, not a
// workspace-local one — because the whole point is that it stays the same
// across workspaces: "last changed by <name>" attribution only means
// something if the same device keeps the same identity everywhere it syncs.
package device

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var mu sync.Mutex

// Identity is this machine's persistent device identity.
type Identity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Path returns the identity file path (creating its parent dir).
func Path() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "smuggle")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "device.json"), nil
}

// Get returns this machine's device identity, creating and persisting one —
// a fresh ID and a hostname-derived name — the first time it's called.
func Get() (*Identity, error) {
	mu.Lock()
	defer mu.Unlock()
	path, err := Path()
	if err != nil {
		return nil, err
	}
	return loadOrCreate(path)
}

// SetName overrides the device's display name (e.g. "Jamie's MacBook Pro"),
// persisting it for every future Get call.
func SetName(name string) error {
	mu.Lock()
	defer mu.Unlock()
	path, err := Path()
	if err != nil {
		return err
	}
	id, err := loadOrCreate(path)
	if err != nil {
		return err
	}
	id.Name = name
	return save(id, path)
}

func loadOrCreate(path string) (*Identity, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		var id Identity
		if err := json.Unmarshal(data, &id); err != nil {
			return nil, err
		}
		return &id, nil
	}
	if !os.IsNotExist(err) {
		return nil, err
	}
	id := &Identity{ID: newID(), Name: defaultName()}
	if err := save(id, path); err != nil {
		return nil, err
	}
	return id, nil
}

func save(id *Identity, path string) error {
	data, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "dev_" + hex.EncodeToString(b)
}

// defaultName derives a starting display name from the OS hostname, since
// most machines already have one worth recognizing ("Jamies-MacBook-Pro")
// without asking the user anything on first run.
func defaultName() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return "Unnamed device"
	}
	// macOS (and some Linux mDNS setups) report the LAN hostname with a
	// ".local"/".lan" suffix — strip it so the default reads as a name,
	// not a network address.
	host = strings.TrimSuffix(host, ".local")
	host = strings.TrimSuffix(host, ".lan")
	return host
}
