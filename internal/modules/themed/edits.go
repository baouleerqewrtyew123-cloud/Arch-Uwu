package themed

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Edit is a reversible change to a file that also holds the user's own
// settings. Apply must be idempotent: the edit counts as applied exactly when
// Apply leaves the file unchanged.
type Edit struct {
	Label  string // check name, shown in the UI
	Path   func(dir string) string
	Apply  func(src, dir string, p palette.Preset, o Opts) (string, error)
	Revert func(src string) (string, error)
}

// BlockEdit keeps one managed block in the file.
func BlockEdit(label string, path func(string) string, comment, id string, top bool,
	body func(dir string, p palette.Preset, o Opts) string) Edit {
	return Edit{
		Label: label, Path: path,
		Apply: func(src, dir string, p palette.Preset, o Opts) (string, error) {
			return fsx.UpsertBlockAt(src, comment, id, body(dir, p, o), top)
		},
		Revert: func(src string) (string, error) { return fsx.RemoveBlock(src, comment, id) },
	}
}

// ShadowPrefix marks a user line that is commented out while our block is
// active; Restore Defaults removes the prefix again.
const ShadowPrefix = "#uwu# "

// ShadowEdit is BlockEdit for formats where a second definition is an error
// or does not win (TOML tables, repeated CLI flags): the user's conflicting
// lines are commented out, not deleted. pick marks those lines.
func ShadowEdit(label string, path func(string) string, id string,
	pick func(lines []string) ([]bool, error),
	body func(dir string, p palette.Preset, o Opts) string) Edit {
	revert := func(src string) (string, error) {
		s, err := fsx.RemoveBlock(src, "#", id)
		if err != nil {
			return "", err
		}
		lines := strings.Split(s, "\n")
		for i := range lines {
			lines[i] = strings.TrimPrefix(lines[i], ShadowPrefix)
		}
		return strings.Join(lines, "\n"), nil
	}
	return Edit{
		Label: label, Path: path, Revert: revert,
		Apply: func(src, dir string, p palette.Preset, o Opts) (string, error) {
			clean, err := revert(src)
			if err != nil {
				return "", err
			}
			lines := strings.Split(clean, "\n")
			hit, err := pick(lines)
			if err != nil {
				return "", err
			}
			for i := range lines {
				if hit[i] {
					lines[i] = ShadowPrefix + lines[i]
				}
			}
			return fsx.UpsertBlock(strings.Join(lines, "\n"), "#", id, body(dir, p, o))
		},
	}
}

func readOptional(path string) (string, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(b), true, nil
}

func (m *Module) editApplied(e Edit, p palette.Preset, o Opts) bool {
	src, ok, err := readOptional(e.Path(m.dir()))
	if err != nil || !ok {
		return false
	}
	ns, err := e.Apply(src, m.dir(), p, o)
	return err == nil && ns == src
}

func (m *Module) planEdits(p palette.Preset, o Opts) ([]module.Change, error) {
	var out []module.Change
	for _, e := range m.S.Edits {
		path := e.Path(m.dir())
		src, exists, err := readOptional(path)
		if err != nil {
			return nil, err
		}
		ns, err := e.Apply(src, m.dir(), p, o)
		if err != nil {
			return nil, errors.New(path + ": " + err.Error() + " (arch-uwu will not guess)")
		}
		if exists && ns == src {
			continue
		}
		desc := "edit (reversible)"
		if !exists {
			desc = "create"
		}
		out = append(out, module.Change{Path: path, Content: []byte(ns), Mode: 0o644, Desc: desc})
	}
	return out, nil
}

func (m *Module) removeEdits() ([]module.Change, error) {
	var out []module.Change
	for _, e := range m.S.Edits {
		path := e.Path(m.dir())
		src, exists, err := readOptional(path)
		if err != nil {
			return nil, err
		}
		if !exists {
			continue
		}
		ns, err := e.Revert(src)
		if err != nil {
			return nil, err
		}
		switch {
		case ns == src:
		case strings.TrimSpace(ns) == "":
			out = append(out, module.Change{Path: path, Delete: true, Desc: "delete (only held our settings)"})
		default:
			out = append(out, module.Change{Path: path, Content: []byte(ns), Mode: 0o644, Desc: "undo our edit"})
		}
	}
	return out, nil
}
