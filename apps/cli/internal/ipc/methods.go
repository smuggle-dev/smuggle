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
	remote := p.Remote
	if remote == "" {
		remote = defaultRemote()
	}
	ks, err := keystore.Open()
	if err != nil {
		return nil, err
	}
	_, loggedIn, err := ks.Get(keystore.TokenKey(remote))
	if err != nil {
		return nil, err
	}
	_, unlocked, err := ks.Get(keystore.AccountKeyKey(remote))
	if err != nil {
		return nil, err
	}
	return authStatusResult{Remote: remote, LoggedIn: loggedIn, Unlocked: unlocked}, nil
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
