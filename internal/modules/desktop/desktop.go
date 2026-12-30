// Package desktop holds the desktop themes: GTK3/4, Qt (qt5ct/qt6ct),
// Hyprlock, SwayNC, wlogout, nwg-dock-hyprland and Swappy. Each is a
// themed.Spec: our own files plus, where needed, one reversible edit of a
// user file. None of them imports another.
//
// Also here: Kvantum (theme selection), Hypridle and Hyprsunset (opt-in,
// only without a config of the user's) and the Grim/Slurp keybinds.
// NOT done: nwg-look, system font, folder icons. SDDM lives in sddm.go.
// No format has been run against the real program.
package desktop

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// All returns a fresh instance of every module in this package.
func All() []*themed.Module {
	return []*themed.Module{GTK3(), GTK4(), Qt5ct(), Qt6ct(), Kvantum(), Hyprlock(), Hypridle(), SwayNC(), Wlogout(), Dock(), Swappy(), Screenshots(), Hyprsunset()}
}

var (
	mocha = palette.Mocha
	hx    = themed.Hex
)

func hash(s string) string { return "# " + s }
func semi(s string) string { return "; " + s }
func cssCmt(s string) string {
	return "/* " + s + " */"
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// rgba formats a color as CSS rgba().
func rgba(c palette.RGB, a float64) string {
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", c.R, c.G, c.B, a)
}

// alpha is the window translucency: calmer presets are almost opaque.
func alpha(p palette.Preset) float64 {
	if p.Calm {
		return 0.97
	}
	return 0.88
}

// iconThemeInstalled looks for an icon/cursor theme directory by name.
func iconThemeInstalled(name string) bool {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".icons"))
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		dirs = append(dirs, filepath.Join(x, "icons"))
	} else if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "icons"))
	}
	dirs = append(dirs, "/usr/share/icons", "/usr/local/share/icons")
	for _, d := range dirs {
		if exists(filepath.Join(d, name, "index.theme")) {
			return true
		}
	}
	return false
}

// importCSS builds a Spec for apps whose user stylesheet we cannot include
// from elsewhere: our own arch-uwu.css plus ONE managed @import at the top of
// the user's stylesheet (created, containing only the import, if missing).
// A missing user stylesheet usually means the app falls back to its system
// one, which a new user file REPLACES - so css must style the whole app.
func importCSS(id, name, bin, dir, main string, cat string, css func(palette.Preset) string, reload ...string) *themed.Spec {
	return &themed.Spec{
		ID: id, Name: name, Bin: bin, Dir: dir, Cat: catOf(cat), Cmt: cssCmt,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.css", Body: css(p)}}
		},
		Main: main, MainCmt: "/*|*/", MainTop: true,
		Include:   func(string) string { return `@import url("arch-uwu.css");` },
		ReloadCmd: reload,
	}
}
