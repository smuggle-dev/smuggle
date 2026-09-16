package ipc

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// fakeBackend is a fuller fake server covering register, workspace creation,
// sync, and members — enough to drive the whole new ipc surface end to end,
// the way the real Electron client eventually will.
type fakeBackend struct {
	mu        sync.Mutex
	manifests map[string][][]byte
	members   map[string][]map[string]string
}

func newFakeBackend(t *testing.T) *httptest.Server {
	t.Helper()
	fb := &fakeBackend{manifests: map[string][][]byte{}, members: map[string][]map[string]string{}}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"access_token": "tok-register"})
	})

	mux.HandleFunc("/api/workspaces", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		fb.mu.Lock()
		fb.manifests["wsp_it"] = nil
		fb.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]string{"workspace_id": "wsp_it"})
	})

	mux.HandleFunc("/api/workspaces/wsp_it/manifest", func(w http.ResponseWriter, r *http.Request) {
		fb.mu.Lock()
		defer fb.mu.Unlock()
		versions := fb.manifests["wsp_it"]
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
			fb.manifests["wsp_it"] = append(versions, data)
			json.NewEncoder(w).Encode(map[string]any{"version": len(fb.manifests["wsp_it"])})
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/workspaces/wsp_it/members", func(w http.ResponseWriter, r *http.Request) {
		fb.mu.Lock()
		defer fb.mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"members": fb.members["wsp_it"]})
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/auth/device-link", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"id": "link_it_1", "expires_in": 300})
	})
	mux.HandleFunc("/api/auth/device-link/link_it_1/poll", func(w http.ResponseWriter, r *http.Request) {
		// Never resolves during the test — device.link.start must still
		// return immediately regardless.
		json.NewEncoder(w).Encode(map[string]any{"status": "pending"})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFullFlowRegisterInitListSyncMembersDeviceLink(t *testing.T) {
	t.Setenv("SMUGGLE_KEYSTORE_DIR", t.TempDir())
	isolateConfigDir(t)
	srv := newFakeBackend(t)

	s := NewServer()
	RegisterAuthMethods(s)
	RegisterWorkspaceMethods(s)
	RegisterDeviceLinkMethods(s)

	// 1. Register — also logs in and unlocks.
	reg := call[authRegisterResult](t, s, "auth.register", authRegisterParams{
		Remote: srv.URL, Email: "frank@example.com", Username: "frank", Password: "hunter22222",
	})
	if reg.RecoveryKey == "" {
		t.Fatal("expected a recovery key from registration")
	}

	// 2. Init a workspace.
	dir := t.TempDir()
	initRes := call[workspaceInitResult](t, s, "workspace.init", workspaceInitParams{
		Remote: srv.URL, Name: "my-project", Dir: dir,
	})
	if initRes.WorkspaceID != "wsp_it" {
		t.Fatalf("unexpected workspace id: %q", initRes.WorkspaceID)
	}
	if _, err := os.Stat(filepath.Join(dir, ".smuggle")); err != nil {
		t.Fatalf(".smuggle not written: %v", err)
	}

	// 3. workspace.list must show it, unlocked (not "locked").
	list := call[[]workspaceInfo](t, s, "workspace.list", nil)
	if len(list) != 1 || list[0].WorkspaceID != "wsp_it" || list[0].Locked {
		t.Fatalf("unexpected workspace.list result: %+v", list)
	}

	// 4. Manual sync-now should be a clean no-op (nothing changed since init).
	syncRes := call[syncResult](t, s, "workspace.syncNow", workspaceDirParams{Dir: dir})
	if syncRes.Uploaded != 0 || syncRes.Downloaded != 0 {
		t.Fatalf("expected a no-op sync, got %+v", syncRes)
	}

	// 5. No members yet.
	members := call[[]memberInfo](t, s, "workspace.members.list", workspaceDirParams{Dir: dir})
	if len(members) != 0 {
		t.Fatalf("expected no members, got %+v", members)
	}

	// 6. device.link.start must return immediately (not block on approval,
	// which never comes in this test — the fake poll endpoint always says
	// "pending").
	start := time.Now()
	link := call[deviceLinkStartResult](t, s, "device.link.start", deviceLinkStartParams{Remote: srv.URL})
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("device.link.start blocked for %v — it must return before approval completes", elapsed)
	}
	if link.LinkID != "link_it_1" || link.Fingerprint == "" {
		t.Fatalf("unexpected device.link.start result: %+v", link)
	}
}
