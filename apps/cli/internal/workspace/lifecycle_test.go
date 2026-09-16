package workspace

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

	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/session"
)

// fakeBackend implements just enough of the backend for Init: workspace
// creation and the manifest endpoint an initial sync needs.
type fakeBackend struct {
	mu                sync.Mutex
	manifests         map[string][][]byte // workspace id -> versions
	createdWrappedKey string               // captured from the create-workspace request
}

func newFakeBackend(t *testing.T) (*httptest.Server, *fakeBackend) {
	t.Helper()
	fb := &fakeBackend{manifests: map[string][][]byte{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/workspaces", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Name              string `json:"name"`
			WrappedDataKeyB64 string `json:"wrapped_data_key_b64"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		fb.mu.Lock()
		fb.createdWrappedKey = in.WrappedDataKeyB64
		wsID := "wsp_test123"
		fb.manifests[wsID] = nil
		fb.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]string{"workspace_id": wsID})
	})
	mux.HandleFunc("/api/workspaces/wsp_test123/manifest", func(w http.ResponseWriter, r *http.Request) {
		fb.mu.Lock()
		defer fb.mu.Unlock()
		versions := fb.manifests["wsp_test123"]
		switch r.Method {
		case http.MethodGet:
			if len(versions) == 0 {
				http.Error(w, "none", http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{
				"version":  len(versions),
				"data_b64": base64.StdEncoding.EncodeToString(versions[len(versions)-1]),
			})
		case http.MethodPost:
			var in struct {
				ParentVersion int    `json:"parent_version"`
				DataB64       string `json:"data_b64"`
			}
			json.NewDecoder(r.Body).Decode(&in)
			if in.ParentVersion != len(versions) {
				http.Error(w, "conflict", http.StatusConflict)
				return
			}
			data, _ := base64.StdEncoding.DecodeString(in.DataB64)
			fb.manifests["wsp_test123"] = append(versions, data)
			json.NewEncoder(w).Encode(map[string]any{"version": len(fb.manifests["wsp_test123"])})
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, fb
}

// isolateConfigDir points os.UserConfigDir() (and so registry.Add's target
// file) at a scratch directory for the duration of a test, so Init/Clone
// never touch the real ~/Library/Application Support/smuggle registry.
func isolateConfigDir(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)                                       // darwin
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config")) // linux
}

// loggedInAndUnlocked seeds the keystore as if `smuggle login` + `smuggle
// unlock` (or a successful register) already ran on this device.
func loggedInAndUnlocked(t *testing.T, remote string) (accountKey []byte) {
	t.Helper()
	accountKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := session.SaveToken(remote, "test-token"); err != nil {
		t.Fatal(err)
	}
	if err := session.CacheAccountKey(context.Background(), remote, "test-token", accountKey); err != nil {
		t.Fatal(err)
	}
	return accountKey
}

func TestInitRegistersAndSyncsAFreshWorkspace(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	isolateConfigDir(t)
	srv, fb := newFakeBackend(t)
	accountKey := loggedInAndUnlocked(t, srv.URL)

	dir := t.TempDir()
	ws, res, err := Init(context.Background(), srv.URL, "my-project", dir)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if ws.State.WorkspaceID != "wsp_test123" {
		t.Fatalf("unexpected workspace id: %q", ws.State.WorkspaceID)
	}
	if ws.Cfg.Name != "my-project" {
		t.Fatalf("expected the workspace name to be persisted locally, got %q", ws.Cfg.Name)
	}
	if res == nil {
		t.Fatal("expected a sync result")
	}

	// The actual security property: the data key the server received,
	// wrapped by the account key, must be openable with that same account
	// key — i.e. Init sealed it correctly, not with the wrong key or a
	// garbage one.
	fb.mu.Lock()
	wrappedB64 := fb.createdWrappedKey
	fb.mu.Unlock()
	if wrappedB64 == "" {
		t.Fatal("server never received a wrapped data key")
	}
	wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := crypto.Open(accountKey, wrapped); err != nil {
		t.Fatalf("account key could not open the data key Init sent to the server: %v", err)
	}

	// Local state was written correctly.
	if _, err := os.Stat(filepath.Join(dir, ".smuggle")); err != nil {
		t.Fatalf(".smuggle config not written: %v", err)
	}
}

func TestInitRejectsInvalidName(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	isolateConfigDir(t)
	srv, _ := newFakeBackend(t)
	loggedInAndUnlocked(t, srv.URL)

	_, _, err := Init(context.Background(), srv.URL, "Not Valid!", t.TempDir())
	if err == nil {
		t.Fatal("expected an error for an invalid workspace name")
	}
}

func TestInitRejectsExistingWorkspaceDir(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	isolateConfigDir(t)
	srv, _ := newFakeBackend(t)
	loggedInAndUnlocked(t, srv.URL)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".smuggle"), []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := Init(context.Background(), srv.URL, "my-project", dir)
	if err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("expected an 'already a workspace' error, got %v", err)
	}
}

func TestInitRequiresUnlock(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	isolateConfigDir(t)
	srv, _ := newFakeBackend(t)
	// Logged in, but never unlocked (no cached account key).
	if err := session.SaveToken(srv.URL, "test-token"); err != nil {
		t.Fatal(err)
	}

	_, _, err := Init(context.Background(), srv.URL, "my-project", t.TempDir())
	if err == nil {
		t.Fatal("expected an error when decryption isn't unlocked on this device")
	}
}
