package sync

import (
	"encoding/json"

	"github.com/smuggle-dev/smuggle/internal/core"
)

// plan captures the disk-side actions a sync cycle must perform.
type plan struct {
	diskWrite  map[string]core.Entry // remote-origin entries to materialize
	diskDelete map[string]struct{}   // paths to remove locally
	conflicts  []string              // local files to preserve as conflict copies
}

// reconcile performs a pure three-way merge of base (last synced), local (disk),
// and remote (server) manifests. It returns the merged target manifest (full
// desired state, version unset) and the disk actions needed to reach it.
//
// Per path, with localChanged/remoteChanged measured against base:
//   - neither changed  -> keep as-is
//   - only local       -> take local (will be uploaded/pushed)
//   - only remote      -> take remote (materialize on disk)
//   - both, converged  -> take the agreed result, no conflict
//   - both, divergent  -> CONFLICT: remote wins on disk, local preserved as copy
func reconcile(base, local, remote *core.Manifest) (*core.Manifest, plan) {
	merged := core.NewManifest()
	p := plan{
		diskWrite:  map[string]core.Entry{},
		diskDelete: map[string]struct{}{},
	}

	for path := range allPaths(base, local, remote) {
		l, hasL := local.Entries[path]
		r, hasR := remote.Entries[path]
		localChanged := core.Changed(base, local, path)
		remoteChanged := core.Changed(base, remote, path)

		switch {
		case !localChanged && !remoteChanged:
			if hasL {
				merged.Entries[path] = l
			}

		case localChanged && !remoteChanged:
			if hasL {
				merged.Entries[path] = l
			}
			// local deletion: omit from merged (propagates as a remote delete)

		case !localChanged && remoteChanged:
			if hasR {
				merged.Entries[path] = r
				p.diskWrite[path] = r
			} else {
				p.diskDelete[path] = struct{}{}
			}

		default: // both changed
			if sameState(hasL, l, hasR, r) {
				if hasR {
					merged.Entries[path] = r
				}
				break
			}
			// Divergent: preserve local, let remote win on disk.
			if hasL {
				p.conflicts = append(p.conflicts, path)
			}
			if hasR {
				merged.Entries[path] = r
				p.diskWrite[path] = r
			} else {
				p.diskDelete[path] = struct{}{}
			}
		}
	}
	return merged, p
}

func sameState(hasL bool, l core.Entry, hasR bool, r core.Entry) bool {
	if hasL != hasR {
		return false
	}
	if !hasL {
		return true // both deleted
	}
	return l.BlobID == r.BlobID
}

func allPaths(ms ...*core.Manifest) map[string]struct{} {
	set := map[string]struct{}{}
	for _, m := range ms {
		for p := range m.Entries {
			set[p] = struct{}{}
		}
	}
	return set
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func fromJSON(data []byte, v any) error { return json.Unmarshal(data, v) }
