package main

import (
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/keystore"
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
	ks, err := keystore.Open()
	if err != nil {
		return nil, err
	}
	akB64, ok, err := ks.Get(keystore.AccountKeyKey(remote))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("locked on this device: run `smuggle unlock`")
	}
	return base64.StdEncoding.DecodeString(akB64)
}
