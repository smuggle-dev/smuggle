package crypto

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"
)

// TestCrossImplKAT verifies that keys derived and a key wrapped by the browser
// crypto module (server/lib/clientCrypto.ts, run via server/scripts/crypto-kat.mjs)
// match this Go implementation exactly. Run:
//
//	(cd server && node scripts/crypto-kat.mjs > /tmp/kat.json)
//	DEVBOX_KAT_JSON=/tmp/kat.json go test ./internal/crypto -run CrossImplKAT
//
// Skipped when DEVBOX_KAT_JSON is unset.
func TestCrossImplKAT(t *testing.T) {
	path := os.Getenv("DEVBOX_KAT_JSON")
	if path == "" {
		t.Skip("set DEVBOX_KAT_JSON to the output of crypto-kat.mjs")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var k struct {
		Password      string `json:"password"`
		SaltB64       string `json:"salt_b64"`
		AccountKeyB64 string `json:"account_key_b64"`
		LoginKeyB64   string `json:"login_key_b64"`
		WrapKeyB64    string `json:"wrap_key_b64"`
		SealedB64     string `json:"sealed_b64"`
	}
	if err := json.Unmarshal(data, &k); err != nil {
		t.Fatal(err)
	}
	salt := mustB64(t, k.SaltB64)

	login, wrap, err := DeriveLoginWrap(k.Password, salt)
	if err != nil {
		t.Fatal(err)
	}
	if got := base64.StdEncoding.EncodeToString(login); got != k.LoginKeyB64 {
		t.Fatalf("loginKey mismatch:\n go: %s\n js: %s", got, k.LoginKeyB64)
	}
	if got := base64.StdEncoding.EncodeToString(wrap); got != k.WrapKeyB64 {
		t.Fatalf("wrapKey mismatch:\n go: %s\n js: %s", got, k.WrapKeyB64)
	}

	// Open the browser-sealed account key with the Go-derived wrap key.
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
