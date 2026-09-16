package ipc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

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
	return "https://smuggle.dev"
}

// RegisterAuthMethods wires the auth.* methods onto s.
func RegisterAuthMethods(s *Server) {
	s.Handle("auth.status", handleAuthStatus)
	s.Handle("auth.login", handleAuthLogin)
	s.Handle("auth.register", handleAuthRegister)
	s.Handle("auth.logout", handleAuthLogout)
	s.Handle("auth.unlock", handleAuthUnlock)
	s.Handle("auth.token", handleAuthToken)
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

// RegisterWorkspaceMethods wires the workspace.* methods onto s.
func RegisterWorkspaceMethods(s *Server) {
	s.Handle("workspace.list", handleWorkspaceList)
}

type workspaceInfo struct {
	Dir         string         `json:"dir"`
	WorkspaceID string         `json:"workspaceId,omitempty"`
	Remote      string         `json:"remote,omitempty"`
	// Locked is true when the daemon isn't actively watching this
	// workspace yet — either it's still locked (pending `smuggle unlock`)
	// or its local config couldn't be read.
	Locked bool           `json:"locked"`
	Status *daemon.Status `json:"status,omitempty"`
}

func handleWorkspaceList(_ context.Context, _ json.RawMessage) (any, error) {
	dirs, err := registry.List()
	if err != nil {
		return nil, err
	}
	snap := agent.Snapshot()

	out := make([]workspaceInfo, 0, len(dirs))
	for _, dir := range dirs {
		info := workspaceInfo{Dir: dir}
		if cfg, err := config.Load(dir); err == nil {
			info.WorkspaceID = cfg.WorkspaceID
			info.Remote = cfg.Remote
		}
		if st, ok := snap[dir]; ok {
			st := st // copy out of the loop variable before taking its address
			info.Status = &st
		} else {
			info.Locked = true
		}
		out = append(out, info)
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
