package pinkdark

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

// The module constructors below are the complete list of what this build
// knows how to apply. Every one of them is installed on the target system;
// anything else (Discord, btop, yazi, hyprsunset, ...) was removed together
// with its module.

// Hyprland applies the user's full ~/.config/hypr/hyprland.lua.
func Hyprland() *Module {
	return New(Spec{
		ID: "hyprland", Name: "Hyprland", Category: module.CatHyprland,
		Bin: []string{"hyprland"},
		Files: homeFiles(
			".config/hypr/hyprland.lua",
			".config/hypr/scripts/hyprshot-arch-uwu.sh",
		),
		Obsolete: []string{".config/hypr/arch-uwu.lua", ".config/hypr/arch-uwu.conf"},
		Reload:   [][]string{{"hyprctl", "reload"}},
	})
}

// Hyprlock applies the PinkDark lock screen (layout inspired by
// FireDrop6000/hyprland-mydots): huge clock + Russian date, sharp PinkDark
// lock wallpaper, a slim glass password field, a compact transparent music
// player with seek bar and clickable controls, and corner status icons.
// Hypridle locks the session after 5 minutes of inactivity.
func Hyprlock() *Module {
	return New(Spec{
		ID: "hyprlock", Name: "Hyprlock", Category: module.CatLogin,
		Bin: []string{"hyprlock", "hypridle", "playerctl"},
		Files: []File{
			{Dest: ".config/hypr/hyprlock.conf", Src: "home/.config/hypr/hyprlock.conf"},
			{Dest: ".config/hypr/hypridle.conf", Src: "home/.config/hypr/hypridle.conf"},
			{Dest: ".config/Scripts/player-status", Src: "home/.config/Scripts/player-status"},
			{Dest: ".config/Scripts/network-status", Src: "home/.config/Scripts/network-status"},
			{Dest: ".config/Scripts/layout-status", Src: "home/.config/Scripts/layout-status"},
			{Dest: ".config/Scripts/battery-status", Src: "home/.config/Scripts/battery-status"},
			{Dest: "Pictures/Wallpaper/current_wallpaper.png", Src: "wallpapers/lockscreen.png"},
		},
		Obsolete: []string{".config/Scripts/song-status", ".config/hypr/arch-uwu-lock.conf"},
		Reload:   [][]string{{"sh", "-c", "pkill -x hypridle 2>/dev/null; (hypridle >/dev/null 2>&1 &)"}},
	})
}

// Kitty applies the user's PinkDark kitty.conf.
func Kitty() *Module {
	return New(Spec{
		ID: "kitty", Name: "Kitty", Category: module.CatTerminal,
		Bin:      []string{"kitty"},
		Files:    homeFiles(".config/kitty/kitty.conf"),
		Obsolete: []string{".config/kitty/arch-uwu.conf"},
		Reload:   [][]string{{"pkill", "-SIGUSR1", "-x", "kitty"}},
	})
}

// Fish applies the user's fish config and the PinkDark color file.
func Fish() *Module {
	return New(Spec{
		ID: "fish", Name: "Fish", Category: module.CatTerminal,
		Bin: []string{"fish"},
		Files: homeFiles(
			".config/fish/config.fish",
			".config/fish/conf.d/pink.fish",
			".config/fish/conf.d/aliases.fish",
		),
		Obsolete: []string{".config/fish/conf.d/arch-uwu.fish"},
	})
}

// Fastfetch applies the user's own fastfetch config.jsonc. The old
// arch-uwu cat config and logo are removed.
func Fastfetch() *Module {
	return New(Spec{
		ID: "fastfetch", Name: "Fastfetch", Category: module.CatTerminal,
		Bin:   []string{"fastfetch"},
		Files: homeFiles(".config/fastfetch/config.jsonc"),
		Obsolete: []string{
			".config/fastfetch/arch-uwu.jsonc",
			".config/fastfetch/arch-uwu-logo.txt",
		},
	})
}

// Waybar applies the user's PinkDark waybar config.jsonc and style.css.
func Waybar() *Module {
	return New(Spec{
		ID: "waybar", Name: "Waybar", Category: module.CatWaybar,
		Bin: []string{"waybar"},
		Files: homeFiles(
			".config/waybar/config.jsonc",
			".config/waybar/style.css",
			".config/hypr/scripts/weather.sh",
		),
		Obsolete: []string{".config/waybar/arch-uwu.css"},
		Reload:   [][]string{{"pkill", "-SIGUSR2", "-x", "waybar"}},
	})
}

// SwayNC applies the PinkDark notification cards: frosted glass, pink border,
// and animated slide-in from the monitor edge (SwayNotificationCenter).
func SwayNC() *Module {
	return New(Spec{
		ID: "swaync", Name: "SwayNC", Category: module.CatWaybar,
		Bin: []string{"swaync"},
		Files: homeFiles(
			".config/swaync/config.json",
			".config/swaync/style.css",
		),
		Obsolete: []string{".config/dunst/dunstrc"},
		Reload: [][]string{
			{"systemctl", "--user", "enable", "--now", "swaync.service"},
			{"swaync-client", "--reload-config"},
			{"swaync-client", "--reload-css"},
		},
	})
}

// Clipboard applies the PinkDark frosted rofi clipboard menu (cliphist +
// rofi-wayland + wl-clipboard + wtype). It shows text, image thumbnails and
// file icons/names, and pastes the chosen item into the focused field.
func Clipboard() *Module {
	return New(Spec{
		ID: "clipboard", Name: "Clipboard (rofi)", Category: module.CatApps,
		Bin: []string{"rofi", "cliphist", "wl-copy", "wtype", "jq"},
		Files: homeFiles(
			".config/rofi/config.rasi",
			".config/rofi/pinkdark.rasi",
			".config/rofi/scripts/clipboard.sh",
		),
		Obsolete: []string{
			".config/copyq/copyq.conf",
			".config/copyq/themes/pinkdark.ini",
			".config/copyq/copyq-commands.ini",
		},
		Reload: [][]string{{"sh", "-c", "pkill -x rofi 2>/dev/null; true"}},
	})
}

// Wofi applies the user's PinkDark wofi config and stylesheet.
func Wofi() *Module {
	return New(Spec{
		ID: "wofi", Name: "Wofi", Category: module.CatTerminal,
		Bin: []string{"wofi"},
		Files: homeFiles(
			".config/wofi/config",
			".config/wofi/style.css",
		),
	})
}

// Neovim applies the user's LazyVim setup with the PinkDark colorscheme.
func Neovim() *Module {
	return New(Spec{
		ID: "nvim", Name: "Neovim", Category: module.CatApps,
		Bin: []string{"nvim"},
		Files: homeFiles(
			".config/nvim/init.lua",
			".config/nvim/lua/config/lazy.lua",
			".config/nvim/lua/config/keymaps.lua",
			".config/nvim/lua/config/options.lua",
			".config/nvim/lua/config/autocmds.lua",
			".config/nvim/lua/plugins/theme.lua",
			".config/nvim/lua/plugins/ui.lua",
		),
	})
}

// Firefox applies the user's user.js and userChrome/userContent styles to the
// default Firefox profile. Firefox reads them at start-up.
func Firefox() *Module {
	return New(Spec{
		ID: "firefox", Name: "Firefox", Category: module.CatApps,
		Bin:  []string{"firefox"},
		Root: firefoxProfile,
		Files: []File{
			{Dest: "user.js", Src: "firefox/user.js"},
			{Dest: "chrome/userChrome.css", Src: "firefox/chrome/userChrome.css"},
			{Dest: "chrome/userContent.css", Src: "firefox/chrome/userContent.css"},
		},
	})
}

// GTK applies the user's GTK 3/4/2 settings and PinkDark color overrides.
func GTK() *Module {
	return New(Spec{
		ID: "gtk", Name: "GTK", Category: module.CatGTKQt,
		Bin: []string{"gtk-update-icon-cache"},
		Files: homeFiles(
			".config/gtk-3.0/settings.ini",
			".config/gtk-3.0/gtk.css",
			".config/gtk-3.0/colors.css",
			".config/gtk-4.0/settings.ini",
			".config/gtk-4.0/gtk.css",
			".config/gtk-4.0/colors.css",
			".gtkrc-2.0",
		),
	})
}

// KDE applies the user's kdeglobals, the PinkDark color scheme and the
// environment.d file for Qt/GTK variables.
func KDE() *Module {
	return New(Spec{
		ID: "kde", Name: "KDE / Qt", Category: module.CatGTKQt,
		Bin: []string{"kwriteconfig6"},
		Files: homeFiles(
			".config/kdeglobals",
			".local/share/color-schemes/PinkDark.colors",
			".config/environment.d/50-pinkdark.conf",
		),
	})
}

// Kvantum applies the user's PinkDark Kvantum theme and selection.
func Kvantum() *Module {
	return New(Spec{
		ID: "kvantum", Name: "Kvantum", Category: module.CatGTKQt,
		Bin: []string{"kvantummanager"},
		Files: homeFiles(
			".config/Kvantum/kvantum.kvconfig",
			".config/Kvantum/PinkDark/PinkDark.kvconfig",
			".config/Kvantum/PinkDark/PinkDark.svg",
		),
	})
}

// --- Firefox profile discovery ------------------------------------------------

type iniSection struct {
	name string
	kv   map[string]string
}

func readINI(path string) ([]iniSection, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []iniSection
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]"):
			out = append(out, iniSection{l[1 : len(l)-1], map[string]string{}})
		case len(out) > 0:
			if k, v, ok := strings.Cut(l, "="); ok {
				out[len(out)-1].kv[k] = v
			}
		}
	}
	return out, sc.Err()
}

// firefoxProfile finds the profile Firefox starts by default. It looks in the
// classic ~/.mozilla/firefox first, then in the XDG location
// (~/.config/mozilla/firefox) used by new installs.
func firefoxProfile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	bases := []string{filepath.Join(home, ".mozilla", "firefox")}
	if cfg, err := os.UserConfigDir(); err == nil {
		bases = append(bases, filepath.Join(cfg, "mozilla", "firefox"))
	}
	for _, base := range bases {
		sections, err := readINI(filepath.Join(base, "profiles.ini"))
		if err != nil {
			continue
		}
		rel, err := defaultProfile(sections)
		if err != nil {
			return "", fmt.Errorf("%s: %w - skipped", filepath.Join(base, "profiles.ini"), err)
		}
		dir := rel
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(base, rel)
		}
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return "", fmt.Errorf("Firefox profile %s does not exist - skipped", dir)
		}
		return dir, nil
	}
	return "", errors.New("no Firefox profile yet (start Firefox once) - skipped")
}

func defaultProfile(sections []iniSection) (string, error) {
	installs := map[string]bool{}
	var profiles []map[string]string
	for _, s := range sections {
		if strings.HasPrefix(s.name, "Install") && s.kv["Default"] != "" {
			installs[s.kv["Default"]] = true
		}
		if strings.HasPrefix(s.name, "Profile") && s.kv["Path"] != "" {
			profiles = append(profiles, s.kv)
		}
	}
	if len(installs) == 1 {
		for p := range installs {
			return p, nil
		}
	}
	if len(installs) > 1 {
		return "", errors.New("several Firefox installs use different default profiles, arch-uwu will not guess")
	}
	for _, p := range profiles {
		if p["Default"] == "1" {
			return p["Path"], nil
		}
	}
	if len(profiles) == 1 {
		return profiles[0]["Path"], nil
	}
	return "", errors.New("cannot tell which profile is the default")
}

// OpenCode applies the user's PinkDark opencode theme and selects it.
func OpenCode() *Module {
	return New(Spec{
		ID: "opencode", Name: "opencode", Category: module.CatApps,
		Bin: []string{"opencode"},
		Files: homeFiles(
			".config/opencode/cli.json",
			".config/opencode/themes/pinkdark.json",
		),
	})
}

// Vicinae applies the PinkDark launcher theme and its settings (the Arch
// button on the Waybar opens `vicinae toggle`).
func Vicinae() *Module {
	return New(Spec{
		ID: "vicinae", Name: "Vicinae", Category: module.CatTerminal,
		Bin: []string{"vicinae"},
		Files: homeFiles(
			".config/vicinae/settings.json",
			".local/share/vicinae/themes/pinkdark.toml",
		),
	})
}

// Yazi applies the PinkDark Yazi file manager theme and settings.
func Yazi() *Module {
	return New(Spec{
		ID: "yazi", Name: "Yazi", Category: module.CatApps,
		Bin: []string{"yazi"},
		Files: homeFiles(
			".config/yazi/theme.toml",
			".config/yazi/yazi.toml",
		),
	})
}

// Cursor applies the embedded PinkDark cursor theme: hyprcursor .hlc files
// for Hyprland plus Xcursor files for XWayland/GTK/Qt apps.
func Cursor() *Module {
	return New(Spec{
		ID: "cursor", Name: "Cursor", Category: module.CatCursor,
		Bin:    []string{"hyprctl"},
		Files:  homeTree(".local/share/icons/PinkDark"),
		Reload: [][]string{{"hyprctl", "setcursor", "PinkDark", "24"}},
	})
}

// Wallpaper installs the three embedded PinkDark wallpapers and writes a
// hyprpaper.conf selecting the neko one by default.
func Wallpaper() *Module {
	return New(Spec{
		ID: "wallpaper", Name: "Wallpaper", Category: module.CatWallpapers,
		Bin: []string{"hyprpaper"},
		Files: []File{
			{Dest: ".local/share/arch-uwu/wallpapers/pinkdark-aurora.png", Src: "wallpapers/01-aurora.png"},
			{Dest: ".local/share/arch-uwu/wallpapers/pinkdark-neko.png", Src: "wallpapers/02-neko.png"},
			{Dest: ".local/share/arch-uwu/wallpapers/pinkdark-grid.png", Src: "wallpapers/03-grid.png"},
			{Dest: ".config/hypr/hyprpaper.conf", Body: func(base string) ([]byte, error) {
				return []byte(fmt.Sprintf("wallpaper {\n    monitor =\n    path = %s/.local/share/arch-uwu/wallpapers/pinkdark-neko.png\n    fit_mode = cover\n}\n", base)), nil
			}},
		},
		Reload: [][]string{{"sh", "-c", "pkill -x hyprpaper 2>/dev/null; (hyprpaper >/dev/null 2>&1 &)"}},
	})
}

// ZapretBaseDir is the root prefix for zapret files. Production uses "/";
// tests override it with a temporary directory.
var ZapretBaseDir = "/"

// Zapret applies the PinkDark zapret (bol-van/zapret) DPI bypass config:
// nfqws on the WAN interface, hostlist with Discord domains, QUIC and
// Discord/STUN voice desync. The service itself is enabled by Reload.
func Zapret() *Module {
	base := ZapretBaseDir
	return New(Spec{
		ID: "zapret", Name: "Zapret", Category: module.CatApps,
		Bin:     []string{"nfqws"},
		Sudo:    true,
		BaseDir: base,
		NeedDir: filepath.Join(base, "opt/zapret"),
		Files: []File{
			{Dest: "opt/zapret/config", Src: "zapret/config"},
			{Dest: "opt/zapret/ipset/zapret-hosts-user.txt", Src: "zapret/zapret-hosts-user.txt"},
		},
		Reload: [][]string{{"sudo", "-n", "systemctl", "enable", "--now", "zapret.service"}},
	})
}

// Zen applies the Firefox-based PinkDark chrome to the default Zen Browser
// profile (the same user.js / userChrome.css files as Firefox).
func Zen() *Module {
	return New(Spec{
		ID: "zen", Name: "Zen Browser", Category: module.CatApps,
		BinAny: []string{"zen-browser", "zen", "zen-browser-bin"},
		Root:   zenProfile,
		Files: []File{
			{Dest: "user.js", Src: "firefox/user.js"},
			{Dest: "chrome/userChrome.css", Src: "firefox/chrome/userChrome.css"},
			{Dest: "chrome/userContent.css", Src: "firefox/chrome/userContent.css"},
		},
	})
}

// zenProfile finds the default Zen Browser profile. Zen is a Firefox fork and
// keeps its profiles under ~/.zen (or $XDG_CONFIG_HOME/zen).
func zenProfile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	bases := []string{filepath.Join(home, ".zen")}
	if cfg, err := os.UserConfigDir(); err == nil {
		bases = append(bases, filepath.Join(cfg, "zen"))
	}
	for _, base := range bases {
		sections, err := readINI(filepath.Join(base, "profiles.ini"))
		if err != nil {
			continue
		}
		rel, err := defaultProfile(sections)
		if err != nil {
			return "", fmt.Errorf("%s: %w - skipped", filepath.Join(base, "profiles.ini"), err)
		}
		dir := rel
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(base, rel)
		}
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return "", fmt.Errorf("Zen profile %s does not exist - skipped", dir)
		}
		return dir, nil
	}
	return "", errors.New("no Zen Browser profile yet (start Zen Browser once) - skipped")
}
