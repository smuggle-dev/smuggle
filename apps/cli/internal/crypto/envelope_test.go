package crypto

import (
	"bytes"
	"strings"
	"testing"
)

func TestSealOpenRoundtrip(t *testing.T) {
	key, _ := GenerateKey()
	pt := []byte("a 32-byte account key would go here..")
	blob, err := Seal(key, pt)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, pt) {
		t.Fatal("ciphertext contains plaintext")
	}
	got, err := Open(key, blob)
	if err != nil || !bytes.Equal(got, pt) {
		t.Fatalf("roundtrip: %v %q", err, got)
	}
	other, _ := GenerateKey()
	if _, err := Open(other, blob); err == nil {
		t.Fatal("expected failure with wrong key")
	}
}

// The recovery-key flow: a 256-bit recovery key unlocks the account key on any
// device, which unlocks each workspace's data key. The password is auth-only and
// never appears here.
func TestRecoveryAccountKeyFlow(t *testing.T) {
	rcvSalt, _ := NewSalt()
	rk, err := GenerateRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}

	// Signup: derive recovery wrap key, generate + wrap the account key.
	_, rcvWrap, _ := DeriveRecovery(rk, rcvSalt)
	accountKey, _ := GenerateKey()
	wrappedAccount, _ := Seal(rcvWrap, accountKey)

	// A workspace data key, wrapped by the account key.
	dataKey, _ := GenerateKey()
	wrappedData, _ := Seal(accountKey, dataKey)

	// New device: paste the recovery key (tolerant of formatting).
	messy := strings.ToLower(strings.ReplaceAll(rk, "-", " "))
	_, rcvWrap2, _ := DeriveRecovery(messy, rcvSalt)
	gotAccount, err := Open(rcvWrap2, wrappedAccount)
	if err != nil || !bytes.Equal(gotAccount, accountKey) {
		t.Fatalf("device could not unwrap account key: %v", err)
	}
	gotData, err := Open(gotAccount, wrappedData)
	if err != nil || !bytes.Equal(gotData, dataKey) {
		t.Fatalf("device could not unwrap data key: %v", err)
	}
}

func TestRecoveryVerifierDeterministic(t *testing.T) {
	salt, _ := NewSalt()
	rk, _ := GenerateRecoveryKey()
	auth1, _, _ := DeriveRecovery(rk, salt)
	auth2, _, _ := DeriveRecovery(rk, salt)
	if !bytes.Equal(auth1, auth2) {
		t.Fatal("recovery verifier must be stable for password-reset auth")
	}
	other, _ := GenerateRecoveryKey()
	authOther, _, _ := DeriveRecovery(other, salt)
	if bytes.Equal(auth1, authOther) {
		t.Fatal("different recovery keys must give different verifiers")
	}
}

func TestWrongRecoveryKeyFails(t *testing.T) {
	salt, _ := NewSalt()
	rk, _ := GenerateRecoveryKey()
	other, _ := GenerateRecoveryKey()
	accountKey, _ := GenerateKey()
	_, wrap, _ := DeriveRecovery(rk, salt)
	wrapped, _ := Seal(wrap, accountKey)
	_, badWrap, _ := DeriveRecovery(other, salt)
	if _, err := Open(badWrap, wrapped); err == nil {
		t.Fatal("wrong recovery key must not unwrap the account key")
	}
}

func TestRecoveryKeyFormat(t *testing.T) {
	rk, _ := GenerateRecoveryKey()
	if !strings.HasPrefix(rk, "SMGG-") {
		t.Fatalf("recovery key should start with SMGG-: %q", rk)
	}
	if strings.ContainsAny(rk, "ILOU") {
		t.Fatalf("recovery key should avoid ambiguous chars: %q", rk)
	}
}
