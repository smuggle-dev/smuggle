package ipc

import (
	"context"
	"encoding/json"

	"github.com/smuggle-dev/smuggle/internal/sync"
	"github.com/smuggle-dev/smuggle/internal/workspace"
)

type workspaceInitParams struct {
	Remote string `json:"remote"`
	Name   string `json:"name"`
	Dir    string `json:"dir"`
}

// syncResult is a JSON-safe view of sync.Result (all its fields are already
// plain data, but declared here explicitly rather than returning the type
// directly, to keep the ipc wire format decoupled from internal/sync's).
type syncResult struct {
	Uploaded   int      `json:"uploaded"`
	Downloaded int      `json:"downloaded"`
	Deleted    int      `json:"deleted"`
	Conflicts  []string `json:"conflicts,omitempty"`
	Pushed     bool     `json:"pushed"`
	Version    int      `json:"version"`
}

func toSyncResult(r *sync.Result) syncResult {
	if r == nil {
		return syncResult{}
	}
	return syncResult{
		Uploaded: r.Uploaded, Downloaded: r.Downloaded, Deleted: r.Deleted,
		Conflicts: r.Conflicts, Pushed: r.Pushed, Version: r.Version,
	}
}

type workspaceInitResult struct {
	Dir         string     `json:"dir"`
	WorkspaceID string     `json:"workspaceId"`
	Sync        syncResult `json:"sync"`
}

func handleWorkspaceInit(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceInitParams](params)
	if err != nil {
		return nil, err
	}
	ws, res, err := workspace.Init(ctx, remoteOrDefault(p.Remote), p.Name, p.Dir)
	if err != nil {
		return nil, err
	}
	return workspaceInitResult{Dir: ws.Dir, WorkspaceID: ws.State.WorkspaceID, Sync: toSyncResult(res)}, nil
}

type workspaceCloneParams struct {
	Remote        string `json:"remote"`
	WorkspaceSlug string `json:"workspaceSlug"` // a workspace ID (wsp_...) or "username/name" slug
	Dir           string `json:"dir"`
}

type workspaceCloneResult struct {
	Dir         string     `json:"dir"`
	WorkspaceID string     `json:"workspaceId"`
	Sync        syncResult `json:"sync"`
}

func handleWorkspaceClone(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceCloneParams](params)
	if err != nil {
		return nil, err
	}
	ws, res, err := workspace.Clone(ctx, remoteOrDefault(p.Remote), p.WorkspaceSlug, p.Dir)
	if err != nil {
		return nil, err
	}
	return workspaceCloneResult{Dir: ws.Dir, WorkspaceID: ws.State.WorkspaceID, Sync: toSyncResult(res)}, nil
}

type workspaceDirParams struct {
	Dir string `json:"dir"`
}

// handleWorkspaceSyncNow triggers an immediate sync outside the daemon's own
// debounce/poll loop — e.g. for a manual "sync now" button in the UI.
func handleWorkspaceSyncNow(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceDirParams](params)
	if err != nil {
		return nil, err
	}
	ws, err := workspace.Open(p.Dir)
	if err != nil {
		return nil, err
	}
	res, err := ws.Engine.Sync(ctx)
	if err != nil {
		return nil, err
	}
	return toSyncResult(res), nil
}

type memberInfo struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func handleWorkspaceMembersList(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceDirParams](params)
	if err != nil {
		return nil, err
	}
	members, err := workspace.Members(ctx, p.Dir)
	if err != nil {
		return nil, err
	}
	out := make([]memberInfo, len(members))
	for i, m := range members {
		out[i] = memberInfo{Username: m.Username, Email: m.Email, Role: m.Role}
	}
	return out, nil
}

type workspaceMemberActionParams struct {
	Dir      string `json:"dir"`
	Username string `json:"username"`
}

func handleWorkspaceMembersInvite(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceMemberActionParams](params)
	if err != nil {
		return nil, err
	}
	if err := workspace.Invite(ctx, p.Dir, p.Username); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}

func handleWorkspaceMembersRevoke(ctx context.Context, params json.RawMessage) (any, error) {
	p, err := decodeParams[workspaceMemberActionParams](params)
	if err != nil {
		return nil, err
	}
	if err := workspace.Revoke(ctx, p.Dir, p.Username); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, nil
}
