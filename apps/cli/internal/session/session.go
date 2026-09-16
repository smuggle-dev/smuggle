// Package session holds device-local auth state (access token + unlocked
// account key) in the keystore, plus the recovery-key unlock routine. It is
// shared by the `smuggle` CLI and the `smuggle-tray` app so both can log in and
// unlock without duplicating the crypto.
package session

import (
	"context"
	"encoding/base64"
	"errors"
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

// LoadAccountKey returns the cached, already-unwrapped account key for a
// server — decryption must already be unlocked on this device (see
// UnlockWithKey / the device-link flow).
func LoadAccountKey(remote string) ([]byte, error) {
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

// ClearSession removes this device's token and account key for a server.
// Both deletes are attempted even if one fails, and any errors are reported —
// a caller that ignores this return value would think it logged out when the
// Keychain entry was actually left in place.
func ClearSession(remote string) error {
	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	tokenErr := ks.Delete(keystore.TokenKey(remote))
	acctErr := ks.Delete(keystore.AccountKeyKey(remote))
	return errors.Join(tokenErr, acctErr)
}

// Login authenticates with email + password and caches the access token. It
// does not unlock decryption — call UnlockWithKey (or the device-link flow)
// for that.
func Login(ctx context.Context, remote, email, password string) (token string, err error) {
	token, err = api.Login(ctx, remote, email, password)
	if err != nil {
		return "", err
	}
	if err := SaveToken(remote, token); err != nil {
		return "", err
	}
	return token, nil
}

// RegisterResult is the outcome of Register. RecoveryKey is shown to the user
// exactly once by the caller — it is never stored and can't be retrieved
// again, so losing it here means losing it for good.
type RegisterResult struct {
	Token       string
	RecoveryKey string
	AccountKey  []byte
}

// Register creates a new account: generates the account key and a recovery
// key that wraps it (both locally — the server only ever sees the wrapped
// result), registers with the server, then caches the token and account key
// on this device. Registering also unlocks decryption on this device; no
// separate `unlock` step is needed here.
func Register(ctx context.Context, remote, email, username, password string) (*RegisterResult, error) {
	accountKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, err
	}
	recoveryKey, err := crypto.GenerateRecoveryKey()
	if err != nil {
		return nil, err
	}
	recoverySalt, err := crypto.NewSalt()
	if err != nil {
		return nil, err
	}
	recoveryAuth, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, recoverySalt)
	if err != nil {
		return nil, err
	}
	wrappedAccount, err := crypto.Seal(recoveryWrap, accountKey)
	if err != nil {
		return nil, err
	}
	// Derive the X25519 public key from the account key for ECIES invite wrapping.
	pubKey, _, err := crypto.X25519KeypairFromAccountKey(accountKey)
	if err != nil {
		return nil, err
	}

	b64 := base64.StdEncoding.EncodeToString
	token, err := api.Register(ctx, remote, api.RegisterReq{
		Email:                email,
		Username:             username,
		Password:             password,
		RecoverySaltB64:      b64(recoverySalt),
		RecoveryVerifier:     b64(recoveryAuth),
		WrappedAccountKeyB64: b64(wrappedAccount),
		PublicKeyB64:         b64(pubKey),
	})
	if err != nil {
		return nil, err
	}
	if err := SaveToken(remote, token); err != nil {
		return nil, err
	}
	if err := CacheAccountKey(ctx, remote, token, accountKey); err != nil {
		return nil, err
	}
	return &RegisterResult{Token: token, RecoveryKey: recoveryKey, AccountKey: accountKey}, nil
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

// Recover resets a forgotten password using the recovery key: proves
// possession of the recovery key to the server (which sets a new password),
// then unlocks this device with the same recovery key — no separate `unlock`
// step is needed afterward.
func Recover(ctx context.Context, remote, email, recoveryKey, newPassword string) error {
	recoverySaltB64, err := api.Prelogin(ctx, remote, email)
	if err != nil {
		return err
	}
	salt, err := base64.StdEncoding.DecodeString(recoverySaltB64)
	if err != nil {
		return err
	}
	recoveryAuth, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, salt)
	if err != nil {
		return err
	}
	token, err := api.Recover(ctx, remote, api.RecoverReq{
		Email:            email,
		RecoveryVerifier: base64.StdEncoding.EncodeToString(recoveryAuth),
		NewPassword:      newPassword,
	})
	if err != nil {
		return fmt.Errorf("recovery failed (wrong recovery key?): %w", err)
	}
	// We hold the recovery key, so unlock this device while we're here.
	_, wrappedB64, err := api.GetAccount(ctx, remote, token)
	if err != nil {
		return err
	}
	wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
	if err != nil {
		return err
	}
	accountKey, err := crypto.Open(recoveryWrap, wrapped)
	if err != nil {
		return fmt.Errorf("recovery key did not unlock the account key")
	}
	if err := SaveToken(remote, token); err != nil {
		return err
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
