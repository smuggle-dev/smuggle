package session

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/smuggle-dev/smuggle/internal/crypto"
)

// fakeAuthServer implements just enough of /api/auth/* to exercise Login and
// Register without a real backend.
func fakeAuthServer(t *testing.T) (*httptest.Server, *capturedRegisterReq) {
	t.Helper()
	captured := &capturedRegisterReq{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"access_token": "login-token-123"})
	})
	mux.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(captured); err != nil {
			t.Fatalf("decoding register request: %v", err)
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": "register-token-456"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, captured
}

type capturedRegisterReq struct {
	Email                string `json:"email"`
	Username             string `json:"username"`
	Password             string `json:"password"`
	RecoverySaltB64      string `json:"recovery_salt_b64"`
	RecoveryVerifier     string `json:"recovery_verifier"`
	WrappedAccountKeyB64 string `json:"wrapped_account_key_b64"`
	PublicKeyB64         string `json:"public_key_b64"`
}

func TestLoginCachesToken(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv, _ := fakeAuthServer(t)

	token, err := Login(context.Background(), srv.URL, "alice@example.com", "hunter22222")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if token != "login-token-123" {
		t.Fatalf("unexpected token: %q", token)
	}
	cached, err := LoadToken(srv.URL)
	if err != nil {
		t.Fatalf("LoadToken: %v", err)
	}
	if cached != token {
		t.Fatalf("LoadToken returned %q, want %q", cached, token)
	}
}

func TestRegisterCachesSessionAndProducesAWorkingRecoveryKey(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv, captured := fakeAuthServer(t)

	result, err := Register(context.Background(), srv.URL, "alice@example.com", "alice", "hunter22222")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if result.Token != "register-token-456" {
		t.Fatalf("unexpected token: %q", result.Token)
	}
	if !strings.HasPrefix(result.RecoveryKey, "SMGG-") {
		t.Fatalf("recovery key has unexpected format: %q", result.RecoveryKey)
	}
	if len(result.AccountKey) != 32 {
		t.Fatalf("expected a 32-byte account key, got %d bytes", len(result.AccountKey))
	}

	// The session was cached as a side effect.
	if cached, err := LoadToken(srv.URL); err != nil || cached != result.Token {
		t.Fatalf("token not cached correctly: %q, %v", cached, err)
	}
	if !HasAccountKey(srv.URL) {
		t.Fatal("account key was not cached")
	}

	// The end-to-end property that actually matters: the recovery key
	// Register handed back must be able to unwrap what was sent to the
	// server, exactly as a real recovery flow would do on another device.
	if captured.Email != "alice@example.com" || captured.Username != "alice" {
		t.Fatalf("unexpected register request: %+v", captured)
	}
	salt, err := base64.StdEncoding.DecodeString(captured.RecoverySaltB64)
	if err != nil {
		t.Fatal(err)
	}
	_, recoveryWrap, err := crypto.DeriveRecovery(result.RecoveryKey, salt)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := base64.StdEncoding.DecodeString(captured.WrappedAccountKeyB64)
	if err != nil {
		t.Fatal(err)
	}
	unwrapped, err := crypto.Open(recoveryWrap, wrapped)
	if err != nil {
		t.Fatalf("recovery key could not unwrap the account key sent to the server: %v", err)
	}
	if string(unwrapped) != string(result.AccountKey) {
		t.Fatal("unwrapped account key does not match the one Register returned")
	}
}

// fakeRecoverServer simulates an account that registered with recoveryKey,
// so Recover's final unwrap step has something real to open.
func fakeRecoverServer(t *testing.T, email, recoveryKey string) (*httptest.Server, []byte) {
	t.Helper()
	accountKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	salt, err := crypto.NewSalt()
	if err != nil {
		t.Fatal(err)
	}
	_, recoveryWrap, err := crypto.DeriveRecovery(recoveryKey, salt)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := crypto.Seal(recoveryWrap, accountKey)
	if err != nil {
		t.Fatal(err)
	}
	saltB64 := base64.StdEncoding.EncodeToString(salt)
	wrappedB64 := base64.StdEncoding.EncodeToString(wrapped)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/prelogin", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"recovery_salt_b64": saltB64})
	})
	mux.HandleFunc("/api/auth/recover", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"access_token": "recover-token-789"})
	})
	mux.HandleFunc("/api/account", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"recovery_salt_b64":       saltB64,
			"wrapped_account_key_b64": wrappedB64,
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, accountKey
}

func TestRecoverUnlocksWithTheSameAccountKeyItWasSealedWith(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	const recoveryKey = "SMGG-RECO-VERY-TEST-KEY0-KEY1-KEY2-KEY3"
	srv, wantAccountKey := fakeRecoverServer(t, "eve@example.com", recoveryKey)

	err := Recover(context.Background(), srv.URL, "eve@example.com", recoveryKey, "newpass98765")
	if err != nil {
		t.Fatalf("Recover: %v", err)
	}

	if cached, err := LoadToken(srv.URL); err != nil || cached != "recover-token-789" {
		t.Fatalf("token not cached correctly: %q, %v", cached, err)
	}
	got, err := LoadAccountKey(srv.URL)
	if err != nil {
		t.Fatalf("LoadAccountKey: %v", err)
	}
	if string(got) != string(wantAccountKey) {
		t.Fatal("Recover cached a different account key than the one it unwrapped")
	}
}

func TestRecoverRejectsWrongRecoveryKey(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv, _ := fakeRecoverServer(t, "eve@example.com", "SMGG-CORR-ECTK-EY00-0000-0000-0000-0000")

	err := Recover(context.Background(), srv.URL, "eve@example.com", "SMGG-WRON-GKEY-0000-0000-0000-0000-0000", "newpass98765")
	if err == nil {
		t.Fatal("expected an error when the recovery key doesn't match what the account was sealed with")
	}
}

func TestClearSessionRemovesBothAndIsIdempotent(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv, _ := fakeAuthServer(t)
	remote := srv.URL

	if _, err := Register(context.Background(), remote, "bob@example.com", "bob", "hunter22222"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if !HasAccountKey(remote) {
		t.Fatal("expected account key to be cached before clearing")
	}

	if err := ClearSession(remote); err != nil {
		t.Fatalf("ClearSession: %v", err)
	}
	if _, err := LoadToken(remote); err == nil {
		t.Fatal("expected token to be gone after ClearSession")
	}
	if HasAccountKey(remote) {
		t.Fatal("expected account key to be gone after ClearSession")
	}

	// Calling it again on an already-cleared session must not error.
	if err := ClearSession(remote); err != nil {
		t.Fatalf("ClearSession on an already-cleared session returned an error: %v", err)
	}
}
