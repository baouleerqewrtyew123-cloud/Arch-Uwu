package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const cursorID = "cursor"

// CursorTheme is a cursor theme found on this machine.
type CursorTheme struct {
	Name     string
	Hypr     bool // ships a hyprcursor theme (manifest.hl): `hyprctl setcursor` works live
	Featured bool // lavender / catppuccin / pastel / purple / paw
}

var featuredRe = regexp.MustCompile(`(?i)lavender|catppuccin|pastel|purple|paw|neko`)
var themeNameRe = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

// iconRoots are the places cursor themes live.
func iconRoots() []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".icons"))
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		dirs = append(dirs, filepath.Join(x, "icons"))
	} else if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "icons"))
	}
	return append(dirs, "/usr/share/icons")
}

// CursorThemes lists installed cursor themes (a `cursors/` directory or a
// hyprcursor manifest). Names with spaces are left out: they cannot be put
// into XCURSOR_THEME or the option header safely. Nothing is installed.
func CursorThemes() []CursorTheme {
	seen := map[string]*CursorTheme{}
	for _, root := range iconRoots() {
		ents, _ := os.ReadDir(root)
		for _, e := range ents {
			n := e.Name()
			if !themeNameRe.MatchString(n) {
				continue
			}
			d := filepath.Join(root, n)
			x, h := exists(filepath.Join(d, "cursors")), exists(filepath.Join(d, "manifest.hl"))
			if !x && !h {
				continue
			}
			t := seen[n]
			if t == nil {
				t = &CursorTheme{Name: n, Featured: featuredRe.MatchString(n)}
				seen[n] = t
			}
			t.Hypr = t.Hypr || h
		}
	}
	var out []CursorTheme
	for _, t := range seen {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Featured != out[j].Featured {
			return out[i].Featured
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func findCursorTheme(name string) (CursorTheme, bool) {
	for _, t := range CursorThemes() {
		if t.Name == name {
			return t, true
		}
	}
	return CursorTheme{}, false
}

var cursorSizes = []int{16, 20, 24, 28, 32, 36, 40, 48}

func cursorBody(o themed.Opts) string {
	th, _ := findCursorTheme(o["theme"])
	size := o["size"]
	if size == "" {
		size = "24"
	}
	var b strings.Builder
	if isLua(hyprDir()) {
		fmt.Fprintf(&b, "hl.env(\"XCURSOR_THEME\", %q)\nhl.env(\"XCURSOR_SIZE\", %q)\n", th.Name, size)
		if th.Hypr {
			fmt.Fprintf(&b, "hl.env(\"HYPRCURSOR_THEME\", %q)\nhl.env(\"HYPRCURSOR_SIZE\", %q)\n", th.Name, size)
		}
		return b.String()
	}
	fmt.Fprintf(&b, "env = XCURSOR_THEME,%s\nenv = XCURSOR_SIZE,%s\n", th.Name, size)
	if th.Hypr {
		fmt.Fprintf(&b, "env = HYPRCURSOR_THEME,%s\nenv = HYPRCURSOR_SIZE,%s\n", th.Name, size)
	}
	return b.String()
}

var (
	curThemeRe = regexp.MustCompile(`(?m)^\s*(?:hl\.env\(\s*"XCURSOR_THEME"\s*,\s*"([^"]+)"|env\s*=\s*XCURSOR_THEME\s*,\s*(\S+))`)
	curSizeRe  = regexp.MustCompile(`(?m)^\s*(?:hl\.env\(\s*"XCURSOR_SIZE"\s*,\s*"([^"]+)"|env\s*=\s*XCURSOR_SIZE\s*,\s*(\S+))`)
)

func first(m []string) string {
	for _, s := range m[1:] {
		if s != "" {
			return s
		}
	}
	return ""
}

// appliedCursor reads the theme and size really written to our Hyprland file.
func appliedCursor() (theme, size string) {
	b, err := os.ReadFile(filepath.Join(hyprDir(), hyprFile(cursorID)))
	if err != nil {
		return "", ""
	}
	if m := curThemeRe.FindStringSubmatch(string(b)); m != nil {
		theme = first(m)
	}
	if m := curSizeRe.FindStringSubmatch(string(b)); m != nil {
		size = first(m)
	}
	return
}

func gtkCursorEdit(label, sub string) themed.Edit {
	re := regexp.MustCompile(`^\s*gtk-cursor-theme-(name|size)\s*=`)
	return themed.ShadowEdit(label,
		func(string) string { d, _ := os.UserConfigDir(); return filepath.Join(d, sub, "settings.ini") },
		cursorID,
		func(lines []string) ([]bool, error) {
			hit := make([]bool, len(lines))
			for i, l := range lines {
				hit[i] = re.MatchString(l)
			}
			return hit, nil
		},
		func(_ string, _ palette.Preset, o themed.Opts) string {
			return fmt.Sprintf("[Settings]\ngtk-cursor-theme-name=%s\ngtk-cursor-theme-size=%s", o["theme"], o["size"])
		})
}

// Cursor keeps one cursor theme and size consistent for Hyprland, Xwayland and
// Qt (XCURSOR_THEME/XCURSOR_SIZE exported by Hyprland to everything it
// starts) and GTK 3/4 (settings.ini). The theme list is scanned once at
// start; nothing is installed.
func Cursor() *themed.Module {
	vals := []themed.OptValue{{ID: "keep", Label: "keep mine"}}
	for _, t := range CursorThemes() {
		l := t.Name
		if t.Featured {
			l = "★ " + l
		}
		vals = append(vals, themed.OptValue{ID: t.Name, Label: l})
	}
	var sizes []themed.OptValue
	for _, n := range cursorSizes {
		sizes = append(sizes, themed.OptValue{ID: fmt.Sprint(n), Label: fmt.Sprint(n, " px")})
	}
	cmt := func(s string) string { return hyprCmt(hyprDir()) + " " + s }
	return themed.New(&themed.Spec{
		ID: cursorID, Name: "Cursor theme", Bin: "hyprctl", Dir: "hypr", Cat: module.CatCursor, Cmt: cmt, NoPalette: true,
		Options: []themed.Option{
			{Key: "theme", Label: "Cursor theme", Default: "keep", Values: vals},
			{Key: "size", Label: "Cursor size", Default: "24", Values: sizes},
		},
		Off:   func(o themed.Opts) bool { return o["theme"] == "keep" || o["theme"] == "" },
		Ready: hyprReady,
		Prepare: func(o themed.Opts) error {
			if v := o["theme"]; v != "" && v != "keep" {
				if _, ok := findCursorTheme(v); !ok {
					return fmt.Errorf("cursor theme %q is not installed (arch-uwu never installs themes)", v)
				}
			}
			return nil
		},
		Files: func(dir string, _ palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: hyprFile(cursorID), Body: cursorBody(o)}}
		},
		Notes: func(string, themed.Opts) string {
			return "new programs pick it up; running ones and Xcursor-only themes need a re-login"
		},
		Requires: hyprRequires(cursorID),
		Edits: []themed.Edit{
			hyprIncludeEdit("Hyprland config loads the cursor env", cursorID),
			gtkCursorEdit("GTK 3 settings.ini uses the cursor", "gtk-3.0"),
			gtkCursorEdit("GTK 4 settings.ini uses the cursor", "gtk-4.0"),
		},
		// Live: hyprctl only accepts hyprcursor themes (Hyprland docs).
		ReloadArgs: func(string) []string {
			th, size := appliedCursor()
			if t, ok := findCursorTheme(th); ok && t.Hypr && size != "" {
				return []string{"hyprctl", "setcursor", th, size}
			}
			return nil
		},
		ExtraChecks: func(_ string, _ palette.Preset, o themed.Opts) []module.Check {
			th, size := appliedCursor()
			var out []module.Check
			_, installed := findCursorTheme(th)
			out = append(out, module.Check{Name: "cursor theme is installed", OK: th != "" && installed, Detail: th})
			main, _ := os.ReadFile(hyprMain(hyprDir()))
			loaded := fsx.HasBlock(string(main), hyprCmt(hyprDir()), cursorID)
			out = append(out, module.Check{Name: "Hyprland, Qt and Xwayland get XCURSOR_THEME/SIZE",
				OK: loaded && th != "" && size != "", Detail: fmt.Sprintf("%s %s", th, size)})
			conflict := ""
			for _, n := range []string{"XCURSOR_THEME", "XCURSOR_SIZE"} {
				want := th
				if n == "XCURSOR_SIZE" {
					want = size
				}
				if v, where := envValue(n); v != "" && v != want && !strings.HasPrefix(where, "the environment") {
					conflict = fmt.Sprintf("%s=%s in %s", n, v, where)
				}
			}
			d := "no other XCURSOR_* setting in your config"
			if conflict != "" {
				d = conflict
			}
			out = append(out, module.Check{Name: "no conflicting XCURSOR_* in your own config", OK: conflict == "", Detail: d})
			return out
		},
	})
}
