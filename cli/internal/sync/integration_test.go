package sync

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/index"
)

// memServer is an in-process implementation of the backend protocol with
// in-memory storage, used to exercise the full client + engine end to end.
type memServer struct {
	mu        sync.Mutex
	blobs     map[string][]byte
	manifests [][]byte // index+1 == version
}

func newMemServer() *httptest.Server {
	s := &memServer{blobs: map[string][]byte{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/workspaces/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/workspaces/"), "/")
		// parts: [wsID] or [wsID, "blobs", id] or [wsID, "manifest"]
		switch {
		case len(parts) >= 3 && parts[1] == "blobs":
			s.handleBlob(w, r, parts[2])
		case len(parts) == 2 && parts[1] == "manifest":
			s.handleManifest(w, r)
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	})
	return httptest.NewServer(mux)
}

func (s *memServer) handleBlob(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method {
	case http.MethodPut:
		body := readAll(r)
		s.blobs[id] = body
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		b, ok := s.blobs[id]
		if !ok {
			http.Error(w, "no blob", http.StatusNotFound)
			return
		}
		w.Write(b)
	default:
		http.Error(w, "method", http.StatusMethodNotAllowed)
	}
}

func (s *memServer) handleManifest(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method {
	case http.MethodGet:
		if len(s.manifests) == 0 {
			http.Error(w, "none", http.StatusNotFound)
			return
		}
		v := len(s.manifests)
		json.NewEncoder(w).Encode(map[string]any{
			"version":  v,
			"data_b64": base64.StdEncoding.EncodeToString(s.manifests[v-1]),
		})
	case http.MethodPost:
		var in struct {
			ParentVersion int    `json:"parent_version"`
			DataB64       string `json:"data_b64"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		if in.ParentVersion != len(s.manifests) {
			http.Error(w, "conflict", http.StatusConflict)
			return
		}
		data, _ := base64.StdEncoding.DecodeString(in.DataB64)
		s.manifests = append(s.manifests, data)
		json.NewEncoder(w).Encode(map[string]any{"version": len(s.manifests)})
	default:
		http.Error(w, "method", http.StatusMethodNotAllowed)
	}
}

func readAll(r *http.Request) []byte {
	buf := make([]byte, 0, 1024)
	tmp := make([]byte, 4096)
	for {
		n, err := r.Body.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if err != nil {
			break
		}
	}
	return buf
}

func newEngine(t *testing.T, dir string, keys *crypto.Keys, baseURL string) *Engine {
	t.Helper()
	store, err := index.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &Engine{
		Store:   store,
		Matcher: config.NewMatcher(&config.Config{}),
		Keys:    keys,
		Client:  api.New(baseURL, "wsp_test", "tok"),
		Device:  index.NewDeviceID(),
	}
}

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	full := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestEndToEndTwoMachines(t *testing.T) {
	srv := newMemServer()
	defer srv.Close()
	salt, _ := crypto.NewSalt()
	keys, _ := crypto.DeriveKeys("shared passphrase", salt)
	ctx := context.Background()

	dirA, dirB := t.TempDir(), t.TempDir()
	engA := newEngine(t, dirA, keys, srv.URL)
	engB := newEngine(t, dirB, keys, srv.URL)

	// Machine A creates files (including a secret .env) and syncs.
	writeFile(t, dirA, ".env", "API_KEY=supersecret")
	writeFile(t, dirA, "src/main.go", "package main")
	if _, err := engA.Sync(ctx); err != nil {
		t.Fatalf("A sync: %v", err)
	}

	// Machine B pulls and must receive byte-identical files, secrets included.
	if _, err := engB.Sync(ctx); err != nil {
		t.Fatalf("B sync: %v", err)
	}
	if got := read(t, dirB, ".env"); got != "API_KEY=supersecret" {
		t.Fatalf(".env not synced to B: %q", got)
	}
	if got := read(t, dirB, "src/main.go"); got != "package main" {
		t.Fatalf("main.go not synced to B: %q", got)
	}
}

func TestEndToEndConflict(t *testing.T) {
	srv := newMemServer()
	defer srv.Close()
	salt, _ := crypto.NewSalt()
	keys, _ := crypto.DeriveKeys("pass", salt)
	ctx := context.Background()

	dirA, dirB := t.TempDir(), t.TempDir()
	engA := newEngine(t, dirA, keys, srv.URL)
	engB := newEngine(t, dirB, keys, srv.URL)

	// Both start in sync with one file.
	writeFile(t, dirA, "notes.txt", "original")
	engA.Sync(ctx)
	engB.Sync(ctx)
	if read(t, dirB, "notes.txt") != "original" {
		t.Fatal("B did not get original")
	}

	// Each edits the same file differently; A pushes first.
	writeFile(t, dirA, "notes.txt", "A version")
	writeFile(t, dirB, "notes.txt", "B version")
	engA.Sync(ctx)

	// B syncs: remote (A) wins on disk; B's version preserved as a conflict copy.
	res, err := engB.Sync(ctx)
	if err != nil {
		t.Fatalf("B sync: %v", err)
	}
	if len(res.Conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %v", res.Conflicts)
	}
	if got := read(t, dirB, "notes.txt"); got != "A version" {
		t.Fatalf("expected remote to win, got %q", got)
	}
	// Find the conflicted copy and check it holds B's lost edit.
	matches, _ := filepath.Glob(filepath.Join(dirB, "notes (conflicted copy*"))
	if len(matches) != 1 {
		t.Fatalf("expected one conflicted copy, got %v", matches)
	}
	b, _ := os.ReadFile(matches[0])
	if string(b) != "B version" {
		t.Fatalf("conflict copy should hold B's version, got %q", b)
	}
}

func TestZeroKnowledgeServerStoresOnlyCiphertext(t *testing.T) {
	srv := newMemServer()
	defer srv.Close()
	salt, _ := crypto.NewSalt()
	keys, _ := crypto.DeriveKeys("pass", salt)
	ctx := context.Background()

	dir := t.TempDir()
	eng := newEngine(t, dir, keys, srv.URL)
	secret := "PLAINTEXT_SECRET_VALUE_12345"
	writeFile(t, dir, ".env", secret)
	if _, err := eng.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	// Pull everything the server stored and assert the plaintext never appears.
	resp, _ := http.Get(srv.URL + "/api/workspaces/wsp_test/manifest")
	var mani struct {
		DataB64 string `json:"data_b64"`
	}
	json.NewDecoder(resp.Body).Decode(&mani)
	resp.Body.Close()
	manifestBytes, _ := base64.StdEncoding.DecodeString(mani.DataB64)
	if strings.Contains(string(manifestBytes), ".env") || strings.Contains(string(manifestBytes), secret) {
		t.Fatal("manifest leaked plaintext path or secret")
	}
	// Blob id is an HMAC, not a path; fetch it and confirm ciphertext.
	blobID := keys.BlobID([]byte(secret))
	bresp, _ := http.Get(srv.URL + "/api/workspaces/wsp_test/blobs/" + blobID)
	body := readAllResp(bresp)
	if strings.Contains(string(body), secret) {
		t.Fatal("blob leaked plaintext secret")
	}
}

func readAllResp(r *http.Response) []byte {
	defer r.Body.Close()
	buf := make([]byte, 0, 1024)
	tmp := make([]byte, 4096)
	for {
		n, err := r.Body.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if err != nil {
			break
		}
	}
	return buf
}
