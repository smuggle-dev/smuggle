// Package keystore caches secrets on the device: the account access token (per
// server) and each workspace's data key. In production these live in the OS
// keychain so they're encrypted at rest and never written to plaintext config.
//
// For tests and headless/CI use, set SMUGGLE_KEYSTORE_DIR to use a file backend
// (0600 JSON files) instead of the OS keychain, which would otherwise prompt.
package keystore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/99designs/keyring"
)

const serviceName = "smuggle"

// Store is a minimal secret key/value store.
type Store interface {
	Set(key, value string) error
	Get(key string) (string, bool, error)
	Delete(key string) error
}

// Open returns the device keystore: a file backend when SMUGGLE_KEYSTORE_DIR is
// set, otherwise the OS keychain.
func Open() (Store, error) {
	if dir := os.Getenv("SMUGGLE_KEYSTORE_DIR"); dir != "" {
		return openFile(dir)
	}
	ring, err := keyring.Open(keyring.Config{
		ServiceName:              serviceName,
		KeychainTrustApplication: true,
		KeychainName:             "login",
	})
	if err != nil {
		return nil, err
	}
	return &keyringStore{ring: ring}, nil
}

// TokenKey is the keystore key for a server's access token.
func TokenKey(remote string) string { return "token@" + remote }

// AccountKeyKey is the keystore key for the user's account key (per server).
// The account key unwraps every workspace's data key, so caching it means new
// workspaces sync without re-entering the password.
func AccountKeyKey(remote string) string { return "account@" + remote }

// DataKeyKey is the keystore key for a workspace's (unwrapped) data key.
func DataKeyKey(workspaceID string) string { return "dk@" + workspaceID }

type keyringStore struct{ ring keyring.Keyring }

func (s *keyringStore) Set(key, value string) error {
	// Label shows up verbatim in the macOS "wants to use your confidential
	// information stored in ..." access prompt — leaving it unset renders
	// as an empty, unhelpful "" there.
	return s.ring.Set(keyring.Item{Key: key, Data: []byte(value), Label: "smuggle: " + key})
}

func (s *keyringStore) Get(key string) (string, bool, error) {
	item, err := s.ring.Get(key)
	if errors.Is(err, keyring.ErrKeyNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(item.Data), true, nil
}

func (s *keyringStore) Delete(key string) error {
	err := s.ring.Remove(key)
	if errors.Is(err, keyring.ErrKeyNotFound) {
		return nil
	}
	return err
}

// fileStore is a simple 0600 JSON-file backend for tests/CI.
type fileStore struct {
	path string
	mu   sync.Mutex
}

func openFile(dir string) (*fileStore, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &fileStore{path: filepath.Join(dir, "secrets.json")}, nil
}

func (s *fileStore) load() (map[string]string, error) {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *fileStore) save(m map[string]string) error {
	data, _ := json.MarshalIndent(m, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *fileStore) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return err
	}
	m[key] = value
	return s.save(m)
}

func (s *fileStore) Get(key string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return "", false, err
	}
	v, ok := m[key]
	return v, ok, nil
}

func (s *fileStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return err
	}
	delete(m, key)
	return s.save(m)
}
