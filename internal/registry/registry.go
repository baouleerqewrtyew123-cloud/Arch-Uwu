// Package registry is the ONE place where PinkDark modules and Applications
// entries are wired in.
//
// Config groups cover the desktop itself: Hyprland, Hyprlock, Kitty, Fish,
// Fastfetch, Waybar, SwayNC, Wofi, Neovim, Firefox, GTK, KDE/Qt and Kvantum.
// The Applications list adds the user's daily programs with install/remove
// actions and their PinkDark modules (Hyprlock, opencode, Neovim, Firefox,
// Zen Browser, NVIDIA OpenCL).
package registry

import (
	"github.com/arch-uwu/arch-uwu/internal/apps"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/pinkdark"
)

// Group is one menu section of related config modules.
type Group struct {
	ID      string
	Title   string
	Sub     string
	Modules []module.Module
}

// Registry holds every module, grouped for the TUI, and the Applications list.
type Registry struct {
	All    []module.Module
	Groups []Group
	Apps   []*apps.Entry
}

// New builds the registry with fresh module instances.
func New() *Registry {
	hypr := pinkdark.Hyprland()
	hyprlock := pinkdark.Hyprlock()
	cursor := pinkdark.Cursor()
	wallpaper := pinkdark.Wallpaper()
	kitty := pinkdark.Kitty()
	fish := pinkdark.Fish()
	fastfetch := pinkdark.Fastfetch()
	waybar := pinkdark.Waybar()
	swaync := pinkdark.SwayNC()
	wofi := pinkdark.Wofi()
	nvim := pinkdark.Neovim()
	firefox := pinkdark.Firefox()
	yazi := pinkdark.Yazi()
	gtk := pinkdark.GTK()
	kde := pinkdark.KDE()
	kvantum := pinkdark.Kvantum()
	opencode := pinkdark.OpenCode()
	vicinae := pinkdark.Vicinae()
	zapret := pinkdark.Zapret()
	clipboard := pinkdark.Clipboard()
	zen := pinkdark.Zen()

	groups := []Group{
		{
			ID: "desktop", Title: "Desktop Customization",
			Sub: "Hyprland · Hyprlock · Cursor · Wallpaper",
			Modules: []module.Module{
				hypr,
				hyprlock,
				cursor,
				wallpaper,
			},
		},
		{
			ID: "terminal", Title: "Terminal / Bar / Launcher",
			Sub: "Kitty · Fish · Fastfetch · Waybar · SwayNC · Wofi",
			Modules: []module.Module{
				kitty,
				fish,
				fastfetch,
				waybar,
				swaync,
				wofi,
				vicinae,
			},
		},
		{
			ID: "apps", Title: "Application Themes",
			Sub: "Neovim · Firefox · Yazi",
			Modules: []module.Module{
				nvim,
				firefox,
				yazi,
			},
		},
		{
			ID: "gtkqt", Title: "GTK / Qt Appearance",
			Sub: "GTK · KDE / Qt · Kvantum",
			Modules: []module.Module{
				gtk,
				kde,
				kvantum,
			},
		},
	}

	// Bootstrap the AUR helper without an AUR helper (git + makepkg).
	yayCmd := []string{"sh", "-c", `tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT; git clone --depth=1 https://aur.archlinux.org/yay.git "$tmp/yay" && (cd "$tmp/yay" && makepkg -si --noconfirm)`}

	appList := []*apps.Entry{
		{ID: "yay", Name: "Yay (AUR helper)", Desc: "Build and install the yay AUR helper", Pkg: "yay", Cmd: yayCmd, Theme: "—"},
		{ID: "kio-admin", Name: "KIO Admin", Desc: "Open Dolphin / file manager as administrator", Pkg: "kio-admin", Theme: "—"},
		{ID: "yazi", Name: "Yazi", Desc: "Terminal file manager with PinkDark theme", Pkg: "yazi", Theme: "PinkDark", Modules: []module.Module{yazi}},
		{ID: "ark", Name: "Ark", Desc: "KDE archive manager", Pkg: "ark", Theme: "Qt / KDE"},
		{ID: "wget", Name: "Wget", Desc: "Command-line downloader", Pkg: "wget", Theme: "—"},
		{ID: "gh", Name: "GitHub CLI (gh)", Desc: "GitHub CLI", Pkg: "github-cli", Theme: "—"},
		{ID: "clipboard", Name: "Clipboard (cliphist + rofi)", Desc: "Frosted rofi clipboard history: images, file icons/names; Super+V pastes into the field", Pkg: "rofi", NeedPkgs: []string{"cliphist", "wl-clipboard", "wtype", "jq"}, ExtraPkgs: []string{"cliphist", "wl-clipboard", "wtype", "jq"}, Theme: "PinkDark", Modules: []module.Module{clipboard}},
		{ID: "swaync", Name: "SwayNC (notifications)", Desc: "Animated frosted-glass notifications (replaces Dunst)", Pkg: "swaync", Theme: "PinkDark", Modules: []module.Module{swaync}},
		{ID: "hyprshot", Name: "Hyprshot (screenshots)", Desc: "Print — region to clipboard, Print+Insert — region to disk", Pkg: "hyprshot", NeedPkgs: []string{"hyprpicker"}, ExtraPkgs: []string{"hyprpicker"}, Theme: "PinkDark"},
		{ID: "go", Name: "Go", Desc: "Go toolchain", Pkg: "go", Theme: "—"},
		{ID: "python", Name: "Python", Desc: "Python 3", Pkg: "python", Theme: "—"},
		{ID: "vicinae", Name: "Vicinae", Desc: "Launcher opened by the Arch button on Waybar", Pkg: "vicinae-bin", AUR: true, Theme: "PinkDark", Modules: []module.Module{vicinae}},
		{ID: "hyprpaper", Name: "Hyprpaper", Desc: "Wallpaper daemon for Hyprland", Pkg: "hyprpaper", Theme: "PinkDark", Modules: []module.Module{wallpaper}},
		{ID: "hyprlock", Name: "Hyprlock", Desc: "PinkDark lock screen: clock, date, glass password field, transparent player with seek bar + Hypridle", Pkg: "hyprlock", NeedPkgs: []string{"hypridle", "playerctl"}, ExtraPkgs: []string{"hypridle", "playerctl"}, Theme: "PinkDark", Modules: []module.Module{hyprlock}},
		{ID: "opencl-nvidia", Name: "OpenCL (NVIDIA)", Desc: "OpenCL only for NVIDIA GPUs: opencl-nvidia + ocl-icd; does nothing on other GPUs", Pkg: "ocl-icd", NeedPkgs: []string{"opencl-nvidia"}, ExtraPkgs: []string{"opencl-nvidia"}, Cmd: []string{"sh", "-c", `if command -v nvidia-smi >/dev/null 2>&1 || (command -v lspci >/dev/null 2>&1 && lspci -nn | grep -iE '(vga|3d|display)' | grep -qi nvidia); then exec sudo -n pacman -S --needed --noconfirm ocl-icd opencl-nvidia; else echo "NVIDIA GPU не найден — OpenCL NVIDIA не требуется."; exit 1; fi`}, Theme: "—"},
		{ID: "telegram", Name: "Telegram", Desc: "Telegram Desktop", Pkg: "telegram-desktop", Theme: "Qt / KDE"},
		{ID: "discord", Name: "Discord", Desc: "Discord — chat and voice (unblocked with Zapret)", Pkg: "discord", Theme: "GTK"},
		{ID: "zapret", Name: "Zapret (DPI bypass)", Desc: "GitHub bol-van/zapret — unblocks Discord and other sites", Pkg: "zapret-git", AUR: true, Theme: "PinkDark", Modules: []module.Module{zapret}},
		{ID: "keepassxc", Name: "KeePassXC", Desc: "KeePassXC password manager", Pkg: "keepassxc", Theme: "Qt / KDE"},
		{ID: "opencode", Name: "opencode", Desc: "opencode AI coding agent", Pkg: "opencode", Theme: "PinkDark", Modules: []module.Module{opencode}},
		{ID: "nvim", Name: "Neovim", Desc: "Neovim + LazyVim", Pkg: "neovim", Theme: "PinkDark", Modules: []module.Module{nvim}},
		{ID: "firefox", Name: "Firefox", Desc: "Firefox", Pkg: "firefox", Theme: "PinkDark", Modules: []module.Module{firefox}},
		{ID: "zen", Name: "Zen Browser", Desc: "Zen Browser (AUR)", Pkg: "zen-browser-bin", AUR: true, Theme: "PinkDark", Modules: []module.Module{zen}},
		{ID: "remove-vim", Name: "Remove Vim", Desc: "Remove vim before using Neovim", Pkg: "vim", Kind: apps.KindRemove, Theme: "—"},
	}

	r := &Registry{Groups: groups, Apps: appList}
	for _, g := range groups {
		r.All = append(r.All, g.Modules...)
	}
	// App-only modules (not part of the four config groups) still count for
	// Femboyness and Apply Full PinkDark.
	r.All = append(r.All, opencode, zapret, clipboard, zen)
	return r
}

// Paths returns every file any module may touch (for manual backups).
func (r *Registry) Paths() []string {
	var out []string
	for _, m := range r.All {
		out = append(out, m.Paths()...)
	}
	return out
}

// Group returns the modules of the named group (nil if unknown).
func (r *Registry) Group(id string) []module.Module {
	for _, g := range r.Groups {
		if g.ID == id {
			return g.Modules
		}
	}
	return nil
}
