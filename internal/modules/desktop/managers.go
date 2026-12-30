package desktop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Shared helpers of the wallpaper and sound managers. Unlike the
// themed modules they own settings that are not a fixed list of options, so
// they implement module.Module directly, but they still follow the contract:
// planners only, every write through the engine, Check() reads real files.

// dataHome is $XDG_DATA_HOME or ~/.local/share.
func dataHome() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return x
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share")
	}
	return ""
}

// StateDir is where arch-uwu keeps its own files (wallpapers, sounds, scripts).
func StateDir() string {
	if d := dataHome(); d != "" {
		return filepath.Join(d, "arch-uwu")
	}
	return ""
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func readFile(path string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// editChange plans one themed.Edit as a Change (nil if already applied).
func editChange(e themed.Edit, o themed.Opts) (*module.Change, error) {
	path := e.Path("")
	src, err := os.ReadFile(path)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	ns, err := e.Apply(string(src), "", palette.Preset{}, o)
	if err != nil {
		return nil, errors.New(path + ": " + err.Error() + " (arch-uwu will not guess)")
	}
	if exists && ns == string(src) {
		return nil, nil
	}
	desc := "edit (reversible)"
	if !exists {
		desc = "create"
	}
	return &module.Change{Path: path, Content: []byte(ns), Mode: 0o644, Desc: desc}, nil
}

// editRemoval undoes one edit.
func editRemoval(e themed.Edit) (*module.Change, error) {
	path := e.Path("")
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	ns, err := e.Revert(string(src))
	if err != nil {
		return nil, err
	}
	switch {
	case ns == string(src):
		return nil, nil
	case strings.TrimSpace(ns) == "":
		return &module.Change{Path: path, Delete: true, Desc: "delete (only held our settings)"}, nil
	}
	return &module.Change{Path: path, Content: []byte(ns), Mode: 0o644, Desc: "undo our edit"}, nil
}

// editApplied reports whether Apply would leave the file unchanged.
func editApplied(e themed.Edit, o themed.Opts) bool {
	src, err := os.ReadFile(e.Path(""))
	if err != nil {
		return false
	}
	ns, err := e.Apply(string(src), "", palette.Preset{}, o)
	return err == nil && ns == string(src)
}

// ownFile reports whether path exists and carries our header in its first lines.
func ownFile(path string) bool {
	s, ok := readFile(path)
	if !ok {
		return false
	}
	lines := strings.SplitN(s, "\n", 4)
	if len(lines) > 3 {
		lines = lines[:3]
	}
	return strings.Contains(strings.Join(lines, "\n"), themed.Header)
}

// parseOptsLine reads "uwu-opts: k=v k=v" from the first lines of a file.
func parseOptsLine(src string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.SplitN(src, "\n", 6) {
		if i := strings.Index(l, "uwu-opts: "); i >= 0 {
			for _, kv := range strings.Fields(l[i+len("uwu-opts: "):]) {
				if k, v, ok := strings.Cut(kv, "="); ok {
					out[k] = v
				}
			}
		}
	}
	return out
}

func hyprUsable() error {
	return hyprReady(hyprDir())
}
