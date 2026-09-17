package ipc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/smuggle-dev/smuggle/internal/agent"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/daemon"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/session"
)

// defaultRemote mirrors cmd/smuggle's unexported helper of the same name —
// duplicated rather than shared since it's three lines and the two packages
// have no other reason to depend on each other.
func defaultRemote() string {
	if r := os.Getenv("SMUGGLE_REMOTE"); r != "" {
		return r
	}
	// The canonical host, not the apex — see cmd/smuggle/main.go's
	// defaultRemote for why the apex is wrong here specifically (a
	// cross-host 308 redirect strips the Authorization header a caller
	// like the GUI's billing screen attaches to auth.token's result).
	return "https://www.smuggle.dev"
}

// RegisterAuthMethods wires the auth.* methods onto s.
func RegisterAuthMethods(s *Server) {
	s.Handle("auth.status", handleAuthStatus)
	s.Handle("auth.login", handleAuthLogin)
	s.Handle("auth.register", handleAuthRegister)
	s.Handle("auth.logout", handleAuthLogout)
	s.Handle("auth.unlock", handleAuthUnlock)
	s.Handle("auth.token", handleAuthToken)
	s.Handle("auth.recover", handleAuthRecover)
}

type authStatusParams struct {
	Remote string `json:"remote"`
}

type authStatusResult struct {
	Remote   string `json:"remote"`
	LoggedIn bool   `json:"loggedIn"` // a cached access token — `smuggle login` succeeded
	Unlocked bool   `json:"unlocked"` // a cached account key — `smuggle unlock` succeeded
}

func handleAuthStatus(_ context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authStatusParams](params)
	if err != nil {
		return nil, err
	}
	return authStatus(remoteOrDefault(p.Remote))
}

// remoteOrDefault fills in defaultRemote() when the caller didn't specify one.
func remoteOrDefault(remote string) string {
	if remote == "" {
		return defaultRemote()
	}
	return remote
}

func authStatus(remote string) (authStatusResult, error) {
	ks, err := keystore.Open()
	if err != nil {
		return authStatusResult{}, err
	}
	_, loggedIn, err := ks.Get(keystore.TokenKey(remote))
	if err != nil {
		return authStatusResult{}, err
	}
	_, unlocked, err := ks.Get(keystore.AccountKeyKey(remote))
	if err != nil {
		return authStatusResult{}, err
	}
	return authStatusResult{Remote: remote, LoggedIn: loggedIn, Unlocked: unlocked}, nil
}

type authLoginParams struct {
	Remote   string `json:"remote"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func handleAuthLogin(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authLoginParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	if _, err := session.Login(ctx, remote, p.Email, p.Password); err != nil {
		return nil, err
	}
	return authStatus(remote)
}

type authRegisterParams struct {
	Remote   string `json:"remote"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// authRegisterResult deliberately omits the account key — that's the actual
// encryption secret, and it never leaves this process, not even to a trusted
// local UI. RecoveryKey must be shown to the user exactly once, since this is
// the only response that will ever carry it.
type authRegisterResult struct {
	Remote      string `json:"remote"`
	RecoveryKey string `json:"recoveryKey"`
}

func handleAuthRegister(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authRegisterParams](params)
	if err != nil {
		return nil, err
	}
	if len(p.Password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	remote := remoteOrDefault(p.Remote)
	result, err := session.Register(ctx, remote, p.Email, p.Username, p.Password)
	if err != nil {
		return nil, err
	}
	return authRegisterResult{Remote: remote, RecoveryKey: result.RecoveryKey}, nil
}

type authLogoutParams struct {
	Remote string `json:"remote"`
}

func handleAuthLogout(_ context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authLogoutParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	if err := session.ClearSession(remote); err != nil {
		return nil, fmt.Errorf("logout incomplete: %w", err)
	}
	return authStatus(remote)
}

type authUnlockParams struct {
	Remote      string `json:"remote"`
	RecoveryKey string `json:"recoveryKey"`
}

func handleAuthUnlock(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authUnlockParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	if err := session.UnlockWithKey(ctx, remote, p.RecoveryKey); err != nil {
		return nil, err
	}
	return authStatus(remote)
}

type authTokenParams struct {
	Remote string `json:"remote"`
}

type authTokenResult struct {
	Remote string `json:"remote"`
	Token  string `json:"token"`
}

// handleAuthToken hands back the cached bearer token so the caller (e.g. the
// Electron main process) can make plain HTTPS calls to server endpoints that
// don't need local crypto — billing, profile, member reads. The token isn't
// encryption key material the way the account/data/recovery keys are, so
// unlike those it's fine for it to leave this process.
func handleAuthToken(_ context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authTokenParams](params)
	if err != nil {
		return nil, err
	}
	remote := remoteOrDefault(p.Remote)
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, err
	}
	return authTokenResult{Remote: remote, Token: token}, nil
}

type authRecoverParams struct {
	Remote      string `json:"remote"`
	Email       string `json:"email"`
	RecoveryKey string `json:"recoveryKey"`
	NewPassword string `json:"newPassword"`
}

func handleAuthRecover(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[authRecoverParams](params)
	if err != nil {
		return nil, err
	}
	if len(p.NewPassword) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	remote := remoteOrDefault(p.Remote)
	if err := session.Recover(ctx, remote, p.Email, p.RecoveryKey, p.NewPassword); err != nil {
		return nil, err
	}
	return authStatus(remote)
}

// RegisterWorkspaceMethods wires the workspace.* methods onto s.
func RegisterWorkspaceMethods(s *Server) {
	s.Handle("workspace.list", handleWorkspaceList)
	s.Handle("workspace.init", handleWorkspaceInit)
	s.Handle("workspace.clone", handleWorkspaceClone)
	s.Handle("workspace.syncNow", handleWorkspaceSyncNow)
	s.Handle("workspace.history", handleWorkspaceHistory)
	s.Handle("workspace.members.list", handleWorkspaceMembersList)
	s.Handle("workspace.members.invite", handleWorkspaceMembersInvite)
	s.Handle("workspace.members.revoke", handleWorkspaceMembersRevoke)
}

type workspaceInfo struct {
	Dir         string `json:"dir"`
	WorkspaceID string `json:"workspaceId,omitempty"`
	// Name is empty for a workspace cloned by raw ID rather than by
	// "owner/name" slug (see config.Config.Name) — callers should fall back
	// to WorkspaceID or Dir for display in that case.
	Name   string `json:"name,omitempty"`
	Remote string `json:"remote,omitempty"`
	// Locked reflects actual access state — no data key cached for this
	// workspace on this device yet (pending `smuggle unlock`), or its local
	// config couldn't even be read. It does NOT mean "the daemon hasn't
	// gotten to it yet": Status can be absent on a fully unlocked workspace
	// simply because the background agent hasn't reconciled it into its
	// watch list on this tick (its Reconcile interval, not instant).
	Locked bool             `json:"locked"`
	Status *workspaceStatus `json:"status,omitempty"`
}

// workspaceStatus is a JSON-safe, camelCase view of daemon.Status — that
// type has no json tags (it's not meant to cross a wire on its own), so
// marshaling it directly would send Go's exported field names (State,
// LastSyncedAt, ...) instead of what every client-side type here expects.
type workspaceStatus struct {
	State string `json:"state"`
	// At is when this report was generated, set for every terminal (idle or
	// error) report — unlike LastSyncedAt, which is only meaningful on a
	// successful sync, this lets a history list timestamp failures too.
	At           time.Time   `json:"at"`
	LastSyncedAt time.Time   `json:"lastSyncedAt"`
	LastError    string      `json:"lastError,omitempty"`
	LastResult   *syncResult `json:"lastResult,omitempty"`
}

func toWorkspaceStatus(st daemon.Status) workspaceStatus {
	ws := workspaceStatus{State: st.State, At: st.At, LastSyncedAt: st.LastSyncedAt, LastError: st.LastError}
	if st.LastResult != nil {
		r := toSyncResult(st.LastResult)
		ws.LastResult = &r
	}
	return ws
}

func handleWorkspaceList(_ context.Context, _ json.RawMessage) (any, error) {
	dirs, err := registry.List()
	if err != nil {
		return nil, err
	}
	snap := agent.Snapshot()
	ks, err := keystore.Open()
	if err != nil {
		return nil, err
	}

	out := make([]workspaceInfo, 0, len(dirs))
	for _, dir := range dirs {
		info := workspaceInfo{Dir: dir}
		cfg, err := config.Load(dir)
		if err != nil {
			info.Locked = true
			out = append(out, info)
			continue
		}
		info.WorkspaceID = cfg.WorkspaceID
		info.Name = cfg.Name
		info.Remote = cfg.Remote
		if _, ok, _ := ks.Get(keystore.DataKeyKey(cfg.WorkspaceID)); !ok {
			info.Locked = true
		}
		if st, ok := snap[dir]; ok {
			ws := toWorkspaceStatus(st)
			info.Status = &ws
		}
		out = append(out, info)
	}
	return out, nil
}

type workspaceHistoryParams struct {
	Dir string `json:"dir"`
}

// handleWorkspaceHistory returns a workspace's recent sync outcomes, oldest
// first — the daemon's own bounded log (see agent.History), not a durable
// version history (that's the deferred smuggle log/restore feature).
func handleWorkspaceHistory(_ context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceHistoryParams](params)
	if err != nil {
		return nil, err
	}
	h := agent.History(p.Dir)
	out := make([]workspaceStatus, len(h))
	for i, st := range h {
		out[i] = toWorkspaceStatus(st)
	}
	return out, nil
}

// decodeParams unmarshals params into T, tolerating an absent/empty params
// field (zero value) since not every method requires arguments.
func decodeParams[T any](params json.RawMessage) (T, error) {
	var p T
	if len(params) == 0 {
		return p, nil
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return p, fmt.Errorf("invalid params: %w", err)
	}
	return p, nil
}
