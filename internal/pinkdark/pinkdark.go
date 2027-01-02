// Package pinkdark implements the PinkDark modules: the user's own config
// files, embedded in the binary and applied as-is. Nothing is generated and
// no colors are invented here: a file either matches the embedded PinkDark
// copy or it does not.
//
// Each module is a pure planner (see package module): Detect, Paths, Plan and
// Check only read the system; writing, backups, verification and rollback are
// done by package engine.
package pinkdark

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

// PresetID is the single preset this build knows: the user's PinkDark theme.
const PresetID = "pinkdark"

//go:embed all:configs
var configFS embed.FS

// File is one destination file.
type File struct {
	Dest string // relative to the module base directory (home, or the Firefox profile)
	Src  string // path inside configs/, e.g. "home/.config/waybar/style.css"
	// Body, when set, generates the file from the module base directory
	// instead of reading Src from configs/ (used for paths that embed $HOME).
	Body func(base string) ([]byte, error)
}

// Spec describes one PinkDark module.
type Spec struct {
	ID       string
	Name     string
	Category module.Category
	// Bin lists programs that must be in $PATH. The module is skipped when
	// any of them is missing: this build never installs anything.
	Bin []string
	// BinAny lists alternative programs; at least one must be in $PATH.
	BinAny []string
	// BaseDir overrides the base directory (absolute path, e.g. "/" for system files).
	BaseDir string
	// Sudo marks every planned change as needing sudo (writes outside $HOME).
	Sudo bool
	// NeedDir, when set, must exist on disk for the module to be usable.
	NeedDir string
	// Files are the exact contents the module applies.
	Files []File
	// Obsolete lists old arch-uwu leftovers that are removed when the module
	// is applied (relative to the base directory).
	Obsolete []string
	// Reload lists best-effort commands run after a successful apply.
	Reload [][]string
	// Root overrides the base directory (Firefox profile). Default: $HOME.
	Root func() (string, error)
}

// Module implements module.Module, module.Live and module.Themed for a Spec.
type Module struct{ S Spec }

// New returns a module for spec s.
func New(s Spec) *Module { return &Module{S: s} }

func (m *Module) ID() string                { return m.S.ID }
func (m *Module) Name() string              { return m.S.Name }
func (m *Module) Category() module.Category { return m.S.Category }

func (m *Module) base() (string, error) {
	if m.S.BaseDir != "" {
		return m.S.BaseDir, nil
	}
	if m.S.Root != nil {
		return m.S.Root()
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("cannot determine the home directory (HOME is unset)")
	}
	return home, nil
}

func (m *Module) content(f File, base string) ([]byte, error) {
	if f.Body != nil {
		return f.Body(base)
	}
	src := f.Src
	if src == "" {
		src = f.Dest
	}
	return configFS.ReadFile("configs/" + src)
}

func (m *Module) path(base string, rel string) string {
	return filepath.Join(base, filepath.FromSlash(rel))
}

// Detect checks the real system without changing anything.
func (m *Module) Detect() module.Detection {
	var d module.Detection
	for _, bin := range m.S.Bin {
		if _, err := exec.LookPath(bin); err != nil {
			d.Note = fmt.Sprintf("%s is not installed (arch-uwu never installs anything) - skipped", m.S.Name)
			return d
		}
	}
	if len(m.S.BinAny) > 0 {
		found := false
		for _, bin := range m.S.BinAny {
			if _, err := exec.LookPath(bin); err == nil {
				found = true
				break
			}
		}
		if !found {
			d.Note = fmt.Sprintf("%s is not installed (arch-uwu never installs anything) - skipped", m.S.Name)
			return d
		}
	}
	d.Installed = true
	base, err := m.base()
	if err != nil {
		d.Note = err.Error()
		return d
	}
	if m.S.NeedDir != "" {
		if _, err := os.Stat(m.S.NeedDir); err != nil {
			d.Installed = false
			d.Note = fmt.Sprintf("%s is not installed (%s not found) - skipped", m.S.Name, m.S.NeedDir)
			return d
		}
	}
	d.ConfigDir = base
	d.ConfigFound = true
	return d
}

// Paths lists every file the module can touch, plus old leftovers it removes.
func (m *Module) Paths() []string {
	base, err := m.base()
	if err != nil {
		return nil
	}
	var out []string
	for _, f := range m.S.Files {
		out = append(out, m.path(base, f.Dest))
	}
	for _, o := range m.S.Obsolete {
		out = append(out, m.path(base, o))
	}
	return out
}

// Plan returns the changes needed for every file to match its embedded
// PinkDark copy, and removes known old arch-uwu leftovers.
func (m *Module) Plan() ([]module.Change, error) {
	d := m.Detect()
	if !d.Usable() {
		return nil, &module.NotUsableError{Module: m.Name(), Reason: d.Note}
	}
	base, err := m.base()
	if err != nil {
		return nil, err
	}
	var out []module.Change
	for _, f := range m.S.Files {
		want, err := m.content(f, base)
		if err != nil {
			return nil, err
		}
		path := m.path(base, f.Dest)
		have, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			out = append(out, module.Change{Path: path, Content: want, Mode: 0o644, Desc: "create", Root: m.S.Sudo})
		case err != nil:
			return nil, err
		case !bytes.Equal(have, want):
			out = append(out, module.Change{Path: path, Content: want, Mode: 0o644, Desc: "update", Root: m.S.Sudo})
		}
	}
	for _, o := range m.S.Obsolete {
		path := m.path(base, o)
		if _, err := os.Lstat(path); err == nil {
			out = append(out, module.Change{Path: path, Delete: true, Desc: "remove old arch-uwu leftover", Root: m.S.Sudo})
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return out, nil
}

func (m *Module) filesMatch(base string) (ok int, firstDiff string, err error) {
	for _, f := range m.S.Files {
		want, cerr := m.content(f, base)
		if cerr != nil {
			return 0, "", cerr
		}
		have, rerr := os.ReadFile(m.path(base, f.Dest))
		if rerr != nil || !bytes.Equal(have, want) {
			if firstDiff == "" {
				firstDiff = f.Dest
			}
			continue
		}
		ok++
	}
	return ok, firstDiff, nil
}

// Check verifies the real on-disk state.
func (m *Module) Check() []module.Check {
	d := m.Detect()
	if !d.Usable() {
		return []module.Check{{Name: "PinkDark config files", OK: false, Detail: d.Note}}
	}
	ok, diff, err := m.filesMatch(d.ConfigDir)
	if err != nil {
		return []module.Check{{Name: "PinkDark config files", OK: false, Detail: err.Error()}}
	}
	detail := fmt.Sprintf("%d/%d files match", ok, len(m.S.Files))
	if diff != "" {
		detail = fmt.Sprintf("%d/%d files match - %s differs", ok, len(m.S.Files), diff)
	}
	out := []module.Check{{Name: "PinkDark config files", OK: diff == "", Detail: detail}}
	var legacy []string
	for _, o := range m.S.Obsolete {
		if _, serr := os.Lstat(m.path(d.ConfigDir, o)); serr == nil {
			legacy = append(legacy, filepath.Base(o))
		}
	}
	if len(legacy) > 0 {
		out = append(out, module.Check{
			Name:   "old arch-uwu leftovers removed",
			OK:     false,
			Detail: "still present: " + fmt.Sprint(legacy),
		})
	}
	return out
}

// UsesPalette reports that this module carries the PinkDark colors.
func (m *Module) UsesPalette() bool { return true }

// Preset returns "pinkdark" when every PinkDark file matches on disk.
func (m *Module) Preset() string {
	d := m.Detect()
	if !d.Usable() {
		return ""
	}
	ok, diff, err := m.filesMatch(d.ConfigDir)
	if err != nil || diff != "" || ok != len(m.S.Files) {
		return ""
	}
	return PresetID
}

// Reload runs the module's best-effort reload commands. A missing or
// non-running application is not an error.
func (m *Module) Reload(ctx context.Context) error {
	for _, c := range m.S.Reload {
		if len(c) == 0 {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_ = exec.CommandContext(cctx, c[0], c[1:]...).Run()
		cancel()
	}
	return nil
}

// Validate does nothing: the embedded files were already checked by Check.
func (m *Module) Validate(context.Context) error { return nil }

// homeFiles maps a list of paths relative to $HOME to embedded files under
// configs/home/.
func homeFiles(dests ...string) []File {
	out := make([]File, 0, len(dests))
	for _, d := range dests {
		out = append(out, File{Dest: d, Src: "home/" + d})
	}
	return out
}

// homeTree returns every embedded file under configs/home/<root> as a File
// with the same path relative to $HOME (used for whole cursor themes).
func homeTree(root string) []File {
	root = strings.Trim(filepath.ToSlash(root), "/")
	prefix := "configs/home/" + root
	var out []File
	_ = fs.WalkDir(configFS, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, "configs/home/")
		out = append(out, File{Dest: rel, Src: "home/" + rel})
		return nil
	})
	return out
}
