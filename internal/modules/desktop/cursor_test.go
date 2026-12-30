package desktop_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
)

func cursorSandbox(t *testing.T) (home, cfg string, calls *[]string) {
	home, cfg = sandbox(t)
	icons := filepath.Join(home, ".local", "share", "icons")
	write(t, filepath.Join(icons, "catppuccin-mocha-lavender-cursors", "cursors", "left_ptr"), "x")
	write(t, filepath.Join(icons, "Bibata-Modern", "cursors", "left_ptr"), "x")
	write(t, filepath.Join(icons, "uwu-hypr", "manifest.hl"), "name = uwu-hypr\n")
	write(t, filepath.Join(icons, "Has Space", "cursors", "left_ptr"), "x")         // must be ignored
	write(t, filepath.Join(icons, "Papirus-Dark", "index.theme"), "[Icon Theme]\n") // icons only: no cursors
	var log []string
	themed.Run = func(_ context.Context, n string, a ...string) error {
		log = append(log, n+" "+strings.Join(a, " "))
		return nil
	}
	return home, cfg, &log
}

func newCursor(t *testing.T, theme, size string) *themed.Module {
	m := desktop.Cursor()
	m.SetOpt("theme", theme)
	m.SetOpt("size", size)
	return m
}

func TestCursorThemeListIsRealAndFeaturedFirst(t *testing.T) {
	cursorSandbox(t)
	var names []string
	for _, c := range desktop.CursorThemes() {
		if c.Name != "Adwaita" { // the sandbox's real /usr/share/icons may add system themes
			names = append(names, c.Name)
		}
	}
	got := strings.Join(names, ",")
	if got != "catppuccin-mocha-lavender-cursors,Bibata-Modern,uwu-hypr" {
		t.Fatalf("themes = %s (spaces and icon-only themes must be left out)", got)
	}
}

func TestCursorConfApplyChecksIdempotentRemove(t *testing.T) {
	home, cfg, calls := cursorSandbox(t)
	user := userFiles(cfg)
	user[filepath.Join(cfg, "gtk-3.0", "settings.ini")] = "[Settings]\ngtk-font-name=Sans 10\ngtk-cursor-theme-name=OldTheme\n"
	for p, c := range user {
		write(t, p, c)
	}
	before := map[string]string{}
	for p := range user {
		before[p] = read(p)
	}
	mainBefore := read(filepath.Join(cfg, "hypr", "hyprland.conf"))

	m := newCursor(t, "uwu-hypr", "32")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("check %q fails: %s", c.Name, c.Detail)
		}
	}
	f := read(filepath.Join(cfg, "hypr", "arch-uwu-cursor.conf"))
	for _, want := range []string{"env = XCURSOR_THEME,uwu-hypr", "env = XCURSOR_SIZE,32", "env = HYPRCURSOR_THEME,uwu-hypr"} {
		if !strings.Contains(f, want) {
			t.Errorf("cursor file lacks %q:\n%s", want, f)
		}
	}
	if !strings.Contains(read(filepath.Join(cfg, "hypr", "hyprland.conf")), "source = ~/.config/hypr/arch-uwu-cursor.conf") {
		t.Error("hyprland.conf does not source the cursor file")
	}
	for _, g := range []string{"gtk-3.0", "gtk-4.0"} {
		ini := read(filepath.Join(cfg, g, "settings.ini"))
		if !strings.Contains(ini, "gtk-cursor-theme-name=uwu-hypr") || !strings.Contains(ini, "gtk-cursor-theme-size=32") || !strings.Contains(ini, "gtk-font-name=Sans 10") {
			t.Errorf("%s settings.ini wrong:\n%s", g, ini)
		}
	}
	if ini := read(filepath.Join(cfg, "gtk-3.0", "settings.ini")); !strings.Contains(ini, "#uwu# gtk-cursor-theme-name=OldTheme") {
		t.Errorf("the user's own cursor line was not shadowed:\n%s", ini)
	}
	// Live apply: hyprcursor theme => hyprctl setcursor was run.
	if !strings.Contains(strings.Join(*calls, "\n"), "hyprctl setcursor uwu-hypr 32") {
		t.Errorf("no live setcursor: %v", *calls)
	}
	// Selection is read back from disk.
	m2 := desktop.Cursor()
	m2.LoadOpts()
	if m2.Opt("theme") != "uwu-hypr" || m2.Opt("size") != "32" {
		t.Errorf("LoadOpts: %s %s", m2.Opt("theme"), m2.Opt("size"))
	}
	if plan, err := m.Plan(); err != nil || len(plan) != 0 {
		t.Fatalf("not idempotent: %v %v", plan, err)
	}
	// An Xcursor-only theme must NOT call hyprctl setcursor (it only takes hyprcursor themes).
	*calls = nil
	m3 := newCursor(t, "Bibata-Modern", "24")
	if err := run(t, m3, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(*calls, "\n"), "setcursor") {
		t.Errorf("setcursor called for an Xcursor theme: %v", *calls)
	}
	if strings.Contains(read(filepath.Join(cfg, "hypr", "arch-uwu-cursor.conf")), "HYPRCURSOR") {
		t.Error("HYPRCURSOR_* written for an Xcursor theme")
	}
	// Remove: everything the user owns comes back byte for byte.
	if err := run(t, m3, true); err != nil {
		t.Fatal(err)
	}
	for p, b := range before {
		if read(p) != b {
			t.Errorf("%s not restored:\n%s", p, read(p))
		}
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.conf")) != mainBefore {
		t.Error("hyprland.conf not restored")
	}
	if _, err := os.Stat(filepath.Join(cfg, "hypr", "arch-uwu-cursor.conf")); err == nil {
		t.Error("cursor file still exists")
	}
	_ = home
}

func TestCursorKeepIsOffAndMissingThemeRefused(t *testing.T) {
	_, cfg, _ := cursorSandbox(t)
	m := desktop.Cursor()
	if plan, err := m.Plan(); err != nil || len(plan) != 0 {
		t.Fatalf("keep must plan nothing: %v %v", plan, err)
	}
	if cs := m.Check(); len(cs) != 0 {
		t.Fatalf("an off module reports checks: %v", cs)
	}
	bad := newCursor(t, "Bibata-Modern", "24")
	os.RemoveAll(filepath.Join(os.Getenv("XDG_DATA_HOME"), "icons", "Bibata-Modern")) // uninstalled after selecting
	if _, err := bad.Plan(); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing theme accepted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg, "hypr", "arch-uwu-cursor.conf")); err == nil {
		t.Fatal("file written for a missing theme")
	}
}

func TestCursorChecksSeeBrokenStateAndConflicts(t *testing.T) {
	_, cfg, _ := cursorSandbox(t)
	m := newCursor(t, "Bibata-Modern", "24")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	fail := func(name string) bool {
		for _, c := range m.Check() {
			if c.Name == name {
				return !c.OK
			}
		}
		t.Fatalf("no check %q", name)
		return false
	}
	// The user's own env in another file conflicts.
	write(t, filepath.Join(cfg, "hypr", "mine.conf"), "env = XCURSOR_THEME,Other\n")
	if !fail("no conflicting XCURSOR_* in your own config") {
		t.Error("conflict not noticed")
	}
	os.Remove(filepath.Join(cfg, "hypr", "mine.conf"))
	// GTK settings.ini loses our block.
	os.Remove(filepath.Join(cfg, "gtk-4.0", "settings.ini"))
	if !fail("GTK 4 settings.ini uses the cursor") {
		t.Error("missing GTK block not noticed")
	}
	// Hyprland no longer sources the file.
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf)
	if !fail("Hyprland config loads the cursor env") || !fail("Hyprland, Qt and Xwayland get XCURSOR_THEME/SIZE") {
		t.Error("unsourced file not noticed")
	}
}

func TestCursorLuaModeRunsUnderTexlua(t *testing.T) {
	_, cfg, _ := cursorSandbox(t)
	toLua(t, cfg, "local mod = \"SUPER\"\n")
	m := newCursor(t, "uwu-hypr", "28")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("check %q fails: %s", c.Name, c.Detail)
		}
	}
	lua := filepath.Join(cfg, "hypr", "arch-uwu-cursor.lua")
	if !strings.Contains(read(filepath.Join(cfg, "hypr", "hyprland.lua")), `require("arch-uwu-cursor")`) {
		t.Fatal("hyprland.lua does not require the cursor file")
	}
	if texlua, err := exec.LookPath("texlua"); err == nil {
		stub := filepath.Join(t.TempDir(), "stub.lua")
		write(t, stub, `local env = {}
hl = { env = function(k, v) assert(type(k) == "string" and type(v) == "string"); env[k] = v end }
dofile(arg[1])
assert(env.XCURSOR_THEME == "uwu-hypr" and env.XCURSOR_SIZE == "28" and env.HYPRCURSOR_THEME == "uwu-hypr", "env wrong")`)
		if out, err := exec.Command(texlua, stub, lua).CombinedOutput(); err != nil {
			t.Fatalf("generated Lua fails: %v\n%s", err, out)
		}
	}
	if err := run(t, m, true); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(cfg, "hypr", "hyprland.lua")) != "local mod = \"SUPER\"\n" {
		t.Fatal("hyprland.lua not restored")
	}
}

func TestCursorLuaEndingWithReturnIsNotUsable(t *testing.T) {
	_, cfg, _ := cursorSandbox(t)
	toLua(t, cfg, "local mod = 1\nreturn {}\n")
	notUsable(t, newCursor(t, "Bibata-Modern", "24"))
}
