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

// InviteInfo domain-separates workspace-invite ECIES from other uses (e.g.
// device linking) — a ciphertext sealed under one info string cannot be
// mistaken for or decrypted as the other, even though the same recipient
// key material may be reused across contexts.
const InviteInfo = "smuggle-invite-v1"

// DeviceLinkInfo domain-separates the device-linking account-key handoff
// (see internal/devicelink) from workspace invites above.
const DeviceLinkInfo = "smuggle-devicelink-v1"

// SealForRecipient encrypts plaintext for a recipient's X25519 public key
// using ECIES: generate ephemeral keypair → X25519 ECDH → HKDF wrap key →
// AES-256-GCM seal. Output is ephemeralPub||sealed. info domain-separates
// the HKDF derivation per use case (see e.g. InviteInfo) — callers in
// different contexts must use different info strings.
func SealForRecipient(recipientPubKey, plaintext []byte, info string) ([]byte, error) {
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
	wrapKey := hkdfExpand(shared, info)
	sealed, err := Seal(wrapKey, plaintext)
	if err != nil {
		return nil, err
	}
	return append(ephPub, sealed...), nil
}

// OpenFromSender decrypts a blob produced by SealForRecipient using the
// recipient's X25519 private key. info must match what the sender used.
func OpenFromSender(myPrivKey, ciphertext []byte, info string) ([]byte, error) {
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
	wrapKey := hkdfExpand(shared, info)
	return Open(wrapKey, sealed)
}
