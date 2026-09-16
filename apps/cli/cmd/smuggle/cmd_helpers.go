package main

import (
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/session"
)

func base64Std(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
func b64(b []byte) string       { return base64Std(b) }

// loadToken returns the cached access token for a server, or a helpful error.
func loadToken(remote string) (string, error) {
	ks, err := keystore.Open()
	if err != nil {
		return "", err
	}
	token, ok, err := ks.Get(keystore.TokenKey(remote))
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("not logged in to %s: run `smuggle login --remote %s`", remote, remote)
	}
	return token, nil
}

// loadAccountKey returns the cached account key for a server.
func loadAccountKey(remote string) ([]byte, error) {
	return session.LoadAccountKey(remote)
}

// loadWorkspaceState opens the index store for a workspace directory and
// returns the persisted state (workspace ID, device ID, etc.), without
// needing decryption to be unlocked.
func loadWorkspaceState(dir string) (*index.State, error) {
	store, err := index.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("not a smuggle workspace: %w", err)
	}
	st, err := store.LoadState()
	if err != nil {
		return nil, fmt.Errorf("loading workspace state: %w", err)
	}
	return st, nil
}
