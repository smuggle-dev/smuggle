// Package workspace wires together a workspace's config, local state, keys, API
// client, and sync engine. Secrets come from the OS keychain (keystore):
//
//   - the account access token (per server),
//   - the user's account key (per server) — cached after login,
//   - optionally the workspace data key (cached after first unwrap).
//
// The data key is unwrapped from the account key the first time, then cached, so
// new workspaces sync with no password prompt.
package workspace

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/index"
	"github.com/smuggle-dev/smuggle/internal/keystore"
	"github.com/smuggle-dev/smuggle/internal/sync"
)

var (
	ErrNotLoggedIn = fmt.Errorf("not logged in: run `smuggle login`")
	ErrLocked      = fmt.Errorf("locked on this device: run `smuggle unlock`")
)

// Workspace is an opened, ready-to-sync workspace.
type Workspace struct {
	Dir     string
	Cfg     *config.Config
	State   *index.State
	Store   *index.Store
	Matcher *config.Matcher
	Engine  *sync.Engine
}

// Open loads an existing workspace at dir, pulling secrets from the keystore.
func Open(dir string) (*Workspace, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("not a smuggle workspace (%s missing?): %w", config.ConfigName, err)
	}
	store, err := index.Open(dir)
	if err != nil {
		return nil, err
	}
	st, err := store.LoadState()
	if err != nil {
		return nil, fmt.Errorf("loading workspace state: %w", err)
	}

	ks, err := keystore.Open()
	if err != nil {
		return nil, err
	}
	token, ok, err := ks.Get(keystore.TokenKey(cfg.Remote))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotLoggedIn
	}
	client := api.New(cfg.Remote, st.WorkspaceID, token)

	dataKey, err := resolveDataKey(ks, client, cfg.Remote, st.WorkspaceID)
	if err != nil {
		return nil, err
	}
	keys, err := crypto.KeysFromDataKey(dataKey)
	if err != nil {
		return nil, err
	}

	matcher := config.NewMatcher(cfg)
	engine := &sync.Engine{Store: store, Matcher: matcher, Keys: keys, Client: client, Device: st.Device}
	return &Workspace{Dir: dir, Cfg: cfg, State: st, Store: store, Matcher: matcher, Engine: engine}, nil
}

// resolveDataKey returns the workspace data key: the cached copy if present,
// otherwise it unwraps the server's wrapped data key with the cached account key
// and caches the result. It handles both standard account-key wrapping and
// ECIES member-key wrapping.
func resolveDataKey(ks keystore.Store, client *api.Client, remote, workspaceID string) ([]byte, error) {
	if dkB64, ok, err := ks.Get(keystore.DataKeyKey(workspaceID)); err != nil {
		return nil, err
	} else if ok {
		return base64.StdEncoding.DecodeString(dkB64)
	}

	wrappedB64, keyType, err := client.GetWrappedDataKey(context.Background())
	if err != nil {
		return nil, err
	}
	wrapped, err := base64.StdEncoding.DecodeString(wrappedB64)
	if err != nil {
		return nil, err
	}

	akB64, ok, err := ks.Get(keystore.AccountKeyKey(remote))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrLocked
	}
	accountKey, err := base64.StdEncoding.DecodeString(akB64)
	if err != nil {
		return nil, err
	}

	var dataKey []byte
	switch keyType {
	case "ecies":
		_, privKey, err := crypto.X25519KeypairFromAccountKey(accountKey)
		if err != nil {
			return nil, err
		}
		dataKey, err = crypto.OpenFromSender(privKey, wrapped, crypto.InviteInfo)
		if err != nil {
			return nil, fmt.Errorf("unwrapping workspace key (ECIES): %w", err)
		}
	default:
		dataKey, err = crypto.Open(accountKey, wrapped)
		if err != nil {
			return nil, fmt.Errorf("unwrapping workspace key: %w", err)
		}
	}
	_ = ks.Set(keystore.DataKeyKey(workspaceID), base64.StdEncoding.EncodeToString(dataKey))
	return dataKey, nil
}
