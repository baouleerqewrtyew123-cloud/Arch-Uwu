package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
	"github.com/arch-uwu/arch-uwu/internal/privileged"
)

// SDDM selects an ALREADY INSTALLED Catppuccin theme for the login screen.
//
// It is the only module that writes outside $HOME: one drop-in,
// /etc/sddm.conf.d/zz-arch-uwu.conf ("zz" so it sorts after the distro's own
// drop-ins), written through the engine's single sudo call (Change.Root).
// Themes are never downloaded or installed. If /etc/sddm.conf itself sets
// [Theme] Current=, SDDM reads that file last and our drop-in would lose; the
// module then refuses (arch-uwu does not edit /etc/sddm.conf).
type SDDM struct{ preset palette.Preset }

// Locations (variables so tests can use a sandbox instead of /etc).
var (
	sddmConfDir    = "/etc/sddm.conf.d"
	sddmMainConf   = "/etc/sddm.conf"
	sddmThemesDirs = []string{"/usr/share/sddm/themes"}
)

const sddmFile = "zz-arch-uwu.conf"

// NewSDDM returns the module with the default preset.
func NewSDDM() *SDDM { return &SDDM{preset: palette.Default()} }

func (s *SDDM) ID() string                { return "sddm" }
func (s *SDDM) Name() string              { return "SDDM login screen" }
func (s *SDDM) Category() module.Category { return module.CatLogin }

// SetPreset selects the preset (the theme variant follows its accent).
func (s *SDDM) SetPreset(id string) {
	if p, ok := palette.ByID(id); ok {
		s.preset = p
	}
}

func (s *SDDM) confPath() string { return filepath.Join(sddmConfDir, sddmFile) }

// installedSDDMThemes lists theme directories that look like real themes.
func installedSDDMThemes() []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range sddmThemesDirs {
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if !e.IsDir() && e.Type()&fs.ModeSymlink == 0 {
				continue
			}
			base := filepath.Join(d, e.Name())
			if !exists(filepath.Join(base, "metadata.desktop")) && !exists(filepath.Join(base, "Main.qml")) {
				continue
			}
			if !seen[e.Name()] {
				seen[e.Name()] = true
				out = append(out, e.Name())
			}
		}
	}
	sort.Strings(out)
	return out
}

func sddmAccent(p palette.Preset) string {
	switch p.ID {
	case "mocha-mauve":
		return "mauve"
	case "mocha-pink":
		return "pink"
	}
	return "lavender"
}

// pickSDDMTheme chooses the installed Catppuccin Mocha theme that fits the
// preset best ("" if none). Other flavors are never picked.
func pickSDDMTheme(p palette.Preset, names []string) string {
	best, bestScore := "", 0
	acc := sddmAccent(p)
	for _, n := range names {
		l := strings.ToLower(n)
		if !strings.Contains(l, "catppuccin") {
			continue
		}
		if strings.Contains(l, "latte") || strings.Contains(l, "frappe") || strings.Contains(l, "macchiato") {
			continue
		}
		score := 1
		if strings.Contains(l, "mocha") {
			score += 4
		}
		if strings.Contains(l, acc) {
			score += 3
		}
		if score > bestScore {
			best, bestScore = n, score
		}
	}
	return best
}

// sddmCurrent returns the [Theme] Current= value of an INI source.
func sddmCurrent(src string) (string, bool) {
	sec, val, ok := "", "", false
	for _, l := range strings.Split(src, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "["):
			sec = strings.ToLower(strings.Trim(l, "[] "))
		case sec == "theme" && strings.HasPrefix(l, "Current"):
			if k, v, found := strings.Cut(l, "="); found && strings.TrimSpace(k) == "Current" {
				val, ok = strings.TrimSpace(v), true // the last one wins
			}
		}
	}
	return val, ok
}

// overrides lists the files that set a theme and are read AFTER our drop-in.
func (s *SDDM) overrides(theme string) []string {
	var out []string
	if src, ok := readFile(sddmMainConf); ok {
		if cur, set := sddmCurrent(src); set && cur != theme {
			out = append(out, sddmMainConf)
		}
	}
	ents, _ := os.ReadDir(sddmConfDir)
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".conf") || e.Name() <= sddmFile {
			continue
		}
		p := filepath.Join(sddmConfDir, e.Name())
		if src, ok := readFile(p); ok {
			if cur, set := sddmCurrent(src); set && cur != theme {
				out = append(out, p)
			}
		}
	}
	return out
}

func (s *SDDM) Detect() module.Detection {
	d := module.Detection{ConfigDir: sddmConfDir}
	_, err := themed.LookPath("sddm")
	d.Installed = err == nil && privileged.Available() == nil
	// "Config found" = a usable Catppuccin theme is installed; without one the
	// module is skipped and does not count against the score.
	d.ConfigFound = pickSDDMTheme(s.preset, installedSDDMThemes()) != ""
	switch {
	case err != nil:
		d.Note = "sddm is not installed"
	case !d.Installed:
		d.Note = "sudo is not available"
	case !d.ConfigFound:
		d.Note = "no Catppuccin Mocha SDDM theme installed in " + strings.Join(sddmThemesDirs, ", ")
	}
	return d
}

func (s *SDDM) Paths() []string { return []string{s.confPath()} }

func (s *SDDM) notUsable(why string) error {
	return &module.NotUsableError{Module: s.ID(), Reason: why}
}

// theme returns the theme to use or a NotUsableError saying why not.
func (s *SDDM) theme() (string, error) {
	if _, err := themed.LookPath("sddm"); err != nil {
		return "", s.notUsable("sddm is not installed")
	}
	t := pickSDDMTheme(s.preset, installedSDDMThemes())
	if t == "" {
		return "", s.notUsable("no installed Catppuccin Mocha SDDM theme found in " +
			strings.Join(sddmThemesDirs, ", ") + " (arch-uwu does not download or install themes)")
	}
	if o := s.overrides(t); len(o) > 0 {
		return "", s.notUsable(o[0] + " sets its own SDDM theme and is read after our drop-in; arch-uwu will not edit it")
	}
	return t, nil
}

func (s *SDDM) render(theme string) string {
	return fmt.Sprintf("# %s - do not edit; Restore Defaults removes this file\n# uwu-preset: %s\n[Theme]\nCurrent=%s\n",
		themed.Header, s.preset.ID, theme)
}

func (s *SDDM) Plan() ([]module.Change, error) {
	theme, err := s.theme()
	if err != nil {
		return nil, err
	}
	if err := privileged.Available(); err != nil {
		return nil, s.notUsable(err.Error())
	}
	want := s.render(theme)
	if cur, ok := readFile(s.confPath()); ok && cur == want {
		return nil, nil
	}
	if _, ok := readFile(s.confPath()); ok && !ownFile(s.confPath()) {
		return nil, errors.New(s.confPath() + " exists and was not written by arch-uwu; not replacing it")
	}
	return []module.Change{{Path: s.confPath(), Content: []byte(want), Mode: 0o644, Root: true,
		Desc: "SDDM theme " + theme + " (needs sudo)"}}, nil
}

// Remove deletes our drop-in (only if it carries our header).
func (s *SDDM) Remove() ([]module.Change, error) {
	if !ownFile(s.confPath()) {
		return nil, nil
	}
	if err := privileged.Available(); err != nil {
		return nil, s.notUsable(err.Error())
	}
	return []module.Change{{Path: s.confPath(), Delete: true, Root: true, Desc: "remove SDDM theme drop-in (needs sudo)"}}, nil
}

// Preset reports the preset recorded in our drop-in, if its theme still
// matches what that preset would pick (a hand-edited Current= is "not ours").
func (s *SDDM) Preset() string {
	if !ownFile(s.confPath()) {
		return ""
	}
	src, _ := readFile(s.confPath())
	id := parseOptsKey(src, "uwu-preset: ")
	p, ok := palette.ByID(id)
	if !ok {
		return ""
	}
	cur, _ := sddmCurrent(src)
	if cur == "" || cur != pickSDDMTheme(p, installedSDDMThemes()) {
		return ""
	}
	return id
}

func parseOptsKey(src, key string) string {
	for _, l := range strings.SplitN(src, "\n", 6) {
		if i := strings.Index(l, key); i >= 0 {
			return strings.TrimSpace(l[i+len(key):])
		}
	}
	return ""
}

func (s *SDDM) Check() []module.Check {
	own := ownFile(s.confPath())
	src, _ := readFile(s.confPath())
	cur, _ := sddmCurrent(src)
	installed := false
	for _, n := range installedSDDMThemes() {
		if n == cur && cur != "" {
			installed = true
		}
	}
	ov := s.overrides(cur)
	return []module.Check{
		{Name: "SDDM drop-in written by arch-uwu", OK: own, Detail: s.confPath()},
		{Name: "SDDM theme is an installed Catppuccin theme", OK: own && installed && strings.Contains(strings.ToLower(cur), "catppuccin"), Detail: cur},
		{Name: "Nothing overrides the SDDM theme", OK: own && len(ov) == 0, Detail: strings.Join(ov, ", ")},
	}
}
