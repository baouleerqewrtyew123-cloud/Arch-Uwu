package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// kvantumSystemDir is where distro packages put Kvantum themes (test seam).
var kvantumSystemDir = "/usr/share/Kvantum"

// accentName maps a preset to the Catppuccin accent in Kvantum theme names.
func accentName(p palette.Preset) string {
	m := mocha
	switch p.Accent {
	case m.Mauve:
		return "mauve"
	case m.Pink:
		return "pink"
	}
	return "lavender"
}

func kvantumDirs(cfgDir string) []string { return []string{cfgDir, kvantumSystemDir} }

// installedKvantum lists the catppuccin-mocha-* theme names that exist.
func installedKvantum(cfgDir string) []string {
	seen := map[string]bool{}
	for _, d := range kvantumDirs(cfgDir) {
		m, _ := filepath.Glob(filepath.Join(d, "catppuccin-mocha-*", "catppuccin-mocha-*.kvconfig"))
		for _, f := range m {
			seen[filepath.Base(filepath.Dir(f))] = true
		}
	}
	var out []string
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func kvantumHas(cfgDir, name string) bool {
	for _, d := range kvantumDirs(cfgDir) {
		if exists(filepath.Join(d, name, name+".kvconfig")) {
			return true
		}
	}
	return false
}

var styleRe = regexp.MustCompile(`(?mi)^\s*style\s*=\s*(\S+)`)

// kvantumStyleCheck: Kvantum only draws widgets if Qt is told to use its
// style, either in qt5ct/qt6ct or with QT_STYLE_OVERRIDE.
func kvantumStyleCheck(string, palette.Preset, themed.Opts) []module.Check {
	cfg, _ := os.UserConfigDir()
	for _, ct := range []string{"qt6ct", "qt5ct"} {
		if b, err := os.ReadFile(filepath.Join(cfg, ct, ct+".conf")); err == nil {
			all := styleRe.FindAllStringSubmatch(string(b), -1) // later key wins
			if len(all) > 0 && strings.HasPrefix(strings.ToLower(all[len(all)-1][1]), "kvantum") {
				return []module.Check{{Name: "Qt uses the Kvantum style", OK: true, Detail: "style=" + all[len(all)-1][1] + " in " + ct + ".conf"}}
			}
		}
	}
	if v, src := envValue("QT_STYLE_OVERRIDE"); strings.HasPrefix(strings.ToLower(v), "kvantum") {
		return []module.Check{{Name: "Qt uses the Kvantum style", OK: true, Detail: v + " from " + src}}
	}
	return []module.Check{{Name: "Qt uses the Kvantum style", Detail: "not selected - set style=kvantum in qt6ct/qt5ct, or " + envHint("QT_STYLE_OVERRIDE", "kvantum")}}
}

// Kvantum selects the catppuccin-mocha-<accent> theme in kvantum.kvconfig
// (merged: your other keys stay, your file is kept and restored). It only
// ever picks a theme that is ALREADY installed; arch-uwu installs nothing.
func Kvantum() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "kvantum", Name: "Kvantum", Bin: "kvantummanager", Dir: "Kvantum", Cat: module.CatGTKQt, Cmt: semi,
		Ready: func(dir string) error {
			if len(installedKvantum(dir)) == 0 {
				return fmt.Errorf("no catppuccin-mocha-* Kvantum theme installed (looked in %s and %s) - arch-uwu never installs themes - skipped", dir, kvantumSystemDir)
			}
			return nil
		},
		RequiresP: func(dir string, p palette.Preset, _ themed.Opts) error {
			if n := "catppuccin-mocha-" + accentName(p); !kvantumHas(dir, n) {
				return fmt.Errorf("Kvantum theme %s is not installed (installed: %s) - pick a preset whose accent is installed",
					n, strings.Join(installedKvantum(dir), ", "))
			}
			return nil
		},
		// The primary file only records preset and selection (Kvantum never
		// reads it); the real change is the merged kvantum.kvconfig below.
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.state", Body: "theme = catppuccin-mocha-" + accentName(p) + "\n"}}
		},
		Takeover: &themed.Takeover{
			Label: "kvantum.kvconfig selects the catppuccin theme", Cmt: semi,
			Candidates: []string{"kvantum.kvconfig"}, Create: "kvantum.kvconfig",
			Enabled: func(themed.Opts) bool { return true },
			Merge: func(p palette.Preset, _ themed.Opts, base []byte) ([]byte, error) {
				head := "; " + themed.Header + " (kvantum) - your original is kept as kvantum.kvconfig" + themed.OrigSuffix + "\n"
				return []byte(head + setIniKey(string(base), "General", "theme", "catppuccin-mocha-"+accentName(p))), nil
			},
		},
		ExtraChecks: kvantumStyleCheck,
	})
}
