// Package devicelink lets an already-unlocked device hand its account key to
// a brand-new device without the recovery key being typed in, over a channel
// the server can only relay, not read.
//
// Security-critical invariant: the server relays the new device's ephemeral
// public key to the trusted device (and vice versa the sealed key back). A
// malicious or compromised server could substitute its own key mid-relay and
// trick the trusted device into sealing the account key to an attacker
// instead. Fingerprint (below) is computed from the raw public key bytes on
// both ends — never trust a server-supplied fingerprint string — and the
// approving side MUST get an explicit human confirmation that the
// fingerprints match before calling Approve. Skipping that check defeats the
// entire point of this package.
package devicelink

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"golang.org/x/crypto/curve25519"
)

// fingerprintAlphabet is the same unambiguous alphabet used for device-auth
// user codes (no 0/O/1/I, no vowels) — this is a compare-only code (never
// typed), so length costs little, and 16 chars from this alphabet is ~78
// bits, comfortably resistant to a deliberate collision search.
const fingerprintAlphabet = "BCDFGHJKLMNPQRSTVWXYZ23456789"

// Fingerprint renders a human-comparable code derived from the raw 32-byte
// X25519 public key. Both sides of a link must compute this themselves from
// the key bytes they actually hold/generated — never accept a precomputed
// fingerprint over the wire.
func Fingerprint(pubKey []byte) string {
	sum := sha256.Sum256(pubKey)
	const groups, groupLen = 4, 4
	out := make([]byte, 0, groups*groupLen+groups-1)
	for i := 0; i < groups*groupLen; i++ {
		if i > 0 && i%groupLen == 0 {
			out = append(out, '-')
		}
		out = append(out, fingerprintAlphabet[int(sum[i])%len(fingerprintAlphabet)])
	}
	return string(out)
}

// Request holds local state for an in-progress link request from the new
// device — the ephemeral private key never leaves this process.
type Request struct {
	ID            string
	Fingerprint   string
	ephemeralPriv []byte
}

// StartLink generates a fresh, one-off X25519 keypair (can't reuse the
// account-key-derived identity keypair — this device doesn't have the
// account key yet, that's the whole point), registers the request with the
// server, and returns it for display + polling.
func StartLink(ctx context.Context, remote, token string) (*Request, error) {
	priv := make([]byte, 32)
	if _, err := rand.Read(priv); err != nil {
		return nil, fmt.Errorf("generating ephemeral key: %w", err)
	}
	pub, err := curve25519.X25519(priv, curve25519.Basepoint)
	if err != nil {
		return nil, fmt.Errorf("deriving ephemeral public key: %w", err)
	}
	resp, err := api.CreateDeviceLink(ctx, remote, token, base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		return nil, fmt.Errorf("starting device link: %w", err)
	}
	return &Request{ID: resp.ID, Fingerprint: Fingerprint(pub), ephemeralPriv: priv}, nil
}

// PollLink blocks (honoring ctx) until the request is approved, expired, or
// fails, returning the unsealed account key on success.
func PollLink(ctx context.Context, remote, token string, req *Request) ([]byte, error) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			sealedB64, status, err := api.PollDeviceLink(ctx, remote, token, req.ID)
			if err != nil {
				return nil, err
			}
			switch {
			case sealedB64 != "":
				sealed, err := base64.StdEncoding.DecodeString(sealedB64)
				if err != nil {
					return nil, fmt.Errorf("decoding sealed key: %w", err)
				}
				return crypto.OpenFromSender(req.ephemeralPriv, sealed, crypto.DeviceLinkInfo)
			case status == "pending":
				// keep waiting
			case status == "expired":
				return nil, fmt.Errorf("link request expired — try again")
			default:
				return nil, fmt.Errorf("link request failed (%s)", status)
			}
		}
	}
}

// PendingLink is a link request as seen by the trusted (approving) device,
// with Fingerprint computed locally from the raw ephemeral public key.
type PendingLink struct {
	ID          string
	Fingerprint string
	pubKey      []byte
}

// ListPending returns this account's pending link requests with locally
// computed fingerprints, ready to show the human for comparison.
func ListPending(ctx context.Context, remote, token string) ([]PendingLink, error) {
	links, err := api.ListPendingDeviceLinks(ctx, remote, token)
	if err != nil {
		return nil, err
	}
	out := make([]PendingLink, 0, len(links))
	for _, l := range links {
		pub, err := base64.StdEncoding.DecodeString(l.EphemeralPubB64)
		if err != nil || len(pub) != 32 {
			continue // malformed — skip rather than fail the whole list
		}
		out = append(out, PendingLink{ID: l.ID, Fingerprint: Fingerprint(pub), pubKey: pub})
	}
	return out, nil
}

// Approve seals accountKey to link's ephemeral public key and uploads it.
//
// Callers MUST have already obtained an explicit human confirmation that
// link.Fingerprint matches what's displayed on the requesting device — this
// function has no way to verify that itself, and skipping it defeats the
// security of the whole feature (see package doc).
func Approve(ctx context.Context, remote, token string, link PendingLink, accountKey []byte) error {
	sealed, err := crypto.SealForRecipient(link.pubKey, accountKey, crypto.DeviceLinkInfo)
	if err != nil {
		return err
	}
	return api.ApproveDeviceLink(ctx, remote, token, link.ID, base64.StdEncoding.EncodeToString(sealed))
}
