// Package crypto provides the end-to-end encryption primitives for smuggle.
//
// The whole system is zero-knowledge: the server only ever stores ciphertext.
// All keys are derived on the client from a user passphrase and never leave the
// device. A workspace has a single master key derived via Argon2id from the
// passphrase and a public (non-secret) per-workspace salt. From the master key
// we derive two independent sub-keys via HKDF:
//
//   - encKey  — encrypts file contents and the manifest (XChaCha20-Poly1305).
//   - nameKey — keys an HMAC used to name content-addressed blobs, so the
//     server cannot confirm a known file is present (no plaintext-hash leak).
package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

const (
	// SaltSize is the length of the per-workspace KDF salt (public, not secret).
	SaltSize = 16
	// KeySize is the length of the master key and each derived sub-key.
	KeySize = 32

	// Argon2id parameters. Tuned for an interactive CLI: ~64MB, one pass.
	argonTime    = 1
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 4
)

// Keys holds the derived key material for a workspace. It is the only thing
// that can decrypt a workspace's data and must never be sent to the server.
type Keys struct {
	enc  []byte // file/manifest encryption key
	name []byte // blob-naming HMAC key
}

// NewSalt returns a fresh random salt for a new workspace.
func NewSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generating salt: %w", err)
	}
	return salt, nil
}

// DeriveKeys derives the workspace key material from a passphrase and the
// workspace's salt. The same passphrase + salt always yields the same keys,
// which is how any of the user's machines can decrypt the same workspace.
func DeriveKeys(passphrase string, salt []byte) (*Keys, error) {
	if len(passphrase) == 0 {
		return nil, errors.New("passphrase must not be empty")
	}
	if len(salt) != SaltSize {
		return nil, fmt.Errorf("salt must be %d bytes, got %d", SaltSize, len(salt))
	}
	master := argon2.IDKey([]byte(passphrase), salt, argonTime, argonMemory, argonThreads, KeySize)
	return &Keys{
		enc:  hkdfExpand(master, "smuggle-enc-v1"),
		name: hkdfExpand(master, "smuggle-name-v1"),
	}, nil
}

func hkdfExpand(master []byte, info string) []byte {
	r := hkdf.New(sha256.New, master, nil, []byte(info))
	out := make([]byte, KeySize)
	if _, err := io.ReadFull(r, out); err != nil {
		// HKDF over a fixed-length read cannot fail in practice.
		panic(fmt.Sprintf("hkdf expand %q: %v", info, err))
	}
	return out
}

// Encrypt seals plaintext with XChaCha20-Poly1305. The random 24-byte nonce is
// prepended to the ciphertext so Decrypt is self-contained.
func (k *Keys) Encrypt(plaintext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(k.enc)
	if err != nil {
		return nil, fmt.Errorf("init aead: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}
	// Seal appends to nonce, giving nonce||ciphertext||tag.
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt opens a blob produced by Encrypt. It returns an error if the data was
// tampered with or the wrong key (wrong passphrase) was used.
func (k *Keys) Decrypt(blob []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(k.enc)
	if err != nil {
		return nil, fmt.Errorf("init aead: %w", err)
	}
	ns := aead.NonceSize()
	if len(blob) < ns {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := blob[:ns], blob[ns:]
	pt, err := aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt failed (wrong passphrase or corrupted data): %w", err)
	}
	return pt, nil
}

// BlobID returns the content-addressed identifier for a piece of plaintext.
// It is an HMAC keyed with the workspace name-key, so identical content dedups
// within a workspace while the server learns nothing about the content.
func (k *Keys) BlobID(plaintext []byte) string {
	mac := hmac.New(sha256.New, k.name)
	mac.Write(plaintext)
	return hex.EncodeToString(mac.Sum(nil))
}
