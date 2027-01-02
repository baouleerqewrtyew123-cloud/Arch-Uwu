package pinkdark

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

// fakeBin puts executables with the given names into a temp dir and makes it
// the whole PATH, so tests never look at the real system and never run real
// reload commands.
func fakeBin(t *testing.T, names ...string) {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	return home
}

func apply(t *testing.T, changes []module.Change) {
	t.Helper()
	for _, c := range changes {
		if c.Delete {
			if err := os.Remove(c.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(c.Path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(c.Path, c.Content, c.Mode); err != nil {
			t.Fatal(err)
		}
	}
}

func allOK(checks []module.Check) bool {
	if len(checks) == 0 {
		return false
	}
	for _, c := range checks {
		if !c.OK {
			return false
		}
	}
	return true
}

func TestKittyPlanApplyAndCheck(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "kitty")
	m := Kitty()
	d := m.Detect()
	if !d.Usable() || d.ConfigDir != home {
		t.Fatalf("detect = %+v", d)
	}
	if m.Preset() != "" {
		t.Fatalf("preset before apply = %q", m.Preset())
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Path != filepath.Join(home, ".config/kitty/kitty.conf") {
		t.Fatalf("changes = %+v", changes)
	}
	want, err := configFS.ReadFile("configs/home/.config/kitty/kitty.conf")
	if err != nil {
		t.Fatal(err)
	}
	if string(changes[0].Content) != string(want) {
		t.Fatal("planned kitty.conf differs from the embedded PinkDark file")
	}
	apply(t, changes)
	if again, err := m.Plan(); err != nil || len(again) != 0 {
		t.Fatalf("not idempotent: %v %v", again, err)
	}
	if m.Preset() != PresetID {
		t.Fatalf("preset after apply = %q", m.Preset())
	}
	if !allOK(m.Check()) {
		t.Fatalf("checks failed after apply: %+v", m.Check())
	}

	// A modified file must be detected and planned as an update.
	path := filepath.Join(home, ".config/kitty/kitty.conf")
	if err := os.WriteFile(path, []byte("tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if m.Preset() != "" {
		t.Fatal("tampered file must not report the preset")
	}
	changes, err = m.Plan()
	if err != nil || len(changes) != 1 || changes[0].Desc != "update" {
		t.Fatalf("tampered plan = %+v, %v", changes, err)
	}
}

func TestObsoleteFilesAreRemoved(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "fish")
	old := filepath.Join(home, ".config/fish/conf.d/arch-uwu.fish")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("# old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := Fish()
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range changes {
		if c.Path == old && c.Delete {
			found = true
		}
	}
	if !found {
		t.Fatalf("old arch-uwu.fish was not scheduled for deletion: %+v", changes)
	}
	apply(t, changes)
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old arch-uwu.fish still exists: %v", err)
	}
	if !allOK(m.Check()) {
		t.Fatalf("checks after cleanup: %+v", m.Check())
	}
}

func TestMissingProgramIsSkipped(t *testing.T) {
	sandbox(t)
	t.Setenv("PATH", t.TempDir())
	m := Kitty()
	if d := m.Detect(); d.Usable() || d.Note == "" {
		t.Fatalf("detect = %+v", d)
	}
	_, err := m.Plan()
	var nu *module.NotUsableError
	if !errors.As(err, &nu) {
		t.Fatalf("Plan error = %v, want NotUsableError", err)
	}
}

func TestFirefoxUsesProfileDir(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "firefox")
	base := filepath.Join(home, ".config", "mozilla", "firefox")
	prof := filepath.Join(base, "abc.default")
	if err := os.MkdirAll(prof, 0o755); err != nil {
		t.Fatal(err)
	}
	ini := "[Profile0]\nName=test\nIsRelative=1\nPath=abc.default\nDefault=1\n"
	if err := os.WriteFile(filepath.Join(base, "profiles.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	m := Firefox()
	if d := m.Detect(); !d.Usable() || d.ConfigDir != prof {
		t.Fatalf("detect = %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 3 {
		t.Fatalf("want 3 firefox file changes, got %d", len(changes))
	}
	for _, c := range changes {
		if rel, err := filepath.Rel(prof, c.Path); err != nil || rel == ".." || filepath.IsAbs(rel) {
			t.Fatalf("change %s is outside the profile dir %s", c.Path, prof)
		}
	}
	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("firefox not applied: preset=%q checks=%+v", m.Preset(), m.Check())
	}
}

func TestEveryModuleHasEmbeddedFiles(t *testing.T) {
	mods := []*Module{Hyprland(), Hyprlock(), Kitty(), Fish(), Fastfetch(), Waybar(), SwayNC(), Clipboard(), Wofi(), Neovim(), Firefox(), GTK(), KDE(), Kvantum(), Yazi(), OpenCode(), Vicinae(), Zen(), Cursor(), Wallpaper()}
	for _, m := range mods {
		if len(m.S.Files) == 0 {
			t.Errorf("%s has no files", m.ID())
		}
		for _, f := range m.S.Files {
			if f.Body != nil {
				continue
			}
			src := f.Src
			if src == "" {
				src = f.Dest
			}
			if _, err := configFS.ReadFile("configs/" + src); err != nil {
				t.Errorf("%s: embedded file %s: %v", m.ID(), src, err)
			}
		}
	}
}

func TestHyprlockModule(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "hyprlock", "hypridle", "playerctl")
	oldSong := filepath.Join(home, ".config/Scripts/song-status")
	if err := os.MkdirAll(filepath.Dir(oldSong), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldSong, []byte("# old\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := Hyprlock()
	if d := m.Detect(); !d.Usable() || d.ConfigDir != home {
		t.Fatalf("detect: %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	// 7 files + removal of the old song-status leftover.
	if len(changes) != 8 {
		t.Fatalf("planned %d changes, want 8: %+v", len(changes), changes)
	}
	files := map[string]string{}
	for _, c := range changes {
		if c.Root {
			t.Errorf("user file %s must not be marked Root", c.Path)
		}
		if c.Delete {
			if c.Path != oldSong {
				t.Errorf("unexpected delete %s", c.Path)
			}
			continue
		}
		rel, _ := filepath.Rel(home, c.Path)
		files[filepath.ToSlash(rel)] = string(c.Content)
	}
	lockConf := files[".config/hypr/hyprlock.conf"]
	for _, want := range []string{
		"hide_cursor = false",
		"size = 380, 44",
		"position = 0, -100",
		"placeholder_text = <span foreground='gray60'>Пароль</span>",
		"fail_color = rgba(255, 77, 141, 0.85)",
		"size = 380, 112",
		"position = 0, -220",
		"sh ~/.config/Scripts/player-status title",
		"sh ~/.config/Scripts/player-status artist",
		"sh ~/.config/Scripts/player-status progress",
		"onclick = playerctl previous",
		"onclick = playerctl play-pause",
		"onclick = playerctl next",
		"sh ~/.config/Scripts/network-status",
		"sh ~/.config/Scripts/layout-status",
		"position = 0, 405",
		`date +"%k:%M"`,
	} {
		if !strings.Contains(lockConf, want) {
			t.Errorf("embedded hyprlock.conf is missing %q", want)
		}
	}
	for _, unwanted := range []string{"weather.sh", "Firefox", "Spotify", "song-status"} {
		if strings.Contains(lockConf, unwanted) {
			t.Errorf("embedded hyprlock.conf must not contain %q", unwanted)
		}
	}
	player := files[".config/Scripts/player-status"]
	for _, want := range []string{
		"PinkDark Player",
		"playerctl metadata",
		"mpris:length",
		"idle_bar",
		"playerctl status",
		"for ((i = 0; i < 32; i++))",
	} {
		if !strings.Contains(player, want) {
			t.Errorf("embedded player-status is missing %q", want)
		}
	}
	net := files[".config/Scripts/network-status"]
	if !strings.Contains(net, "󰖩") {
		t.Error("embedded network-status does not use the new Wi-Fi icon")
	}
	layout := files[".config/Scripts/layout-status"]
	for _, want := range []string{"hyprctl devices", "US", "RU"} {
		if !strings.Contains(layout, want) {
			t.Errorf("embedded layout-status is missing %q", want)
		}
	}
	wallpaper := files["Pictures/Wallpaper/current_wallpaper.png"]
	if len(wallpaper) < 100_000 {
		t.Errorf("embedded lock wallpaper looks empty (%d bytes)", len(wallpaper))
	}
	idle := files[".config/hypr/hypridle.conf"]
	for _, want := range []string{"lock_cmd", "pidof hyprlock || hyprlock", "timeout    = 300", "timeout    = 330"} {
		if !strings.Contains(idle, want) {
			t.Errorf("embedded hypridle.conf is missing %q", want)
		}
	}

	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("preset=%q checks=%+v", m.Preset(), m.Check())
	}
	if _, err := os.Stat(oldSong); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old song-status still exists: %v", err)
	}
	if again, err := m.Plan(); err != nil || len(again) != 0 {
		t.Fatalf("not idempotent: %v %v", again, err)
	}

	// Hyprlock needs the locker, the idle daemon and playerctl.
	fakeBin(t, "hyprlock", "hypridle")
	if d := Hyprlock().Detect(); d.Usable() {
		t.Fatal("Hyprlock must be unusable without playerctl")
	}
}

func TestOpenCodeModule(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "opencode")
	m := OpenCode()
	if d := m.Detect(); !d.Usable() {
		t.Fatalf("detect: %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 {
		t.Fatalf("planned %d changes, want 2", len(changes))
	}
	for _, c := range changes {
		if !strings.HasPrefix(c.Path, filepath.Join(home, ".config/opencode")) {
			t.Errorf("unexpected path %s", c.Path)
		}
		if c.Root {
			t.Errorf("user file %s must not be marked root", c.Path)
		}
	}
	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("preset=%q checks=%+v", m.Preset(), m.Check())
	}
}

func TestZenUsesProfileDir(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "zen-browser")
	base := filepath.Join(home, ".zen")
	prof := filepath.Join(base, "zen.default")
	if err := os.MkdirAll(prof, 0o755); err != nil {
		t.Fatal(err)
	}
	ini := "[Profile0]\nName=default\nIsRelative=1\nPath=zen.default\nDefault=1\n"
	if err := os.WriteFile(filepath.Join(base, "profiles.ini"), []byte(ini), 0o644); err != nil {
		t.Fatal(err)
	}
	m := Zen()
	if d := m.Detect(); !d.Usable() || d.ConfigDir != prof {
		t.Fatalf("detect: %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 3 {
		t.Fatalf("planned %d changes, want 3", len(changes))
	}
	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("preset=%q checks=%+v", m.Preset(), m.Check())
	}
}

// The Fish sudo aliases and the Waybar -> Vicinae launcher are part of the
// embedded PinkDark configs, not read from the live system.
func TestEmbeddedSudoAliasesAndVicinae(t *testing.T) {
	aliases, err := configFS.ReadFile("configs/home/.config/fish/conf.d/aliases.fish")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"alias uwu='sudo'", "alias www='sudo'"} {
		if !strings.Contains(string(aliases), want) {
			t.Errorf("embedded aliases.fish is missing %q", want)
		}
	}
	for _, name := range []string{
		"configs/home/.config/vicinae/settings.json",
		"configs/home/.local/share/vicinae/themes/pinkdark.toml",
	} {
		if _, err := configFS.ReadFile(name); err != nil {
			t.Errorf("embedded %s: %v", name, err)
		}
	}
	waybar, err := configFS.ReadFile("configs/home/.config/waybar/config.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(waybar), `"on-click": "vicinae toggle"`) {
		t.Error("embedded waybar config does not open Vicinae from the Arch button")
	}
	settings, _ := configFS.ReadFile("configs/home/.config/vicinae/settings.json")
	if !strings.Contains(string(settings), `"name": "pinkdark"`) {
		t.Error("embedded Vicinae settings do not select the pinkdark theme")
	}
}

// The embedded PinkDark configs include the tier off-screen margin (hidden
// layers must not peek into the gaps) and the bouncy notification animation.
func TestEmbeddedTierAndNotificationFixes(t *testing.T) {
	hypr, err := configFS.ReadFile("configs/home/.config/hypr/hyprland.lua")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"offscreen_pad = 256",
		"popBounce",
		`namespace = "^swaync"`,
		`animation    = "slide right"`,
		`leaf = "windowsIn"`,
		`style = "popin 87%"`,
		`inactive_opacity = 0.55`,
		`opacity = "0.96 0.55 1.0"`,
		`hl.exec_cmd("hypridle")`,
		`hl.bind(mainMod .. " + L", hl.dsp.exec_cmd("hyprlock"))`,
		`namespace = "^rofi$"`,
		`rofi -show clipboard`,
		`clipboard:bash $HOME/.config/rofi/scripts/clipboard.sh`,
		`hyprshot-arch-uwu.sh`,
		"move_window_to_monitor",
		`hl.dsp.layout("active")`,
		`hl.dsp.layout("layer down")`,
		`hl.dsp.layout("layer up")`,
		`hl.dsp.layout("window up")`,
		`hl.dsp.layout("window down")`,
	} {
		if !strings.Contains(string(hypr), want) {
			t.Errorf("embedded hyprland.lua is missing %q", want)
		}
	}
	// Weather helper (owned by Waybar) parses Yandex Weather with a wttr.in
	// fallback and serves both the Waybar module and the lock-screen label.
	weather, err := configFS.ReadFile("configs/home/.config/hypr/scripts/weather.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"yandex.ru/pogoda",
		"wttr.in/?format=j1",
		"Температура\\ воздуха",
		"waybar)",
		"icon)",
		"lock)",
	} {
		if !strings.Contains(string(weather), want) {
			t.Errorf("embedded weather.sh is missing %q", want)
		}
	}
	// The screenshot helper must guard against re-entry and freeze the screen.
	shot, err := configFS.ReadFile("configs/home/.config/hypr/scripts/hyprshot-arch-uwu.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"flock -n 9", "-m region --clipboard-only -z", "-m region -z --raw"} {
		if !strings.Contains(string(shot), want) {
			t.Errorf("embedded screenshot helper is missing %q", want)
		}
	}
	// Notifications: SwayNC (animated, frosted) instead of Dunst.
	swaync, err := configFS.ReadFile("configs/home/.config/swaync/config.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"notification-window-width": 440`, `"positionX": "right"`, `"transition-time": 350`} {
		if !strings.Contains(string(swaync), want) {
			t.Errorf("embedded SwayNC config is missing %q", want)
		}
	}
	swaycss, err := configFS.ReadFile("configs/home/.config/swaync/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--border-radius: 26px", "rgba(27, 19, 32, 0.56)", "rgba(36, 24, 43, 0.52)"} {
		if !strings.Contains(string(swaycss), want) {
			t.Errorf("embedded SwayNC style is missing %q", want)
		}
	}
	// Clipboard: rofi-wayland + cliphist, frosted PinkDark theme, no buttons.
	rofiConfig, err := configFS.ReadFile("configs/home/.config/rofi/config.rasi")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"show-icons: true", `icon-theme: "breeze-dark"`, "scroll-method: 1"} {
		if !strings.Contains(string(rofiConfig), want) {
			t.Errorf("embedded rofi config is missing %q", want)
		}
	}
	rofiTheme, err := configFS.ReadFile("configs/home/.config/rofi/pinkdark.rasi")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rgba(27, 19, 32, 0.58)", "border-radius: 16px", "lines: 4", "scrollbar: true", "children: [element-text, element-icon]", "prompt", "enabled: false"} {
		if !strings.Contains(string(rofiTheme), want) {
			t.Errorf("embedded rofi theme is missing %q", want)
		}
	}
	clip, err := configFS.ReadFile("configs/home/.config/rofi/scripts/clipboard.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"cliphist decode", "wl-copy", "ROFI_INFO", "Plain text entry: no file icon", "wtype -M ctrl -k v -m ctrl", "wtype -M ctrl -M shift -k v -m shift -m ctrl"} {
		if !strings.Contains(string(clip), want) {
			t.Errorf("embedded clipboard script is missing %q", want)
		}
	}
}

// The embedded zapret config targets Discord on the WAN interface, and the
// embedded Firefox user.js keeps the browser compatible with Quattro VPN.
func TestEmbeddedZapretAndFirefoxVPNSettings(t *testing.T) {
	zapret, err := configFS.ReadFile("configs/zapret/config")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"NFQWS_ENABLE=1",
		"MODE_FILTER=hostlist",
		"IFACE_WAN=enp7s0",
		"NFQWS_PORTS_UDP=443,50000-50099",
		"--filter-l7=discord,stun",
	} {
		if !strings.Contains(string(zapret), want) {
			t.Errorf("embedded zapret config is missing %q", want)
		}
	}
	hosts, err := configFS.ReadFile("configs/zapret/zapret-hosts-user.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"discord.com", "discord.gg", "gateway.discord.gg"} {
		if !strings.Contains(string(hosts), want) {
			t.Errorf("embedded zapret hostlist is missing %q", want)
		}
	}
	ff, err := configFS.ReadFile("configs/firefox/user.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`user_pref("network.trr.mode", 5);`,
		`user_pref("network.http.http3.enable", false);`,
		`user_pref("network.dns.disableIPv6", true);`,
	} {
		if !strings.Contains(string(ff), want) {
			t.Errorf("embedded Firefox user.js is missing %q", want)
		}
	}
}

func TestCursorModuleAppliesTheme(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "hyprctl")
	m := Cursor()
	if d := m.Detect(); !d.Usable() {
		t.Fatalf("detect: %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) < 100 {
		t.Fatalf("cursor theme has only %d files, expected the full set", len(changes))
	}
	for _, c := range changes {
		if !strings.HasPrefix(c.Path, filepath.Join(home, ".local/share/icons/PinkDark/")) {
			t.Errorf("cursor file outside theme dir: %s", c.Path)
		}
	}
	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("preset=%q checks=%+v", m.Preset(), m.Check())
	}
	for _, name := range []string{"manifest.hl", "index.theme", "cursors/default", "hyprcursors/default.hlc"} {
		if _, err := os.Stat(filepath.Join(home, ".local/share/icons/PinkDark", name)); err != nil {
			t.Errorf("missing cursor theme file %s: %v", name, err)
		}
	}
}

func TestWallpaperModuleAppliesAllThree(t *testing.T) {
	home := sandbox(t)
	fakeBin(t, "hyprpaper")
	m := Wallpaper()
	if d := m.Detect(); !d.Usable() {
		t.Fatalf("detect: %+v", d)
	}
	changes, err := m.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 4 {
		t.Fatalf("planned %d changes, want 4", len(changes))
	}
	var conf string
	for _, c := range changes {
		switch filepath.Base(c.Path) {
		case "pinkdark-aurora.png", "pinkdark-neko.png", "pinkdark-grid.png":
			if len(c.Content) < 1000 {
				t.Errorf("wallpaper %s looks empty (%d bytes)", c.Path, len(c.Content))
			}
		case "hyprpaper.conf":
			conf = string(c.Content)
		}
	}
	if !strings.Contains(conf, "wallpaper {") || !strings.Contains(conf, filepath.Join(home, ".local/share/arch-uwu/wallpapers/pinkdark-neko.png")) {
		t.Fatalf("unexpected hyprpaper.conf:\n%s", conf)
	}
	apply(t, changes)
	if m.Preset() != PresetID || !allOK(m.Check()) {
		t.Fatalf("preset=%q checks=%+v", m.Preset(), m.Check())
	}
}
