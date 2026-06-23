// Package registry tracks the set of workspace directories on this machine so a
// single background agent (`smuggle daemon --all`) can watch all of them. It is a
// small JSON file under the user config dir; init/clone add to it.
package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

var mu sync.Mutex

type file struct {
	Workspaces []string `json:"workspaces"`
}

// Path returns the registry file path (creating its parent dir).
func Path() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "smuggle")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "workspaces.json"), nil
}

func load() (*file, string, error) {
	path, err := Path()
	if err != nil {
		return nil, "", err
	}
	var f file
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &file{}, path, nil
	}
	if err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, "", err
	}
	return &f, path, nil
}

func save(f *file, path string) error {
	sort.Strings(f.Workspaces)
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Add registers a workspace directory (absolute, de-duplicated). It is
// idempotent.
func Add(dir string) error {
	mu.Lock()
	defer mu.Unlock()
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	f, path, err := load()
	if err != nil {
		return err
	}
	for _, w := range f.Workspaces {
		if w == abs {
			return nil
		}
	}
	f.Workspaces = append(f.Workspaces, abs)
	return save(f, path)
}

// Remove unregisters a workspace directory. Missing entries are a no-op.
func Remove(dir string) error {
	mu.Lock()
	defer mu.Unlock()
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	f, path, err := load()
	if err != nil {
		return err
	}
	out := f.Workspaces[:0]
	for _, w := range f.Workspaces {
		if w != abs {
			out = append(out, w)
		}
	}
	f.Workspaces = out
	return save(f, path)
}

// List returns the registered workspace directories.
func List() ([]string, error) {
	mu.Lock()
	defer mu.Unlock()
	f, _, err := load()
	if err != nil {
		return nil, err
	}
	return f.Workspaces, nil
}
