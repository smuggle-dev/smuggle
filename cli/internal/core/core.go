// Package core holds the data types shared across the client: file entries and
// the manifest (the snapshot of a workspace at a point in time). Keeping them
// in one dependency-free package avoids import cycles between scan/index/sync.
package core

// Entry describes one file in a workspace. Paths are workspace-relative and use
// forward slashes regardless of OS. BlobID is the content-addressed id
// (crypto.Keys.BlobID) used to fetch the encrypted contents.
type Entry struct {
	Path       string `json:"path"`
	BlobID     string `json:"blob_id"`
	Size       int64  `json:"size"`
	ModTimeNs  int64  `json:"mtime_ns"`
	Executable bool   `json:"exec,omitempty"`
}

// Manifest is a full snapshot of a workspace's files. The plaintext manifest is
// encrypted before it ever leaves the device; the server stores only ciphertext
// and the assigned Version. Entries are keyed by Path.
type Manifest struct {
	Version int              `json:"version"`
	Device  string           `json:"device"`
	Entries map[string]Entry `json:"entries"`
}

// NewManifest returns an empty manifest.
func NewManifest() *Manifest {
	return &Manifest{Entries: map[string]Entry{}}
}

// Clone returns a deep copy of the manifest's entries with the given version and
// device, leaving the receiver untouched.
func (m *Manifest) Clone() *Manifest {
	out := &Manifest{Version: m.Version, Device: m.Device, Entries: make(map[string]Entry, len(m.Entries))}
	for k, v := range m.Entries {
		out.Entries[k] = v
	}
	return out
}

// Change describes how a single path differs between two manifests.
type Change struct {
	Path string
	Kind ChangeKind
	// Entry is the new state (added/modified). Nil for Deleted.
	Entry *Entry
}

// ChangeKind enumerates the kinds of difference between two manifests.
type ChangeKind int

const (
	Added ChangeKind = iota
	Modified
	Deleted
)

func (k ChangeKind) String() string {
	switch k {
	case Added:
		return "added"
	case Modified:
		return "modified"
	case Deleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// Diff reports the changes needed to turn `from` into `to` (i.e. what `to` has
// that `from` does not). A path present in both with a different BlobID is
// Modified; present only in `to` is Added; present only in `from` is Deleted.
func Diff(from, to *Manifest) []Change {
	var changes []Change
	for path, e := range to.Entries {
		old, ok := from.Entries[path]
		if !ok {
			ne := e
			changes = append(changes, Change{Path: path, Kind: Added, Entry: &ne})
		} else if old.BlobID != e.BlobID {
			ne := e
			changes = append(changes, Change{Path: path, Kind: Modified, Entry: &ne})
		}
	}
	for path := range from.Entries {
		if _, ok := to.Entries[path]; !ok {
			changes = append(changes, Change{Path: path, Kind: Deleted})
		}
	}
	return changes
}

// Changed reports whether the entry for path differs between the two manifests
// (treating absence on either side as a change).
func Changed(a, b *Manifest, path string) bool {
	ea, oka := a.Entries[path]
	eb, okb := b.Entries[path]
	if oka != okb {
		return true
	}
	if !oka {
		return false
	}
	return ea.BlobID != eb.BlobID
}
