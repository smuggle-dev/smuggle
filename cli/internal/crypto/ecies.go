package crypto

import (
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/curve25519"
)

// X25519KeypairFromAccountKey deterministically derives an X25519 keypair from
// the account key using HKDF, so the same account key always gives the same
// keypair — no extra storage needed.
func X25519KeypairFromAccountKey(accountKey []byte) (pubKey, privKey []byte, err error) {
	if len(accountKey) != KeySize {
		return nil, nil, fmt.Errorf("account key must be %d bytes", KeySize)
	}
	privKey = hkdfExpand(accountKey, "smuggle-x25519-v1")
	pubKey, err = curve25519.X25519(privKey, curve25519.Basepoint)
	if err != nil {
		return nil, nil, fmt.Errorf("deriving public key: %w", err)
	}
	return pubKey, privKey, nil
}

// SealForRecipient encrypts plaintext (typically a workspace data key) for a
// recipient's X25519 public key using ECIES: generate ephemeral keypair →
// X25519 ECDH → HKDF wrap key → AES-256-GCM seal.
// Output is ephemeralPub||sealed.
func SealForRecipient(recipientPubKey, plaintext []byte) ([]byte, error) {
	if len(recipientPubKey) != 32 {
		return nil, fmt.Errorf("recipient public key must be 32 bytes")
	}
	// Ephemeral keypair (throwaway)
	var ephPriv [32]byte
	if _, err := rand.Read(ephPriv[:]); err != nil {
		return nil, fmt.Errorf("generating ephemeral key: %w", err)
	}
	ephPub, err := curve25519.X25519(ephPriv[:], curve25519.Basepoint)
	if err != nil {
		return nil, fmt.Errorf("ephemeral public key: %w", err)
	}
	shared, err := curve25519.X25519(ephPriv[:], recipientPubKey)
	if err != nil {
		return nil, fmt.Errorf("ECDH: %w", err)
	}
	wrapKey := hkdfExpand(shared, "smuggle-invite-v1")
	sealed, err := Seal(wrapKey, plaintext)
	if err != nil {
		return nil, err
	}
	return append(ephPub, sealed...), nil
}

// OpenFromSender decrypts a blob produced by SealForRecipient using the
// recipient's X25519 private key.
func OpenFromSender(myPrivKey, ciphertext []byte) ([]byte, error) {
	if len(myPrivKey) != 32 {
		return nil, fmt.Errorf("private key must be 32 bytes")
	}
	if len(ciphertext) < 32 {
		return nil, fmt.Errorf("ciphertext too short")
	}
	ephPub := ciphertext[:32]
	sealed := ciphertext[32:]
	shared, err := curve25519.X25519(myPrivKey, ephPub)
	if err != nil {
		return nil, fmt.Errorf("ECDH: %w", err)
	}
	wrapKey := hkdfExpand(shared, "smuggle-invite-v1")
	return Open(wrapKey, sealed)
}
