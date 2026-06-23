package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Password-derived, account-key envelope encryption.
//
// A user's password is turned into keys ON THE DEVICE and never sent anywhere:
//
//	password ──Argon2id(salt)──► masterKey
//	                              ├─HKDF "login"─► loginKey  (only a verifier of this reaches the server)
//	                              └─HKDF "wrap"──► wrapKey   (never leaves the device)
//
// A random per-user *account key* is wrapped (encrypted) by wrapKey and stored
// on the server; the server can't unwrap it. Each workspace's random *data key*
// is wrapped by the account key. So a new device only needs the password: derive
// wrapKey → unwrap account key → unwrap each workspace data key. No recovery key
// typed during normal setup.
//
// An optional *recovery key* wraps a second copy of the account key (via its own
// Argon2id-derived keys), used only if the password is forgotten.

const (
	recoveryKeyBytes = 16 // 128 bits of entropy
)

var rkEncoding = base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ").WithPadding(base32.NoPadding)

// GenerateKey returns a fresh random 32-byte key (account key or data key).
func GenerateKey() ([]byte, error) {
	k := make([]byte, KeySize)
	if _, err := rand.Read(k); err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}
	return k, nil
}

// KeysFromDataKey derives the file enc/name sub-keys from a 32-byte data key.
func KeysFromDataKey(dk []byte) (*Keys, error) {
	if len(dk) != KeySize {
		return nil, fmt.Errorf("data key must be %d bytes, got %d", KeySize, len(dk))
	}
	return &Keys{
		enc:  hkdfExpand(dk, "devbox-enc-v1"),
		name: hkdfExpand(dk, "devbox-name-v1"),
	}, nil
}

// DeriveLoginWrap derives the login verifier key and the (device-only) wrap key
// from a password and the user's salt.
func DeriveLoginWrap(password string, salt []byte) (loginKey, wrapKey []byte, err error) {
	if password == "" {
		return nil, nil, fmt.Errorf("password must not be empty")
	}
	if len(salt) != SaltSize {
		return nil, nil, fmt.Errorf("salt must be %d bytes", SaltSize)
	}
	master := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, KeySize)
	return hkdfExpand(master, "devbox-login-v1"), hkdfExpand(master, "devbox-wrap-v1"), nil
}

// DeriveRecovery derives the recovery verifier and wrap keys from a recovery key.
func DeriveRecovery(recoveryKey string, salt []byte) (authKey, wrapKey []byte, err error) {
	if len(salt) != SaltSize {
		return nil, nil, fmt.Errorf("salt must be %d bytes", SaltSize)
	}
	master := argon2.IDKey([]byte(normalizeRecoveryKey(recoveryKey)), salt, argonTime, argonMemory, argonThreads, KeySize)
	return hkdfExpand(master, "devbox-rcv-auth-v1"), hkdfExpand(master, "devbox-rcv-wrap-v1"), nil
}

// GenerateRecoveryKey returns a user-facing recovery key in dashed groups.
func GenerateRecoveryKey() (string, error) {
	raw := make([]byte, recoveryKeyBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generating recovery key: %w", err)
	}
	enc := rkEncoding.EncodeToString(raw)
	groups := []string{"DVBX"}
	for i := 0; i < len(enc); i += 4 {
		end := i + 4
		if end > len(enc) {
			end = len(enc)
		}
		groups = append(groups, enc[i:end])
	}
	return strings.Join(groups, "-"), nil
}

func normalizeRecoveryKey(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.TrimPrefix(s, "DVBX")
}

// Seal encrypts plaintext with a raw 32-byte key using AES-256-GCM, prepending
// the random 12-byte nonce. Used to wrap keys (account key, data keys). AES-GCM
// is chosen here (over XChaCha20) so browsers can interoperate via WebCrypto —
// the same wrapped account key must open in both the web client and the Go CLI.
func Seal(key, plaintext []byte) ([]byte, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

// Open reverses Seal. It fails on a wrong key or tampering.
func Open(key, blob []byte) ([]byte, error) {
	aead, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	ns := aead.NonceSize()
	if len(blob) < ns {
		return nil, fmt.Errorf("ciphertext too short")
	}
	pt, err := aead.Open(nil, blob[:ns], blob[ns:], nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt failed (wrong key or corrupted data): %w", err)
	}
	return pt, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("key must be %d bytes", KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block) // 12-byte nonce, 16-byte tag
}
