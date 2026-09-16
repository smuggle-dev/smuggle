package ipc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeAuthServer implements just enough of /api/auth/* to exercise the
// auth.* handlers without a real backend.
func fakeAuthServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"access_token": "tok-login"})
	})
	mux.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"access_token": "tok-register"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func call[T any](t *testing.T, s *Server, method string, params any) T {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.handlers[method](context.Background(), raw)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	// Round-trip through JSON, same as a real client would see it, rather
	// than relying on the handler's concrete Go type.
	b, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAuthRegisterThenStatusThenLogout(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv := fakeAuthServer(t)
	s := NewServer()
	RegisterAuthMethods(s)

	reg := call[authRegisterResult](t, s, "auth.register", authRegisterParams{
		Remote: srv.URL, Email: "alice@example.com", Username: "alice", Password: "hunter22222",
	})
	if !strings.HasPrefix(reg.RecoveryKey, "SMGG-") {
		t.Fatalf("unexpected recovery key format: %q", reg.RecoveryKey)
	}

	// The raw response must never carry the account key — confirm no such
	// field leaks through even under a permissive map decode.
	raw, err := s.handlers["auth.register"](context.Background(), mustJSON(t, authRegisterParams{
		Remote: srv.URL, Email: "bob@example.com", Username: "bob", Password: "hunter22222",
	}))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(raw)
	if strings.Contains(strings.ToLower(string(b)), "accountkey") {
		t.Fatalf("auth.register result leaked the account key: %s", b)
	}

	status := call[authStatusResult](t, s, "auth.status", authStatusParams{Remote: srv.URL})
	if !status.LoggedIn || !status.Unlocked {
		t.Fatalf("expected logged in and unlocked after register, got %+v", status)
	}

	after := call[authStatusResult](t, s, "auth.logout", authLogoutParams{Remote: srv.URL})
	if after.LoggedIn || after.Unlocked {
		t.Fatalf("expected logged out after auth.logout, got %+v", after)
	}
}

func TestAuthLoginAndToken(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv := fakeAuthServer(t)
	s := NewServer()
	RegisterAuthMethods(s)

	status := call[authStatusResult](t, s, "auth.login", authLoginParams{
		Remote: srv.URL, Email: "carol@example.com", Password: "hunter22222",
	})
	if !status.LoggedIn {
		t.Fatalf("expected logged in after auth.login, got %+v", status)
	}
	if status.Unlocked {
		t.Fatalf("plain login should not unlock decryption, got %+v", status)
	}

	tok := call[authTokenResult](t, s, "auth.token", authTokenParams{Remote: srv.URL})
	if tok.Token != "tok-login" {
		t.Fatalf("unexpected token: %q", tok.Token)
	}
}

func TestAuthRegisterRejectsShortPassword(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	srv := fakeAuthServer(t)
	s := NewServer()
	RegisterAuthMethods(s)

	_, err := s.handlers["auth.register"](context.Background(), mustJSON(t, authRegisterParams{
		Remote: srv.URL, Email: "dan@example.com", Username: "dan", Password: "short",
	}))
	if err == nil {
		t.Fatal("expected an error for a too-short password")
	}
}

func mustJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
