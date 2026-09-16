package main

import (
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/keystore"
)

func base64Std(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// saveToken caches just the access token for a server (login, before unlock).
func saveToken(remote, token string) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	return ks.Set(keystore.TokenKey(remote), token)
}

// saveSession caches the access token and account key for a server.
func saveSession(remote, token string, accountKey []byte) error {
	if err := saveToken(remote, token); err != nil {
		return err
	}
	ks, _ := keystore.Open()
	return ks.Set(keystore.AccountKeyKey(remote), base64.StdEncoding.EncodeToString(accountKey))
}

// cacheAccountKey stores the unlocked account key for a server.
func cacheAccountKey(remote string, accountKey []byte) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	return ks.Set(keystore.AccountKeyKey(remote), base64.StdEncoding.EncodeToString(accountKey))
}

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
