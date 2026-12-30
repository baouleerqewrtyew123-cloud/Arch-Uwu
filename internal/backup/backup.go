// Package backup implements snapshots of the files arch-uwu is about to touch.
//
// A snapshot records, for every path, whether it existed and (if so) a copy of
// its content. Restoring a snapshot puts existing files back and removes the
// files that did not exist before, so "undo" is exact.
package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
)

// Entry is one file inside a snapshot.
type Entry struct {
	Path    string `json:"path"`
	Existed bool   `json:"existed"`
	Stored  string `json:"stored,omitempty"` // file name inside the snapshot dir
	Mode    uint32 `json:"mode,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	Root    bool   `json:"root,omitempty"` // needs administrator rights to restore
}

// RootOp is one privileged file operation requested by Restore.
type RootOp struct {
	Path   string
	Data   []byte
	Mode   fs.FileMode
	Remove bool
}

// Snapshot is the manifest of one backup.
type Snapshot struct {
	ID      string    `json:"id"`
	Label   string    `json:"label"`
	Created time.Time `json:"created"`
	Entries []Entry   `json:"entries"`
}

// Manager stores snapshots under Root.
//
// ReadRoot and ApplyRoot are the seams for root-owned files (SDDM). Both are
// optional: ReadRoot defaults to a plain read, and a snapshot that contains
// Root entries cannot be restored without ApplyRoot (an error is returned
// BEFORE anything is changed). ApplyRoot receives every privileged operation
// of one restore at once, so the caller can use a single sudo call.
type Manager struct {
	Root      string
	ReadRoot  func(path string) ([]byte, error)
	ApplyRoot func(ops []RootOp) error
}

// DefaultRoot returns $XDG_DATA_HOME/arch-uwu/backups (~/.local/share by default).
func DefaultRoot() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "arch-uwu", "backups"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "arch-uwu", "backups"), nil
}

// New returns a Manager rooted at DefaultRoot.
func New() (*Manager, error) {
	root, err := DefaultRoot()
	if err != nil {
		return nil, err
	}
	return &Manager{Root: root}, nil
}

// Snapshot copies the current state of paths into a new snapshot.
// Missing paths are recorded as "did not exist".
func (m *Manager) Snapshot(label string, paths []string) (*Snapshot, error) {
	return m.SnapshotWith(label, paths, nil)
}

// SnapshotWith is Snapshot with an explicit set of root-owned paths. Paths
// the current user cannot write are treated as root-owned as well.
func (m *Manager) SnapshotWith(label string, paths []string, root map[string]bool) (*Snapshot, error) {
	if err := os.MkdirAll(m.Root, 0o700); err != nil {
		return nil, err
	}
	dir, id, err := m.newDir()
	if err != nil {
		return nil, err
	}
	snap := &Snapshot{ID: id, Label: label, Created: time.Now()}
	seen := map[string]bool{}
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		fi, err := os.Stat(p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			snap.Entries = append(snap.Entries, Entry{Path: p, Root: root[p] || unwritable(p)})
			continue
		case err != nil:
			os.RemoveAll(dir)
			return nil, err
		case !fi.Mode().IsRegular():
			os.RemoveAll(dir)
			return nil, fmt.Errorf("backup: %s is not a regular file", p)
		}
		isRoot := root[p] || unwritable(p)
		read := os.ReadFile
		if isRoot && m.ReadRoot != nil {
			read = m.ReadRoot
		}
		data, err := read(p)
		if err != nil {
			os.RemoveAll(dir)
			return nil, err
		}
		stored := fmt.Sprintf("f%03d", len(snap.Entries))
		if err := os.WriteFile(filepath.Join(dir, stored), data, 0o600); err != nil {
			os.RemoveAll(dir)
			return nil, err
		}
		sum := sha256.Sum256(data)
		snap.Entries = append(snap.Entries, Entry{
			Path: p, Existed: true, Stored: stored,
			Mode: uint32(fi.Mode().Perm()), SHA256: hex.EncodeToString(sum[:]), Root: isRoot,
		})
	}
	manifest, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0o600); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return snap, nil
}

func (m *Manager) newDir() (dir, id string, err error) {
	base := time.Now().Format("20060102-150405")
	for i := 0; i < 1000; i++ {
		id = base
		if i > 0 {
			id = fmt.Sprintf("%s-%d", base, i+1)
		}
		dir = filepath.Join(m.Root, id)
		err = os.Mkdir(dir, 0o700)
		if err == nil {
			return dir, id, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", "", err
		}
	}
	return "", "", errors.New("backup: cannot allocate snapshot id")
}

// Get loads one snapshot manifest.
func (m *Manager) Get(id string) (*Snapshot, error) {
	data, err := os.ReadFile(filepath.Join(m.Root, id, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("backup: bad manifest in %s: %w", id, err)
	}
	return &s, nil
}

// List returns all readable snapshots, newest first. Broken ones are skipped.
func (m *Manager) List() ([]*Snapshot, error) {
	ents, err := os.ReadDir(m.Root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Snapshot
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if s, err := m.Get(e.Name()); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out, nil
}

// Restore puts a snapshot back. If only is non-empty, just those paths are
// restored ("restore individual configs"). Stored copies are verified first,
// so a corrupted backup never overwrites a good file.
func (m *Manager) Restore(id string, only ...string) error {
	snap, err := m.Get(id)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for _, p := range only {
		want[p] = true
	}
	type job struct {
		e    Entry
		data []byte
	}
	var jobs []job
	for _, e := range snap.Entries {
		if len(want) > 0 && !want[e.Path] {
			continue
		}
		j := job{e: e}
		if e.Existed {
			data, err := os.ReadFile(filepath.Join(m.Root, id, e.Stored))
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			if hex.EncodeToString(sum[:]) != e.SHA256 {
				return fmt.Errorf("backup: stored copy of %s is corrupted", e.Path)
			}
			j.data = data
		}
		jobs = append(jobs, j)
	}
	if len(jobs) == 0 {
		return errors.New("backup: nothing to restore")
	}
	var rootOps []RootOp
	for _, j := range jobs {
		if j.e.Root {
			rootOps = append(rootOps, RootOp{Path: j.e.Path, Data: j.data, Mode: fs.FileMode(j.e.Mode), Remove: !j.e.Existed})
		}
	}
	if len(rootOps) > 0 && m.ApplyRoot == nil {
		return fmt.Errorf("backup: %s needs administrator rights and no privileged writer is configured; nothing was restored", rootOps[0].Path)
	}
	var errs []error
	if len(rootOps) > 0 {
		errs = append(errs, m.ApplyRoot(rootOps))
	}
	for _, j := range jobs {
		if j.e.Root {
			continue
		}
		if j.e.Existed {
			errs = append(errs, fsx.WriteAtomic(j.e.Path, j.data, fs.FileMode(j.e.Mode)))
		} else {
			errs = append(errs, fsx.Remove(j.e.Path))
		}
	}
	return errors.Join(errs...)
}

// unwritable reports whether the current user cannot create or change path:
// the file (or, when it does not exist, its nearest existing parent) fails
// access(W_OK). Used to mark entries that need sudo to restore.
func unwritable(path string) bool {
	// Only system locations: a read-only file in $HOME (a Nix store symlink,
	// say) is not something sudo should touch.
	sys := false
	for _, pre := range []string{"/etc/", "/usr/", "/var/", "/opt/"} {
		if strings.HasPrefix(path, pre) {
			sys = true
		}
	}
	if !sys {
		return false
	}
	p := path
	for {
		if _, err := os.Lstat(p); err == nil {
			return syscall.Access(p, 2) != nil // W_OK
		}
		next := filepath.Dir(p)
		if next == p {
			return false
		}
		p = next
	}
}

// DefaultKeep is how many snapshots are kept by Prune callers.
const DefaultKeep = 50

// Prune deletes the oldest snapshots so that at most keep remain. Snapshots
// whose label starts with "keep:" (named backups made by the user) are never
// deleted and do not count towards keep. It returns how many were removed.
func (m *Manager) Prune(keep int) (int, error) {
	snaps, err := m.List()
	if err != nil {
		return 0, err
	}
	var auto []*Snapshot
	for _, s := range snaps {
		if !strings.HasPrefix(s.Label, "keep:") {
			auto = append(auto, s)
		}
	}
	removed := 0
	var errs []error
	for i := keep; i < len(auto); i++ { // List is newest first
		if err := os.RemoveAll(filepath.Join(m.Root, auto[i].ID)); err != nil {
			errs = append(errs, err)
			continue
		}
		removed++
	}
	return removed, errors.Join(errs...)
}
