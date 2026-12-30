// Package registry is the ONE place where modules are wired in.
//
// Adding a module = implement module.Module in internal/modules/<name> and
// add it to All below. The TUI, the Femboyness calculator, Apply Full Rice,
// backups and Restore Defaults pick it up automatically.
package registry

import (
	"os/exec"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/apps"
	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/fastfetch"
	"github.com/arch-uwu/arch-uwu/internal/modules/fish"
	"github.com/arch-uwu/arch-uwu/internal/modules/hyprland"
	"github.com/arch-uwu/arch-uwu/internal/modules/kitty"
	"github.com/arch-uwu/arch-uwu/internal/modules/rofi"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/modules/waybar"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Registry holds every implemented module.
type Registry struct {
	All      []module.Module
	Hyprland *hyprland.Module // concrete type, for the dedicated settings screen
	Themed   []*themed.Module // terminal / bar / launcher modules (kitty, fish, fastfetch, waybar, rofi)
	Apps     []*themed.Module // application themes
	Desktop  []*themed.Module // GTK/Qt, Hyprlock, SwayNC, wlogout, dock, Swappy
	Cursor   *themed.Module   // cursor theme + size (GTK, Qt/Xwayland env, Hyprland)
	Wall     *desktop.Wallpaper
	Sounds   *desktop.Sounds
	SDDM     *desktop.SDDM // login screen, the only module that needs sudo
	PresetID string        // preset the Themed modules will apply
}

// SetPreset selects the preset for all Themed modules.
func (r *Registry) SetPreset(id string) {
	r.PresetID = id
	for _, m := range r.all() {
		m.SetPreset(id)
	}
	r.SDDM.SetPreset(id)
}

// New builds the registry. Modules load their applied settings from disk.
func New() *Registry {
	h := hyprland.New()
	th := []*themed.Module{kitty.New(), fish.New(), fastfetch.New(), waybar.New(), rofi.New()}
	r := &Registry{Hyprland: h, Themed: th, Apps: apps.All(), Desktop: desktop.All()}
	r.Cursor, r.Wall, r.Sounds, r.SDDM = desktop.Cursor(), desktop.NewWallpaper(), desktop.NewSounds(), desktop.NewSDDM()
	r.Cursor.LoadOpts()
	r.All = append(r.All, h, r.Cursor, r.Wall, r.Sounds, r.SDDM)
	for _, m := range r.all() {
		r.All = append(r.All, m)
		m.LoadOpts() // show what is really applied, not defaults
	}
	start := palette.Default().ID
	if id := h.Preset(); id != "" {
		start = id
	}
	r.SetPreset(start)
	return r
}

func (r *Registry) all() []*themed.Module {
	return append(append(append([]*themed.Module{}, r.Themed...), r.Apps...), r.Desktop...)
}

// Paths returns every file any module may touch (for manual backups).
func (r *Registry) Paths() []string {
	var out []string
	for _, m := range r.All {
		out = append(out, m.Paths()...)
	}
	return out
}

// App is a program arch-uwu knows about, shown on the status panel.
type App struct {
	Name  string
	Bin   string
}

// Apps are detected (never installed) and listed on the home screen.
// Theming for them is NOT implemented unless a module exists for it.
var Apps = []App{
	{"waybar", "waybar"}, {"fish", "fish"}, {"kitty", "kitty"},
	{"fastfetch", "fastfetch"}, {"nvim", "nvim"}, {"firefox", "firefox"},
	{"btop", "btop"}, {"yazi", "yazi"}, {"cava", "cava"},
	{"eza", "eza"}, {"bat", "bat"}, {"tmux", "tmux"},
	{"rofi", "rofi"}, {"swaync", "swaync"}, {"hyprlock", "hyprlock"},
	{"hypridle", "hypridle"}, {"wlogout", "wlogout"}, {"swww", "swww"},
	{"hyprsunset", "hyprsunset"}, {"grim", "grim"}, {"slurp", "slurp"},
}

// Installed reports whether the program is in PATH.
func (a App) Installed() bool {
	_, err := exec.LookPath(a.Bin)
	return err == nil
}
