package apps_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/apps"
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

// sandbox builds a fake HOME with a LazyVim setup, a Firefox profile and fake
// program answers. No real program is involved.
func sandbox(t *testing.T) (home, cfg string) {
	home = t.TempDir()
	cfg = filepath.Join(home, ".config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	for _, v := range []string{"BAT_THEME", "BAT_CONFIG_PATH", "BAT_CONFIG_DIR", "EZA_CONFIG_DIR"} {
		t.Setenv(v, "")
	}
	ol, or, oo, os_ := themed.LookPath, themed.Run, themed.Output, themed.Sleep
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output, themed.Sleep = ol, or, oo, os_ })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(_ context.Context, name string, _ ...string) ([]byte, error) {
		switch name {
		case "bat":
			return []byte("Catppuccin Mocha\nDracula\n"), nil
		case "cbonsai":
			return []byte("  -k, --color=LIST  4 colors"), nil
		}
		return nil, nil
	}
	themed.Sleep = func(time.Duration) {}
	write(t, filepath.Join(cfg, "nvim", "lazyvim.json"), "{}")
	ff := filepath.Join(home, ".mozilla", "firefox")
	write(t, filepath.Join(ff, "profiles.ini"), "[Install4F]\nDefault=abc.default-release\n\n[Profile0]\nName=default\nIsRelative=1\nPath=abc.default-release\n")
	if err := os.MkdirAll(filepath.Join(ff, "abc.default-release"), 0o755); err != nil {
		t.Fatal(err)
	}
	return home, cfg
}

// userFiles are pre-existing configs that must survive apply + remove.
func userFiles(home, cfg string) map[string]string {
	ff := filepath.Join(home, ".mozilla", "firefox", "abc.default-release")
	return map[string]string{
		filepath.Join(ff, "chrome", "userChrome.css"): "#nav-bar { color: red; }\n",
		filepath.Join(ff, "user.js"):                  "user_pref(\"a.b\", 1);\n",
		filepath.Join(cfg, "btop", "btop.conf"):       "#? Config\ncolor_theme = \"Nord\"\nvim_keys = true\n",
		filepath.Join(cfg, "yazi", "theme.toml"):      "[flavor]\ndark = \"dracula\"\n\n[mgr]\ncwd = { fg = \"red\" }\n",
		filepath.Join(cfg, "cava", "config"):          "[general]\nbars = 40\n\n[color]\ntheme = 'mine'\n",
		filepath.Join(cfg, "eza", "theme.yml"):        "filekinds:\n  directory: {foreground: Red}\n",
		filepath.Join(cfg, "bat", "config"):           "--style=numbers\n--theme=\"Dracula\"\n",
		filepath.Join(home, ".tmux.conf"):             "set -g mouse on\n",
		filepath.Join(cfg, "hyfetch.json"):            "{\"preset\": \"trans\", \"mode\": \"8bit\", \"distro\": \"arch\"}\n",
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

func TestEveryAppPresetAndOptionRoundTrips(t *testing.T) {
	for i, proto := range apps.All() {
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
						home, cfg := sandbox(t)
						if withUser {
							for path, body := range userFiles(home, cfg) {
								write(t, path, body)
							}
						}
						m := apps.All()[i]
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
						fresh := apps.All()[i]
						fresh.LoadOpts()
						if v.key != "" && fresh.Opt(v.key) != v.val {
							t.Errorf("option not read back: %q", fresh.Opt(v.key))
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

func TestUserSettingsSurviveWhileApplied(t *testing.T) {
	home, cfg := sandbox(t)
	for path, body := range userFiles(home, cfg) {
		write(t, path, body)
	}
	for _, m := range apps.All() {
		if err := run(t, m, false); err != nil {
			t.Fatalf("%s: %v", m.ID(), err)
		}
	}
	has := func(rel, sub string) {
		t.Helper()
		if !strings.Contains(read(filepath.Join(home, rel)), sub) {
			t.Errorf("%s lacks %q:\n%s", rel, sub, read(filepath.Join(home, rel)))
		}
	}
	has(".config/bat/config", "--style=numbers")
	has(".config/bat/config", themed.ShadowPrefix+"--theme=\"Dracula\"")
	has(".config/yazi/theme.toml", "[mgr]\ncwd = { fg = \"red\" }")
	has(".config/yazi/theme.toml", themed.ShadowPrefix+"dark = \"dracula\"")
	has(".config/cava/config", "bars = 40")
	has(".config/btop/btop.conf", "vim_keys = true")
	has(".tmux.conf", "set -g mouse on")
	has(".config/eza/theme.yml.arch-uwu-orig", "Red")
	var hy map[string]any
	if err := json.Unmarshal([]byte(read(filepath.Join(cfg, "hyfetch.json"))), &hy); err != nil {
		t.Fatal(err)
	}
	if hy["distro"] != "arch" || hy["preset"] != "arch-uwu" {
		t.Errorf("hyfetch settings lost: %v", hy)
	}
	// Removing the styling must make the checks fail again.
	tm := apps.Tmux()
	write(t, filepath.Join(home, ".tmux.conf"), "set -g mouse on\n")
	ok := true
	for _, c := range tm.Check() {
		ok = ok && c.OK
	}
	if ok || tm.Preset() != "" {
		t.Error("tmux still counts as themed after the include was deleted")
	}
}

func TestBtopKeepsWorkingAfterBtopRewritesItsConfig(t *testing.T) {
	_, cfg := sandbox(t)
	conf := filepath.Join(cfg, "btop", "btop.conf")
	write(t, conf, "color_theme = \"arch-uwu\"\nvim_keys = true\n") // our note is gone
	if err := run(t, apps.Btop(), true); err != nil {
		t.Fatal(err)
	}
	if got := read(conf); got != "color_theme = \"Default\"\nvim_keys = true\n" {
		t.Fatalf("got %q", got)
	}
}

func TestUnusableAppsAreSkippedNotFatal(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, home, cfg string)
		mk    func() *themed.Module
		want  string
	}{
		{"nvim without LazyVim", func(_ *testing.T, _, cfg string) { os.Remove(filepath.Join(cfg, "nvim", "lazyvim.json")) }, apps.Nvim, "LazyVim"},
		{"firefox without profile", func(_ *testing.T, home, _ string) { os.RemoveAll(filepath.Join(home, ".mozilla")) }, apps.Firefox, "profile"},
		{"btop running", func(*testing.T, string, string) {
			themed.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("1234\n"), nil }
		}, apps.Btop, "running"},
		{"bat without theme", func(*testing.T, string, string) {
			themed.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("Dracula"), nil }
		}, apps.Bat, "built-in"},
		{"old cbonsai", func(*testing.T, string, string) {
			themed.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("-c, --leaf"), nil }
		}, apps.Cbonsai, "--color"},
		{"pipes without fish", func(*testing.T, string, string) {
			themed.LookPath = func(n string) (string, error) {
				if n == "fish" {
					return "", exec.ErrNotFound
				}
				return n, nil
			}
		}, apps.Pipes, "fish"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home, cfg := sandbox(t)
			c.setup(t, home, cfg)
			plans, skipped, err := engine.Plans([]module.Module{c.mk(), apps.Cava()})
			if err != nil {
				t.Fatal(err)
			}
			if len(plans) != 1 || !strings.Contains(skipped[c.mk().ID()], c.want) {
				t.Fatalf("plans %d skipped %v", len(plans), skipped)
			}
		})
	}
}

func TestSyntaxRejectionRollsBack(t *testing.T) {
	sandbox(t)
	themed.Output = func(context.Context, string, ...string) ([]byte, error) {
		return []byte("lua: syntax error"), errors.New("exit status 1")
	}
	m := apps.Nvim()
	var rb *engine.RollbackError
	if err := run(t, m, false); !errors.As(err, &rb) {
		t.Fatalf("want rollback, got %v", err)
	}
	for _, p := range m.Paths() {
		if read(p) != "<missing>" {
			t.Errorf("%s left behind", p)
		}
	}
}

// Runs only where tmux is installed: the generated config must be accepted by
// the real program and its values must really take effect.
func TestRealTmuxAcceptsTheTheme(t *testing.T) {
	real, err := exec.LookPath("tmux")
	if err != nil {
		t.Skip("tmux not installed")
	}
	home, _ := sandbox(t)
	themed.Output = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	t.Setenv("TMUX_TMPDIR", t.TempDir())
	for _, p := range palette.Presets {
		for _, pos := range []string{"keep", "top", "bottom"} {
			m := apps.Tmux()
			m.SetPreset(p.ID)
			m.SetOpt("status", pos)
			if err := run(t, m, false); err != nil {
				t.Fatal(err)
			}
			// Start a private server that loads the user config like real tmux does.
			conf := filepath.Join(home, ".config", "tmux", "tmux.conf")
			out, err := exec.Command(real, "-L", "uwu-test", "-f", conf, "new-session", "-d", ";",
				"show", "-gv", "status-style", ";", "show", "-gv", "status-position", ";", "kill-server").CombinedOutput()
			if err != nil {
				t.Fatalf("%s/%s: %v %s", p.ID, pos, err, out)
			}
			if !strings.Contains(string(out), "bg=#181825") || (pos == "top" && !strings.Contains(string(out), "top")) {
				t.Fatalf("%s/%s: theme not in effect: %s", p.ID, pos, out)
			}
		}
	}
	// A broken file must be rejected by the same validation used in production.
	bad := filepath.Join(home, "bad.conf")
	write(t, bad, "nosuchcommand x\n")
	if err := apps.Tmux().S.Validate(context.Background(), bad, nil); err == nil {
		t.Fatal("real tmux accepted a broken file")
	}
}
