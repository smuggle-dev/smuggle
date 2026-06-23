package index

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/smuggle-dev/smuggle/internal/config"
	"github.com/smuggle-dev/smuggle/internal/core"
)

// Hasher computes a content-addressed blob id for a piece of plaintext.
// crypto.Keys satisfies this; it is an interface here to keep index decoupled.
type Hasher interface {
	BlobID(plaintext []byte) string
}

// Scan walks the workspace rooted at `root`, honouring the matcher, and builds
// a manifest of the current on-disk state. Files whose size and mtime are
// unchanged from `base` reuse the cached BlobID without being re-read.
//
// Ignored directories are pruned. Ignored and local-only files are excluded
// from the manifest (local-only files stay on disk but never sync). Symlinks
// and other irregular files are skipped in the MVP.
func Scan(root string, m *config.Matcher, h Hasher, base *core.Manifest) (*core.Manifest, error) {
	out := core.NewManifest()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if m.IsIgnored(rel) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // skip symlinks, sockets, devices for the MVP
		}
		if m.IsIgnored(rel) || m.IsLocalOnly(rel) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := core.Entry{
			Path:       rel,
			Size:       info.Size(),
			ModTimeNs:  info.ModTime().UnixNano(),
			Executable: info.Mode()&0o111 != 0,
		}
		// Reuse the cached blob id when size+mtime are unchanged.
		if prev, ok := base.Entries[rel]; ok && prev.Size == entry.Size && prev.ModTimeNs == entry.ModTimeNs {
			entry.BlobID = prev.BlobID
		} else {
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("reading %s: %w", rel, err)
			}
			entry.BlobID = h.BlobID(data)
		}
		out.Entries[rel] = entry
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
