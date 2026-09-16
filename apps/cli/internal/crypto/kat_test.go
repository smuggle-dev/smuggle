package crypto

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"
)

// TestCrossImplKAT verifies the browser crypto module (clientCrypto.ts, via
// apps/web/scripts/crypto-kat.mjs) matches this Go implementation: same recovery
// verifier + wrap key, and a key it wrapped opens here. Run:
//
//	(cd apps/web && node scripts/crypto-kat.mjs > /tmp/kat.json)
//	SMUGGLE_KAT_JSON=/tmp/kat.json go test ./internal/crypto -run CrossImplKAT
func TestCrossImplKAT(t *testing.T) {
	path := os.Getenv("SMUGGLE_KAT_JSON")
	if path == "" {
		t.Skip("set SMUGGLE_KAT_JSON to the output of crypto-kat.mjs")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var k struct {
		RecoveryKey   string `json:"recovery_key"`
		SaltB64       string `json:"salt_b64"`
		AccountKeyB64 string `json:"account_key_b64"`
		AuthKeyB64    string `json:"auth_key_b64"`
		WrapKeyB64    string `json:"wrap_key_b64"`
		SealedB64     string `json:"sealed_b64"`
	}
	if err := json.Unmarshal(data, &k); err != nil {
		t.Fatal(err)
	}
	salt := mustB64(t, k.SaltB64)

	auth, wrap, err := DeriveRecovery(k.RecoveryKey, salt)
	if err != nil {
		t.Fatal(err)
	}
	if got := base64.StdEncoding.EncodeToString(auth); got != k.AuthKeyB64 {
		t.Fatalf("recovery auth key mismatch:\n go: %s\n js: %s", got, k.AuthKeyB64)
	}
	if got := base64.StdEncoding.EncodeToString(wrap); got != k.WrapKeyB64 {
		t.Fatalf("recovery wrap key mismatch:\n go: %s\n js: %s", got, k.WrapKeyB64)
	}
	acct, err := Open(wrap, mustB64(t, k.SealedB64))
	if err != nil {
		t.Fatalf("Go could not open browser-sealed blob: %v", err)
	}
	if got := base64.StdEncoding.EncodeToString(acct); got != k.AccountKeyB64 {
		t.Fatalf("accountKey mismatch:\n go: %s\n js: %s", got, k.AccountKeyB64)
	}
}

func mustB64(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
