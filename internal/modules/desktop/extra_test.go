package desktop_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
)

func mod(t *testing.T, id string) *themed.Module {
	t.Helper()
	m := find(id)
	if m == nil {
		t.Fatalf("no module %s", id)
	}
	return m
}

func notUsable(t *testing.T, m module.Module) *module.NotUsableError {
	t.Helper()
	_, err := m.Plan()
	var nu *module.NotUsableError
	if !errors.As(err, &nu) {
		t.Fatalf("%s: want NotUsableError, got %v", m.ID(), err)
	}
	return nu
}

func toLua(t *testing.T, cfg, user string) {
	t.Helper()
	os.Remove(filepath.Join(cfg, "hypr", "hyprland.conf"))
	write(t, filepath.Join(cfg, "hypr", "hyprland.lua"), user)
}

// ---- screenshots ------------------------------------------------------------

func TestScreenshotBindsConf(t *testing.T) {
	_, cfg := sandbox(t)
	m := mod(t, "screenshots")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	got := read(filepath.Join(cfg, "hypr", "arch-uwu-binds.conf"))
	for _, want := range []string{"bind = , Print, exec, mkdir -p ~/Pictures/Screenshots && grim ",
		`bind = SHIFT, Print, exec, mkdir -p ~/Pictures/Screenshots && grim -g "$(slurp)"`,
		`bind = CTRL, Print, exec, grim -g "$(slurp)" - | swappy -f -`} {
		if !strings.Contains(got, want) {
			t.Errorf("binds file lacks %q:\n%s", want, got)
		}
	}
	main := read(filepath.Join(cfg, "hypr", "hyprland.conf"))
	if !strings.HasPrefix(main, baseConf) || !strings.Contains(main, "source = ~/.config/hypr/arch-uwu-binds.conf") {
		t.Errorf("hyprland.conf wrong:\n%s", main)
	}
	// swappy missing: the editor bind disappears, the rest stays.
	themed.LookPath = func(n string) (string, error) {
		if n == "swappy" {
			return "", os.ErrNotExist
		}
		return "/usr/bin/fake", nil
	}
	m2 := mod(t, "screenshots")
	if err := run(t, m2, false); err != nil {
		t.Fatal(err)
	}
	if got := read(filepath.Join(cfg, "hypr", "arch-uwu-binds.conf")); strings.Contains(got, "swappy") || !strings.Contains(got, "SHIFT, Print") {
		t.Errorf("swappy bind not dropped:\n%s", got)
	}
}

func TestScreenshotBindsLuaSyntaxAndTexlua(t *testing.T) {
	_, cfg := sandbox(t)
	user := "local mainMod = \"SUPER\"\nhl.bind(mainMod .. \" + Q\", hl.dsp.window.close())\n"
	toLua(t, cfg, user)
	for _, keys := range []string{"print", "super"} {
		m := mod(t, "screenshots")
		m.SetOpt("keys", keys)
		if err := run(t, m, false); err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Check() {
			if !c.OK {
				t.Errorf("%s: check %q failed (%s)", keys, c.Name, c.Detail)
			}
		}
		lua := filepath.Join(cfg, "hypr", "arch-uwu-binds.lua")
		got := read(lua)
		if !strings.Contains(got, `hl.bind("Print", hl.dsp.exec_cmd('mkdir -p`) && keys == "print" {
			t.Errorf("Lua bind syntax wrong:\n%s", got)
		}
		if !strings.Contains(read(filepath.Join(cfg, "hypr", "hyprland.lua")), `require("arch-uwu-binds")`) {
			t.Error("hyprland.lua does not require the binds")
		}
		if _, err := os.Stat(filepath.Join(cfg, "hypr", "arch-uwu-binds.conf")); err == nil {
			t.Error("a .conf file was written on a Lua system")
		}
		if texlua, err := exec.LookPath("texlua"); err == nil {
			stub := filepath.Join(t.TempDir(), "stub.lua")
			write(t, stub, `local n = 0
hl = { dsp = { exec_cmd = function(c) assert(type(c) == "string" and c:find("grim")); return c end },
       bind = function(k, d) assert(type(k) == "string" and d); n = n + 1; print(k) end }
dofile(arg[1]); assert(n == 3, "expected 3 binds, got " .. n)`)
			out, err := exec.Command(texlua, stub, lua).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: generated Lua fails: %v\n%s", keys, err, out)
			}
		}
		if err := run(t, m, true); err != nil {
			t.Fatal(err)
		}
		if read(filepath.Join(cfg, "hypr", "hyprland.lua")) != user {
			t.Fatal("hyprland.lua not restored byte for byte")
		}
	}
}

func TestScreenshotConflictsAreSkippedAndReported(t *testing.T) {
	for _, lua := range []bool{false, true} {
		_, cfg := sandbox(t)
		userBinds := "bind = $mod, Print, exec, flameshot gui\nbind = SHIFT, Print, exec, other\n"
		if lua {
			toLua(t, cfg, "local mod = \"SUPER\"\nhl.bind(\"SHIFT + Print\", hl.dsp.exec_cmd(\"other\"))\nhl.bind(\"CTRL + Print\", hl.dsp.exec_cmd(\"x\"))\n")
		} else {
			write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf+userBinds)
		}
		m := mod(t, "screenshots")
		// Plain Print is free on Lua, taken on conf only with $mod: use the
		// Print / Shift+Print set and look at what ends up in the file.
		plans, _, err := engine.Plans([]module.Module{m})
		if err != nil || len(plans) != 1 {
			t.Fatalf("lua=%v plans: %v %d", lua, err, len(plans))
		}
		var desc string
		for _, ch := range plans[0].Changes {
			desc += ch.Desc + "\n"
		}
		if !strings.Contains(desc, "SKIPPED") || !strings.Contains(desc, "SHIFT+Print") {
			t.Errorf("lua=%v: confirmation text does not warn:\n%s", lua, desc)
		}
		if err := run(t, m, false); err != nil {
			t.Fatal(err)
		}
		file := "arch-uwu-binds.conf"
		if lua {
			file = "arch-uwu-binds.lua"
		}
		got := read(filepath.Join(cfg, "hypr", file))
		if strings.Contains(got, "SHIFT, Print") || strings.Contains(got, `"SHIFT + Print"`) || strings.Contains(got, `"CTRL + Print"`) || strings.Contains(got, "CTRL, Print") && lua {
			t.Errorf("lua=%v: a taken key was overridden:\n%s", lua, got)
		}
		var clash *module.Check
		for _, c := range m.Check() {
			if strings.HasPrefix(c.Name, "no screenshot key clashes") {
				c := c
				clash = &c
			}
		}
		if clash == nil || clash.OK || !strings.Contains(clash.Detail, "Print") {
			t.Errorf("lua=%v: clash not reported by Check: %+v", lua, clash)
		}
	}
}

func TestScreenshotEverythingTakenIsNotUsable(t *testing.T) {
	_, cfg := sandbox(t)
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"),
		"bind = , Print, exec, a\nbind = SHIFT, Print, exec, b\nbind = CONTROL, Print, exec, c\n")
	nu := notUsable(t, mod(t, "screenshots"))
	if !strings.Contains(nu.Reason, "already bound") {
		t.Errorf("reason: %q", nu.Reason)
	}
	if exists := read(filepath.Join(cfg, "hypr", "arch-uwu-binds.conf")); exists != "<missing>" {
		t.Error("something was written")
	}
}

func TestScreenshotLuaEndingWithReturnAndNewHyprlandConf(t *testing.T) {
	_, cfg := sandbox(t)
	toLua(t, cfg, "hl.monitor({})\nreturn M\n")
	if nu := notUsable(t, mod(t, "screenshots")); !strings.Contains(nu.Reason, "return") {
		t.Errorf("reason: %q", nu.Reason)
	}
	// Hyprland 0.57 ignores hyprland.conf: binds there would silently do nothing.
	_, cfg = sandbox(t)
	themed.Output = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "--version" {
			return []byte("Hyprland 0.57.1 built from branch main\n"), nil
		}
		return nil, nil
	}
	if nu := notUsable(t, mod(t, "screenshots")); !strings.Contains(nu.Reason, "0.57") {
		t.Errorf("reason: %q", nu.Reason)
	}
	if read(filepath.Join(cfg, "hypr", "arch-uwu-binds.conf")) != "<missing>" {
		t.Error("something was written")
	}
}

// ---- hypridle / hyprsunset ----------------------------------------------------

func TestIdleModulesAreOptInAndNeverReplaceUserConfigs(t *testing.T) {
	_, cfg := sandbox(t)
	for _, c := range []struct{ id, key, file string }{{"hypridle", "idle", "hypridle.conf"}, {"hyprsunset", "night", "hyprsunset.conf"}} {
		m := mod(t, c.id)
		plans, _, err := engine.Plans([]module.Module{m})
		if err != nil || len(plans) != 0 || len(m.Check()) != 0 {
			t.Fatalf("%s writes or scores although it is off: %v %d", c.id, err, len(plans))
		}
		// Own config present: refuse, byte for byte untouched.
		path := filepath.Join(cfg, "hypr", c.file)
		write(t, path, "# mine\n")
		m.CycleOpt(c.key, 1)
		if nu := notUsable(t, m); !strings.Contains(nu.Reason, "already have your own") {
			t.Errorf("%s reason: %q", c.id, nu.Reason)
		}
		if read(path) != "# mine\n" {
			t.Errorf("%s: the user's file was changed", c.id)
		}
		// Even switching to off must not delete the user's file.
		m.SetOpt(c.key, "off")
		if err := run(t, m, false); err != nil || read(path) != "# mine\n" {
			t.Errorf("%s: off touched the user's file: %v", c.id, err)
		}
		os.Remove(path)
	}
}

func TestHypridleContentPerSyntaxAndOffRemovesIt(t *testing.T) {
	for _, lua := range []bool{false, true} {
		_, cfg := sandbox(t)
		if lua {
			toLua(t, cfg, "-- user\nhl.exec_cmd(\"hypridle\")\nhl.exec_cmd(\"hyprsunset\")\n")
		}
		m := mod(t, "hypridle")
		m.SetOpt("idle", "10")
		if err := run(t, m, false); err != nil {
			t.Fatal(err)
		}
		got := read(filepath.Join(cfg, "hypr", "hypridle.conf"))
		for _, want := range []string{"timeout = 600", "timeout = 630", "lock_cmd = pidof hyprlock || hyprlock"} {
			if !strings.Contains(got, want) {
				t.Errorf("lua=%v lacks %q", lua, want)
			}
		}
		newSyntax := strings.Contains(got, `hl.dsp.dpms({ action = "disable" })`) && strings.Contains(got, `hl.dsp.dpms({ action = "enable" })`)
		oldSyntax := strings.Contains(got, "hyprctl dispatch dpms off") && strings.Contains(got, "hyprctl dispatch dpms on")
		if lua != newSyntax || lua == oldSyntax {
			t.Errorf("lua=%v: wrong dpms syntax:\n%s", lua, got)
		}
		for _, c := range m.Check() {
			if !c.OK {
				t.Errorf("lua=%v: %q failed: %s", lua, c.Name, c.Detail)
			}
		}
		m.SetOpt("idle", "off")
		if err := run(t, m, false); err != nil {
			t.Fatal(err)
		}
		if read(filepath.Join(cfg, "hypr", "hypridle.conf")) != "<missing>" {
			t.Errorf("lua=%v: switching off did not remove our file", lua)
		}
	}
}

func TestIdleChecksFailWithoutAutostartAndWorkWithSystemd(t *testing.T) {
	home, cfg := sandbox(t)
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf+"# exec-once = nothing\n")
	os.WriteFile(filepath.Join(cfg, "hypr", "hyprland.conf"), []byte("$mod = SUPER\n# exec-once = hyprsunset\n"), 0o644)
	m := mod(t, "hyprsunset")
	m.SetOpt("night", "3500")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	failed := ""
	for _, c := range m.Check() {
		if !c.OK {
			failed = c.Name
		}
	}
	if !strings.Contains(failed, "started with your session") {
		t.Fatalf("a commented-out exec-once counted as autostart (failed=%q)", failed)
	}
	units := filepath.Join(home, "units")
	defer desktop.SetSystemPaths(filepath.Join(home, "e"), filepath.Join(home, "k"), []string{units})()
	write(t, filepath.Join(units, "graphical-session.target.wants", "hyprsunset.service"), "")
	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("%q still fails with an enabled user unit: %s", c.Name, c.Detail)
		}
	}
	if got := read(filepath.Join(cfg, "hypr", "hyprsunset.conf")); !strings.Contains(got, "temperature = 3500") || !strings.Contains(got, "identity = true") {
		t.Errorf("hyprsunset.conf:\n%s", got)
	}
}

// ---- kvantum ----------------------------------------------------------------

func TestKvantum(t *testing.T) {
	_, cfg := sandbox(t)
	for path, body := range userFiles(cfg) {
		write(t, path, body)
	}
	kv := filepath.Join(cfg, "Kvantum", "kvantum.kvconfig")
	m := mod(t, "kvantum")
	m.SetPreset("mocha-pink")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	got := read(kv)
	if !strings.Contains(got, "theme=catppuccin-mocha-pink") || !strings.Contains(got, "KvAdapta=dolphin") || strings.Contains(got, "theme=KvAdapta") {
		t.Errorf("merge wrong:\n%s", got)
	}
	if !strings.Contains(read(kv+themed.OrigSuffix), "theme=KvAdapta") {
		t.Error("original not kept")
	}
	if err := run(t, m, true); err != nil || read(kv) != userFiles(cfg)[kv] {
		t.Fatalf("not restored: %v\n%s", err, read(kv))
	}

	// Style check: not selected anywhere => the check fails and says how to fix it.
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), "$mod = SUPER\n")
	if err := run(t, m, false); err != nil {
		t.Fatal(err)
	}
	var style *module.Check
	for _, c := range m.Check() {
		c := c
		if c.Name == "Qt uses the Kvantum style" {
			style = &c
		}
	}
	if style == nil || style.OK || !strings.Contains(style.Detail, "QT_STYLE_OVERRIDE") {
		t.Errorf("style check: %+v", style)
	}
	write(t, filepath.Join(cfg, "qt6ct", "qt6ct.conf"), "[Appearance]\nstyle=Fusion\nstyle=kvantum-dark\n")
	for _, c := range m.Check() {
		if c.Name == "Qt uses the Kvantum style" && !c.OK {
			t.Errorf("style=kvantum-dark in qt6ct.conf not recognised: %s", c.Detail)
		}
	}
}

func TestKvantumThemeMissingIsSkippedNotInstalled(t *testing.T) {
	_, cfg := sandbox(t)
	for _, a := range []string{"mauve", "pink"} {
		os.RemoveAll(filepath.Join(cfg, "Kvantum", "catppuccin-mocha-"+a))
	}
	m := mod(t, "kvantum") // lavender is still there; mauve is not
	m.SetPreset("mocha-mauve")
	if nu := notUsable(t, m); !strings.Contains(nu.Reason, "catppuccin-mocha-mauve is not installed") || !strings.Contains(nu.Reason, "catppuccin-mocha-lavender") {
		t.Errorf("reason: %q", nu.Reason)
	}
	os.RemoveAll(filepath.Join(cfg, "Kvantum"))
	d := mod(t, "kvantum").Detect()
	if d.Usable() || !strings.Contains(d.Note, "never installs") {
		t.Errorf("no theme at all must make Kvantum unusable: %+v", d)
	}
	if read(filepath.Join(cfg, "Kvantum", "arch-uwu.state")) != "<missing>" {
		t.Error("something was written")
	}
}

// ---- Qt platform theme --------------------------------------------------------

func qtCheck(m *themed.Module) *module.Check {
	for _, c := range m.Check() {
		if strings.HasPrefix(c.Name, "Qt apps load") {
			return &c
		}
	}
	return nil
}

func TestQtPlatformThemeIsChecked(t *testing.T) {
	home, cfg := sandbox(t)
	q6 := mod(t, "qt6ct")
	conf := filepath.Join(cfg, "hypr", "hyprland.conf")

	write(t, conf, "$mod = SUPER\n")
	t.Setenv("QT_QPA_PLATFORMTHEME", "")
	if c := qtCheck(q6); c == nil || c.OK || !strings.Contains(c.Detail, "env = QT_QPA_PLATFORMTHEME,qt6ct") {
		t.Fatalf("unset: %+v", c)
	}
	// Lua hint and Lua detection.
	toLua(t, cfg, "-- x\n")
	if c := qtCheck(q6); c == nil || c.OK || !strings.Contains(c.Detail, `hl.env("QT_QPA_PLATFORMTHEME", "qt6ct")`) {
		t.Fatalf("lua hint: %+v", c)
	}
	write(t, filepath.Join(cfg, "hypr", "hyprland.lua"), "-- x\n-- hl.env(\"QT_QPA_PLATFORMTHEME\", \"qt6ct\")\n")
	if c := qtCheck(q6); c.OK {
		t.Error("a commented-out hl.env counted")
	}
	write(t, filepath.Join(cfg, "hypr", "hyprland.lua"), "hl.env(\"QT_QPA_PLATFORMTHEME\", \"qt6ct\")\n")
	if c := qtCheck(q6); !c.OK {
		t.Errorf("hl.env not recognised: %+v", c)
	}
	// Other sources.
	os.Remove(filepath.Join(cfg, "hypr", "hyprland.lua"))
	write(t, conf, "$mod = SUPER\n")
	write(t, filepath.Join(cfg, "environment.d", "qt.conf"), "QT_QPA_PLATFORMTHEME=qt6ct\n")
	if c := qtCheck(q6); !c.OK {
		t.Errorf("environment.d not read: %+v", c)
	}
	os.Remove(filepath.Join(cfg, "environment.d", "qt.conf"))
	write(t, filepath.Join(home, "etc-environment"), "QT_QPA_PLATFORMTHEME=\"qt6ct\"\n")
	if c := qtCheck(q6); !c.OK {
		t.Errorf("/etc/environment not read: %+v", c)
	}
	// qt5ct module: qt6ct set and qt6ct installed => the user cannot do better, passes.
	q5 := mod(t, "qt5ct")
	if c := qtCheck(q5); !c.OK {
		t.Errorf("qt5ct with qt6ct set and both installed: %+v", c)
	}
	// ...but with qt6ct NOT installed, qt5ct apps would ignore the value.
	themed.LookPath = func(n string) (string, error) {
		if n == "qt6ct" {
			return "", os.ErrNotExist
		}
		return "/usr/bin/fake", nil
	}
	if c := qtCheck(mod(t, "qt5ct")); c.OK || !strings.Contains(c.Detail, "only reads qt5ct") {
		t.Errorf("qt5ct accepted a value it cannot read: %+v", c)
	}
}
