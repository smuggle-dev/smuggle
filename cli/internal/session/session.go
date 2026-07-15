// Package session holds device-local auth state (access token + unlocked
// account key) in the keystore, plus the recovery-key unlock routine. It is
// shared by the `smuggle` CLI and the `smuggle-tray` app so both can log in and
// unlock without duplicating the crypto.
package session

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/keystore"
)

// SaveToken caches just the access token for a server (login, before unlock).
func SaveToken(remote, token string) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	return ks.Set(keystore.TokenKey(remote), token)
}

// LoadToken returns the cached access token for a server.
func LoadToken(remote string) (string, error) {
	ks, err := keystore.Open()
	if err != nil {
		return "", err
	}
	token, ok, err := ks.Get(keystore.TokenKey(remote))
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("not logged in to %s", remote)
	}
	return token, nil
}

// HasAccountKey reports whether decryption is unlocked on this device.
func HasAccountKey(remote string) bool {
	ks, err := keystore.Open()
	if err != nil {
		return false
	}
	_, ok, _ := ks.Get(keystore.AccountKeyKey(remote))
	return ok
}

// ClearSession removes this device's token and account key for a server.
func ClearSession(remote string) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	_ = ks.Delete(keystore.TokenKey(remote))
	return ks.Delete(keystore.AccountKeyKey(remote))
}

// UnlockWithKey fetches the recovery-wrapped account key, unwraps it with the
// recovery key, and caches the account key so future commands need no prompt.
// The recovery key is used locally only — it never leaves this device.
func UnlockWithKey(ctx context.Context, remote, recoveryKey string) error {
	token, err := LoadToken(remote)
	if err != nil {
		return err
	}
	recoverySaltB64, wrappedB64, err := api.GetAccount(ctx, remote, token)
	if err != nil {
		return err
	}
	salt, err := base64.StdEncoding.DecodeString(recoverySaltB64)
	if err != nil {
		return err
	}
	_, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, salt)
	if err != nil {
		return err
	}
	wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
	if err != nil {
		return err
	}
	accountKey, err := crypto.Open(recoveryWrap, wrapped)
	if err != nil {
		return fmt.Errorf("wrong recovery key")
	}
	return CacheAccountKey(ctx, remote, token, accountKey)
}

// CacheAccountKey caches an already-unwrapped account key for a server (the
// tail end of unlocking, shared by UnlockWithKey and internal/devicelink's
// new-device flow) and best-effort uploads the X25519 public key derived
// from it, so this device can receive workspace invites.
func CacheAccountKey(ctx context.Context, remote, token string, accountKey []byte) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	if err := ks.Set(keystore.AccountKeyKey(remote), base64.StdEncoding.EncodeToString(accountKey)); err != nil {
		return err
	}
	// Best-effort: upload the X25519 public key so existing users get their key
	// set when they next unlock (needed for receiving workspace invites).
	if pubKey, _, pkErr := crypto.X25519KeypairFromAccountKey(accountKey); pkErr == nil {
		_ = api.SetPublicKey(ctx, remote, token, base64.StdEncoding.EncodeToString(pubKey))
	}
	return nil
}
