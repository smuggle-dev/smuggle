package workspace

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/device"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/registry"
	"github.com/smuggle-dev/smuggle/internal/session"
	"github.com/smuggle-dev/smuggle/internal/sync"
)

// ValidNamePattern is the allowed shape for a new workspace's name.
var ValidNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,49}$`)

// ValidName reports whether name is an acceptable workspace name.
func ValidName(name string) bool { return ValidNamePattern.MatchString(name) }

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// Init creates a new workspace: registers it with the server (a random data
// key wrapped by the account key), writes local config/state, registers it
// with the background agent, and does an initial sync. Requires this device
// to be logged in and unlocked (session.LoadToken / session.LoadAccountKey).
func Init(ctx context.Context, remote, name, dir string) (*Workspace, *sync.Result, error) {
	if !ValidName(name) {
		return nil, nil, fmt.Errorf("invalid workspace name %q: must match %s", name, ValidNamePattern.String())
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, config.ConfigName)); err == nil {
		return nil, nil, fmt.Errorf("%s already exists here; already a workspace", config.ConfigName)
	}
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, nil, err
	}
	accountKey, err := session.LoadAccountKey(remote)
	if err != nil {
		return nil, nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}

	// Random workspace data key, wrapped by the account key.
	dataKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, nil, err
	}
	wrappedData, err := crypto.Seal(accountKey, dataKey)
	if err != nil {
		return nil, nil, err
	}
	wsID, err := api.CreateWorkspace(ctx, remote, token, name, b64(wrappedData))
	if err != nil {
		return nil, nil, fmt.Errorf("registering workspace: %w", err)
	}

	cfg := &config.Config{
		WorkspaceID: wsID,
		Name:        name,
		Remote:      remote,
		Ignore:      []string{},
		LocalOnly:   []string{},
		Sync:        config.SyncConfig{DebounceMs: 500},
	}
	if err := cfg.Save(dir); err != nil {
		return nil, nil, err
	}
	dev, err := device.Get()
	if err != nil {
		return nil, nil, err
	}
	store, err := index.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	if err := store.SaveState(&index.State{WorkspaceID: wsID, Device: dev.ID}); err != nil {
		return nil, nil, err
	}
	// Cache the unwrapped data key and register for the background agent.
	ks, err := keystore.Open()
	if err != nil {
		return nil, nil, err
	}
	if err := ks.Set(keystore.DataKeyKey(wsID), b64(dataKey)); err != nil {
		return nil, nil, err
	}
	if err := registry.Add(dir); err != nil {
		return nil, nil, err
	}

	ws, err := Open(dir)
	if err != nil {
		return nil, nil, err
	}
	res, err := ws.Engine.Sync(ctx)
	if err != nil {
		return nil, nil, err
	}
	return ws, res, nil
}

// Clone materializes an existing workspace on this machine: resolves a
// username/slug (e.g. "alice/my-project") to a workspace ID if needed,
// writes local config/state, registers it with the background agent, and
// does an initial sync (which unwraps and caches the data key via the
// account key). Requires this device to be logged in and unlocked.
func Clone(ctx context.Context, remote, wsIDOrSlug, dir string) (*Workspace, *sync.Result, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, config.ConfigName)); err == nil {
		return nil, nil, fmt.Errorf("%s already a workspace", dir)
	}
	// Must be logged in: the account key (from login) unwraps the workspace
	// key — no recovery key needed here.
	token, err := session.LoadToken(remote)
	if err != nil {
		return nil, nil, err
	}
	if _, err := session.LoadAccountKey(remote); err != nil {
		return nil, nil, err
	}

	wsID := wsIDOrSlug
	var name string // only known when cloning by "owner/name" slug, not by raw ID
	if strings.Contains(wsIDOrSlug, "/") {
		parts := strings.SplitN(wsIDOrSlug, "/", 2)
		name = parts[1]
		wsID, err = api.ResolveSlug(ctx, remote, token, parts[0], parts[1])
		if err != nil {
			return nil, nil, fmt.Errorf("resolving workspace slug: %w", err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}

	cfg := &config.Config{
		WorkspaceID: wsID,
		Name:        name,
		Remote:      remote,
		Ignore:      []string{},
		LocalOnly:   []string{},
		Sync:        config.SyncConfig{DebounceMs: 500},
	}
	if err := cfg.Save(dir); err != nil {
		return nil, nil, err
	}
	dev, err := device.Get()
	if err != nil {
		return nil, nil, err
	}
	store, err := index.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	if err := store.SaveState(&index.State{WorkspaceID: wsID, Device: dev.ID}); err != nil {
		return nil, nil, err
	}
	if err := registry.Add(dir); err != nil {
		return nil, nil, err
	}

	// Open unwraps + caches the data key (via the account key) and syncs.
	ws, err := Open(dir)
	if err != nil {
		return nil, nil, err
	}
	res, err := ws.Engine.Sync(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("initial sync: %w", err)
	}
	return ws, res, nil
}

// Invite grants targetUsername access to the workspace at dir: fetches their
// X25519 public key, ECIES-seals a copy of the workspace's data key for them,
// and registers the membership server-side. The workspace must already be
// open (data key cached) on this device — run session.UnlockWithKey /
// smuggle unlock first if not.
func Invite(ctx context.Context, dir, targetUsername string) error {
	cfg, err := config.Load(dir)
	if err != nil {
		return fmt.Errorf("not a smuggle workspace: %w", err)
	}
	token, err := session.LoadToken(cfg.Remote)
	if err != nil {
		return err
	}

	ks, err := keystore.Open()
	if err != nil {
		return err
	}
	dkB64, ok, err := ks.Get(keystore.DataKeyKey(cfg.WorkspaceID))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("workspace is locked on this device: run `smuggle unlock` then open the workspace first")
	}
	dataKey, err := base64.StdEncoding.DecodeString(dkB64)
	if err != nil {
		return err
	}

	userID, pubKeyB64, err := api.GetUserPubKey(ctx, cfg.Remote, token, targetUsername)
	if err != nil {
		return fmt.Errorf("fetching public key for %s: %w", targetUsername, err)
	}
	recipientPubKey, err := base64.StdEncoding.DecodeString(pubKeyB64)
	if err != nil {
		return fmt.Errorf("decoding recipient public key: %w", err)
	}
	wrappedForRecipient, err := crypto.SealForRecipient(recipientPubKey, dataKey, crypto.InviteInfo)
	if err != nil {
		return fmt.Errorf("encrypting data key for recipient: %w", err)
	}
	if err := api.AddMember(ctx, cfg.Remote, token, cfg.WorkspaceID, userID, b64(wrappedForRecipient), "member"); err != nil {
		return fmt.Errorf("adding member: %w", err)
	}
	return nil
}

// Revoke removes targetUsername's access to the workspace at dir. This does
// not rotate the workspace's data key — a revoked member keeps whatever they
// already synced before revocation (see docs/ARCHITECTURE.md).
func Revoke(ctx context.Context, dir, targetUsername string) error {
	cfg, err := config.Load(dir)
	if err != nil {
		return fmt.Errorf("not a smuggle workspace: %w", err)
	}
	token, err := session.LoadToken(cfg.Remote)
	if err != nil {
		return err
	}
	userID, err := api.GetUser(ctx, cfg.Remote, token, targetUsername)
	if err != nil {
		return fmt.Errorf("resolving user %s: %w", targetUsername, err)
	}
	if err := api.RemoveMember(ctx, cfg.Remote, token, cfg.WorkspaceID, userID); err != nil {
		return fmt.Errorf("revoking access: %w", err)
	}
	return nil
}

// Members lists the workspace's collaborators.
func Members(ctx context.Context, dir string) ([]api.Member, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("not a smuggle workspace: %w", err)
	}
	token, err := session.LoadToken(cfg.Remote)
	if err != nil {
		return nil, err
	}
	return api.ListMembers(ctx, cfg.Remote, token, cfg.WorkspaceID)
}
