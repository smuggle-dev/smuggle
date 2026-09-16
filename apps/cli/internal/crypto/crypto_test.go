package crypto

import (
	"bytes"
	"testing"
)

func mustKeys(t *testing.T, pass string) (*Keys, []byte) {
	t.Helper()
	salt, err := NewSalt()
	if err != nil {
		t.Fatalf("NewSalt: %v", err)
	}
	k, err := DeriveKeys(pass, salt)
	if err != nil {
		t.Fatalf("DeriveKeys: %v", err)
	}
	return k, salt
}

func TestEncryptDecryptRoundtrip(t *testing.T) {
	k, _ := mustKeys(t, "correct horse battery staple")
	cases := [][]byte{
		[]byte(""),
		[]byte("hello world"),
		bytes.Repeat([]byte{0xAB}, 1<<16),
	}
	for _, pt := range cases {
		blob, err := k.Encrypt(pt)
		if err != nil {
			t.Fatalf("Encrypt: %v", err)
		}
		if bytes.Contains(blob, pt) && len(pt) > 0 {
			t.Fatal("ciphertext contains plaintext")
		}
		got, err := k.Decrypt(blob)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if !bytes.Equal(got, pt) {
			t.Fatalf("roundtrip mismatch: got %q want %q", got, pt)
		}
	}
}

func TestSamePassphraseSameSaltSameKeys(t *testing.T) {
	salt, _ := NewSalt()
	k1, _ := DeriveKeys("pass", salt)
	k2, _ := DeriveKeys("pass", salt)
	// A blob encrypted by k1 must decrypt with k2 (different machines, same passphrase+salt).
	blob, _ := k1.Encrypt([]byte("secret env value"))
	got, err := k2.Decrypt(blob)
	if err != nil {
		t.Fatalf("cross-key decrypt: %v", err)
	}
	if string(got) != "secret env value" {
		t.Fatalf("got %q", got)
	}
	// BlobID must also match for dedup.
	if k1.BlobID([]byte("x")) != k2.BlobID([]byte("x")) {
		t.Fatal("BlobID differs for same keys")
	}
}

func TestWrongPassphraseFails(t *testing.T) {
	salt, _ := NewSalt()
	good, _ := DeriveKeys("right", salt)
	bad, _ := DeriveKeys("wrong", salt)
	blob, _ := good.Encrypt([]byte("data"))
	if _, err := bad.Decrypt(blob); err == nil {
		t.Fatal("expected decrypt failure with wrong passphrase")
	}
}

func TestBlobIDContentAddressed(t *testing.T) {
	k, _ := mustKeys(t, "pass")
	if k.BlobID([]byte("same")) != k.BlobID([]byte("same")) {
		t.Fatal("BlobID not stable")
	}
	if k.BlobID([]byte("a")) == k.BlobID([]byte("b")) {
		t.Fatal("BlobID collision for different content")
	}
}

func TestTamperDetection(t *testing.T) {
	k, _ := mustKeys(t, "pass")
	blob, _ := k.Encrypt([]byte("important"))
	blob[len(blob)-1] ^= 0xFF // flip a tag bit
	if _, err := k.Decrypt(blob); err == nil {
		t.Fatal("expected auth failure on tampered ciphertext")
	}
}
