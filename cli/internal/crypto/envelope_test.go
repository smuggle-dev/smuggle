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

// The full account-key flow: password unlocks the account key on any device,
// which unlocks each workspace's data key.
func TestPasswordAccountKeyFlow(t *testing.T) {
	salt, _ := NewSalt()

	// Signup (device A): derive wrap key, generate + wrap the account key.
	_, wrapA, err := DeriveLoginWrap("hunter2-correct-horse", salt)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := GenerateKey()
	wrappedAccount, _ := Seal(wrapA, accountKey)

	// A workspace data key, wrapped by the account key.
	dataKey, _ := GenerateKey()
	wrappedData, _ := Seal(accountKey, dataKey)

	// New device (B): only the password — no recovery key.
	loginB, wrapB, _ := DeriveLoginWrap("hunter2-correct-horse", salt)
	gotAccount, err := Open(wrapB, wrappedAccount)
	if err != nil || !bytes.Equal(gotAccount, accountKey) {
		t.Fatalf("device B could not unwrap account key: %v", err)
	}
	gotData, err := Open(gotAccount, wrappedData)
	if err != nil || !bytes.Equal(gotData, dataKey) {
		t.Fatalf("device B could not unwrap data key: %v", err)
	}

	// loginKey is deterministic for the same password+salt (used as the verifier).
	loginA, _, _ := DeriveLoginWrap("hunter2-correct-horse", salt)
	if !bytes.Equal(loginA, loginB) {
		t.Fatal("loginKey should match across devices")
	}
}

func TestWrongPasswordCannotUnwrap(t *testing.T) {
	salt, _ := NewSalt()
	_, wrap, _ := DeriveLoginWrap("right-password", salt)
	accountKey, _ := GenerateKey()
	wrapped, _ := Seal(wrap, accountKey)

	_, badWrap, _ := DeriveLoginWrap("wrong-password", salt)
	if _, err := Open(badWrap, wrapped); err == nil {
		t.Fatal("wrong password must not unwrap the account key")
	}
}

func TestRecoveryKeyUnwrapsAccountKey(t *testing.T) {
	rcvSalt, _ := NewSalt()
	rk, _ := GenerateRecoveryKey()
	_, rcvWrap, _ := DeriveRecovery(rk, rcvSalt)
	accountKey, _ := GenerateKey()
	wrappedByRecovery, _ := Seal(rcvWrap, accountKey)

	// Later: only the recovery key recovers the account key (tolerant of format).
	messy := strings.ToLower(strings.ReplaceAll(rk, "-", " "))
	_, rcvWrap2, _ := DeriveRecovery(messy, rcvSalt)
	got, err := Open(rcvWrap2, wrappedByRecovery)
	if err != nil || !bytes.Equal(got, accountKey) {
		t.Fatalf("recovery key failed to unwrap account key: %v", err)
	}
}

func TestRecoveryKeyFormat(t *testing.T) {
	rk, _ := GenerateRecoveryKey()
	if !strings.HasPrefix(rk, "DVBX-") {
		t.Fatalf("recovery key should start with DVBX-: %q", rk)
	}
	if strings.ContainsAny(rk, "ILOU") {
		t.Fatalf("recovery key should avoid ambiguous chars: %q", rk)
	}
}
