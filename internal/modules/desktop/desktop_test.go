package desktop_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "<missing>"
	}
	return string(b)
}

const baseConf = "$mod = SUPER\nbind = $mod, Q, killactive\nenv = QT_QPA_PLATFORMTHEME,qt6ct\nenv = QT_STYLE_OVERRIDE,kvantum\nexec-once = hypridle\nexec-once = hyprsunset\n"

// sandbox: fake HOME, fake binaries, a fake Papirus-Dark icon theme.
func sandbox(t *testing.T) (home, cfg string) {
	home = t.TempDir()
	cfg = filepath.Join(home, ".config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	ol, or, oo, os_ := themed.LookPath, themed.Run, themed.Output, themed.Sleep
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output, themed.Sleep = ol, or, oo, os_ })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }
	themed.Sleep = func(time.Duration) {}
	write(t, filepath.Join(home, ".local", "share", "icons", "Papirus-Dark", "index.theme"), "[Icon Theme]\n")
	write(t, filepath.Join(home, ".local", "share", "arch-uwu", "lockscreen.png"), "png")
	t.Cleanup(desktop.SetSystemPaths(filepath.Join(home, "etc-environment"), filepath.Join(home, "no-system-kvantum"),
		[]string{filepath.Join(home, "no-units")}))
	// The user's Hyprland config: a bind of their own, the Qt env, autostart.
	write(t, filepath.Join(cfg, "hypr", "hyprland.conf"), baseConf)
	for _, a := range []string{"lavender", "mauve", "pink"} {
		write(t, filepath.Join(cfg, "Kvantum", "catppuccin-mocha-"+a, "catppuccin-mocha-"+a+".kvconfig"), "[%General]\n")
	}
	return home, cfg
}

func userFiles(cfg string) map[string]string {
	return map[string]string{
		filepath.Join(cfg, "gtk-3.0", "gtk.css"):             "button { color: red; }\n",
		filepath.Join(cfg, "gtk-3.0", "settings.ini"):        "[Settings]\ngtk-font-name=Sans 10\n",
		filepath.Join(cfg, "gtk-4.0", "settings.ini"):        "[Settings]\ngtk-font-name=Sans 10\n",
		filepath.Join(cfg, "qt6ct", "qt6ct.conf"):            "[Appearance]\nstyle=Fusion\n",
		filepath.Join(cfg, "qt5ct", "qt5ct.conf"):            "[Appearance]\nstyle=Fusion\n",
		filepath.Join(cfg, "hypr", "hyprlock.conf"):          "background {\n    path = screenshot\n}\n",
		filepath.Join(cfg, "swaync", "style.css"):            "* { color: red; }\n",
		filepath.Join(cfg, "wlogout", "style.css"):           "button { color: red; }\n",
		filepath.Join(cfg, "nwg-dock-hyprland", "style.css"): "window { color: red; }\n",
		filepath.Join(cfg, "Kvantum", "kvantum.kvconfig"):    "[General]\ntheme=KvAdapta\n\n[Applications]\nKvAdapta=dolphin\n",
		filepath.Join(cfg, "swappy", "config"):               "[Default]\nsave_dir=$HOME/Pictures\ncustom_color=rgba(1,2,3,1)\n",
	}
}

func run(t *testing.T, m module.Module, remove bool) error {
	t.Helper()
	var plans []engine.Plan
	var skipped map[string]string
	var err error
	if remove {
		plans, err = engine.RemovePlans([]module.Module{m})
	} else {
		plans, skipped, err = engine.Plans([]module.Module{m})
	}
	if err != nil {
		return err
	}
	if len(skipped) > 0 {
		t.Fatalf("skipped: %v", skipped)
	}
	_, err = engine.Run(context.Background(), &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}, "t", plans, nil)
	return err
}

func TestEveryModulePresetAndOptionRoundTrips(t *testing.T) {
	for i, proto := range desktop.All() {
		type variant struct{ key, val string }
		variants := []variant{{}}
		for _, o := range proto.Options() {
			for _, v := range o.Values {
				variants = append(variants, variant{o.Key, v.ID})
			}
		}
		for _, withUser := range []bool{false, true} {
			for _, p := range palette.Presets {
				for _, v := range variants {
					name := proto.ID() + "/" + p.ID + "/" + v.key + "=" + v.val
					if withUser {
						name += "/user"
					}
					t.Run(name, func(t *testing.T) {
						_, cfg := sandbox(t)
						if withUser {
							for path, body := range userFiles(cfg) {
								write(t, path, body)
							}
						}
						m := desktop.All()[i]
						m.SetPreset(p.ID)
						if v.key != "" {
							m.SetOpt(v.key, v.val)
						}
						before := map[string]string{}
						for _, path := range m.Paths() {
							before[path] = read(path)
						}
						if err := run(t, m, false); err != nil {
							t.Fatal(err)
						}
						if m.IsOff() { // opt-in feature left off: nothing may exist
							if c := m.Check(); len(c) != 0 {
								t.Errorf("switched-off module reports checks: %v", c)
							}
							for path, want := range before {
								if got := read(path); got != want {
									t.Errorf("%s changed although the feature is off", path)
								}
							}
							return
						}
						for _, c := range m.Check() {
							if !c.OK {
								t.Errorf("check failed: %s (%s)", c.Name, c.Detail)
							}
						}
						if m.Preset() != p.ID {
							t.Errorf("preset %q want %q", m.Preset(), p.ID)
						}
						if again, _, err := engine.Plans([]module.Module{m}); err != nil || len(again) != 0 {
							t.Fatalf("not idempotent: %v %v", err, again)
						}
						if err := run(t, m, true); err != nil {
							t.Fatal(err)
						}
						for path, want := range before {
							if got := read(path); got != want {
								t.Errorf("%s not restored:\n%q\nwant\n%q", path, got, want)
							}
						}
					})
				}
			}
		}
	}
}

func find(id string) *themed.Module {
	for _, m := range desktop.All() {
		if m.ID() == id {
			return m
		}
	}
	return nil
}

func TestSwappyKeepsOtherKeysAndHyprlockKeepsOriginal(t *testing.T) {
	_, cfg := sandbox(t)
	for path, body := range userFiles(cfg) {
		write(t, path, body)
	}
	sw := find("swappy")
	if err := run(t, sw, false); err != nil {
		t.Fatal(err)
	}
	got := read(filepath.Join(cfg, "swappy", "config"))
	if !strings.Contains(got, "save_dir=$HOME/Pictures") || strings.Contains(got, "rgba(1,2,3,1)") {
		t.Errorf("swappy merge wrong:\n%s", got)
	}
	hl := find("hyprlock")
	hl.SetOpt("layout", "lavender")
	if err := run(t, hl, false); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(cfg, "hypr", "hyprlock.conf")
	if !strings.Contains(read(lock), "input-field") || !strings.Contains(read(lock+themed.OrigSuffix), "screenshot") {
		t.Error("hyprlock not replaced or original not kept")
	}
}

func TestMissingIconThemeIsRefusedAndMissingAppSkipped(t *testing.T) {
	_, cfg := sandbox(t)
	if err := os.RemoveAll(filepath.Join(os.Getenv("XDG_DATA_HOME"), "icons")); err != nil {
		t.Fatal(err)
	}
	g := find("gtk4")
	g.SetOpt("icons", "Papirus-Dark")
	if _, _, err := engine.Plans([]module.Module{g}); err == nil {
		t.Error("expected a refusal for a missing icon theme")
	}
	if exists := read(filepath.Join(cfg, "gtk-4.0", "arch-uwu.css")); exists != "<missing>" {
		t.Error("nothing may be written when the selection is refused")
	}
	themed.LookPath = func(string) (string, error) { return "", os.ErrNotExist }
	if _, err := find("swaync").Plan(); err == nil {
		t.Error("missing app must be NotUsable")
	}
}
