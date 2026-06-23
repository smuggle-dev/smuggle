// Package sync implements the three-way sync engine: it reconciles the local
// disk, the last-synced base, and the server's latest manifest, uploading and
// downloading encrypted blobs and pushing a new manifest snapshot.
//
// Conflict policy is Dropbox-style: when a file changed both locally and
// remotely in incompatible ways, the remote version wins on disk and the local
// version is preserved beside it as a "(conflicted copy ...)" — never lost.
package sync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/smuggle-dev/smuggle/internal/api"
	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/core"
	"github.com/smuggle-dev/smuggle/internal/crypto"
	"github.com/smuggle-dev/smuggle/internal/index"
)

// Engine owns one workspace's sync state.
type Engine struct {
	Store   *index.Store
	Matcher *config.Matcher
	Keys    *crypto.Keys
	Client  *api.Client
	Device  string
}

// Result summarises one sync cycle for logging.
type Result struct {
	Uploaded   int
	Downloaded int
	Deleted    int
	Conflicts  []string
	Pushed     bool
	Version    int
}

const maxRetries = 5

// Sync runs reconciliation cycles, retrying on manifest version conflicts
// (another device pushed first) until it converges.
func (e *Engine) Sync(ctx context.Context) (*Result, error) {
	for attempt := 0; attempt < maxRetries; attempt++ {
		res, err := e.syncOnce(ctx)
		if errors.Is(err, api.ErrVersionConflict) {
			continue // someone pushed first; re-read remote and retry
		}
		if err != nil {
			return nil, err
		}
		return res, nil
	}
	return nil, fmt.Errorf("sync did not converge after %d attempts", maxRetries)
}

func (e *Engine) syncOnce(ctx context.Context) (*Result, error) {
	root := e.Store.Root()
	base, err := e.Store.LoadBase()
	if err != nil {
		return nil, fmt.Errorf("load base: %w", err)
	}
	local, err := index.Scan(root, e.Matcher, e.Keys, base)
	if err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	remote, remoteVersion, err := e.fetchRemote(ctx)
	if err != nil {
		return nil, err
	}

	merged, plan := reconcile(base, local, remote)
	res := &Result{Conflicts: plan.conflicts, Version: remoteVersion}

	// 1. Preserve local versions that lost a conflict (before overwriting).
	for _, path := range plan.conflicts {
		if err := writeConflictCopy(root, path); err != nil {
			return nil, fmt.Errorf("conflict copy %s: %w", path, err)
		}
	}
	// 2. Apply remote-origin writes and deletes to disk.
	for path, entry := range plan.diskWrite {
		if err := e.materialize(ctx, root, path, entry); err != nil {
			return nil, fmt.Errorf("write %s: %w", path, err)
		}
		res.Downloaded++
	}
	for path := range plan.diskDelete {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("delete %s: %w", path, err)
		}
		res.Deleted++
	}
	// 3. Upload blobs for local-origin entries the server doesn't have yet.
	remoteBlobs := blobSet(remote)
	for _, entry := range merged.Entries {
		if remoteBlobs[entry.BlobID] {
			continue // already on the server
		}
		if err := e.upload(ctx, root, entry); err != nil {
			return nil, fmt.Errorf("upload %s: %w", entry.Path, err)
		}
		res.Uploaded++
	}

	// 4. Push a new manifest only if our merged state differs from the server's.
	if len(core.Diff(remote, merged)) > 0 {
		merged.Device = e.Device
		merged.Version = remoteVersion
		ct, err := e.Keys.Encrypt(mustJSON(merged))
		if err != nil {
			return nil, err
		}
		newVersion, err := e.Client.PushManifest(ctx, remoteVersion, ct)
		if err != nil {
			return nil, err // ErrVersionConflict bubbles up for retry
		}
		merged.Version = newVersion
		res.Pushed = true
		res.Version = newVersion
	} else {
		merged.Version = remoteVersion
	}

	if err := e.Store.SaveBase(merged); err != nil {
		return nil, fmt.Errorf("save base: %w", err)
	}
	return res, nil
}

func (e *Engine) fetchRemote(ctx context.Context) (*core.Manifest, int, error) {
	ct, version, exists, err := e.Client.GetManifest(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("get manifest: %w", err)
	}
	if !exists {
		return core.NewManifest(), 0, nil
	}
	pt, err := e.Keys.Decrypt(ct)
	if err != nil {
		return nil, 0, fmt.Errorf("decrypt manifest: %w", err)
	}
	var m core.Manifest
	if err := fromJSON(pt, &m); err != nil {
		return nil, 0, fmt.Errorf("parse manifest: %w", err)
	}
	if m.Entries == nil {
		m.Entries = map[string]core.Entry{}
	}
	return &m, version, nil
}

// materialize downloads, decrypts, and writes a remote entry to disk, stamping
// its mtime so the next scan doesn't see it as a local change.
func (e *Engine) materialize(ctx context.Context, root, path string, entry core.Entry) error {
	ct, err := e.Client.GetBlob(ctx, entry.BlobID)
	if err != nil {
		return err
	}
	pt, err := e.Keys.Decrypt(ct)
	if err != nil {
		return fmt.Errorf("decrypt blob: %w", err)
	}
	full := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if entry.Executable {
		mode = 0o755
	}
	if err := os.WriteFile(full, pt, mode); err != nil {
		return err
	}
	mt := time.Unix(0, entry.ModTimeNs)
	return os.Chtimes(full, mt, mt)
}

// upload reads a local file, encrypts it, and stores it under its blob id.
func (e *Engine) upload(ctx context.Context, root string, entry core.Entry) error {
	full := filepath.Join(root, filepath.FromSlash(entry.Path))
	pt, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	ct, err := e.Keys.Encrypt(pt)
	if err != nil {
		return err
	}
	return e.Client.PutBlob(ctx, entry.BlobID, ct)
}

func writeConflictCopy(root, path string) error {
	full := filepath.Join(root, filepath.FromSlash(path))
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // nothing local to preserve
		}
		return err
	}
	ext := filepath.Ext(full)
	stamp := time.Now().Format("2006-01-02 150405")
	copyPath := full[:len(full)-len(ext)] + " (conflicted copy " + stamp + ")" + ext
	return os.WriteFile(copyPath, data, 0o644)
}

func blobSet(m *core.Manifest) map[string]bool {
	s := make(map[string]bool, len(m.Entries))
	for _, e := range m.Entries {
		s[e.BlobID] = true
	}
	return s
}
