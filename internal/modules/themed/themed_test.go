package themed_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/fastfetch"
	"github.com/arch-uwu/arch-uwu/internal/modules/fish"
	"github.com/arch-uwu/arch-uwu/internal/modules/kitty"
	"github.com/arch-uwu/arch-uwu/internal/modules/rofi"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/modules/waybar"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

var makers = map[string]func() *themed.Module{
	"kitty": kitty.New, "fish": fish.New, "fastfetch": fastfetch.New, "waybar": waybar.New, "rofi": rofi.New,
}

func sandbox(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	old, oldRun, oldOut, oldSleep := themed.LookPath, themed.Run, themed.Output, themed.Sleep
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output, themed.Sleep = old, oldRun, oldOut, oldSleep })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }
	themed.Sleep = func(time.Duration) {}
}

func snapshotFiles(paths []string) map[string]string {
	out := map[string]string{}
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			out[p] = string(b)
		} else {
			out[p] = "<missing>"
		}
	}
	return out
}

func TestApplyCheckRemoveForEveryModuleAndPreset(t *testing.T) {
	for name, mk := range makers {
		for _, withUserMain := range []bool{false, true} {
			for _, p := range palette.Presets {
				t.Run(name+"/"+p.ID, func(t *testing.T) {
					sandbox(t)
					m := mk()
					m.SetPreset(p.ID)
					if withUserMain && m.S.Main != "" {
						os.MkdirAll(filepath.Dir(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), m.S.Dir, m.S.Main)), 0o755)
						os.WriteFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), m.S.Dir, m.S.Main), []byte("USER { keep: me }\n"), 0o644)
					}
					before := snapshotFiles(m.Paths())
					bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
					ctx := context.Background()

					for _, c := range m.Check() {
						if c.OK {
							t.Fatalf("untouched system passes %q", c.Name)
						}
					}
					plans, skipped, err := engine.Plans([]module.Module{m})
					if err != nil || len(skipped) != 0 || len(plans) != 1 {
						t.Fatalf("plans %v %v %d", err, skipped, len(plans))
					}
					if _, err := engine.Run(ctx, bk, "t", plans, nil); err != nil {
						t.Fatal(err)
					}
					for _, c := range m.Check() {
						if !c.OK {
							t.Errorf("check failed after apply: %s (%s)", c.Name, c.Detail)
						}
					}
					if m.Preset() != p.ID {
						t.Fatalf("preset %q want %q", m.Preset(), p.ID)
					}
					if again, _, _ := engine.Plans([]module.Module{m}); len(again) != 0 {
						t.Fatal("second plan not empty (not idempotent)")
					}
					if withUserMain && m.S.Main != "" {
						b, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), m.S.Dir, m.S.Main))
						if !strings.Contains(string(b), "USER { keep: me }") {
							t.Fatal("user content lost")
						}
					}
					rp, err := engine.RemovePlans([]module.Module{m})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := engine.Run(ctx, bk, "rm", rp, nil); err != nil {
						t.Fatal(err)
					}
					after := snapshotFiles(m.Paths())
					for k, v := range before {
						if after[k] != v {
							t.Errorf("%s not restored: %q -> %q", k, v, after[k])
						}
					}
				})
			}
		}
	}
}

func TestSwitchingPresetReplansAndDeletingStylingLowersScore(t *testing.T) {
	sandbox(t)
	m := kitty.New()
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, _, _ := engine.Plans([]module.Module{m})
	engine.Run(context.Background(), bk, "t", plans, nil)
	m.SetPreset("mocha-pink")
	if p, _, _ := engine.Plans([]module.Module{m}); len(p) != 1 {
		t.Fatal("changing the preset produced no plan")
	}
	m.SetPreset("mocha-lavender")
	// The user edits our file: it no longer matches any preset.
	f := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "kitty", "arch-uwu.conf")
	b, _ := os.ReadFile(f)
	os.WriteFile(f, []byte(string(b)+"background_opacity 0.1\n"), 0o644)
	for _, c := range m.Check() {
		if c.Name == "theme matches a preset" && c.OK {
			t.Fatal("tampered theme still counts")
		}
	}
}

func TestMissingAppIsSkipped(t *testing.T) {
	sandbox(t)
	themed.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	for name, mk := range makers {
		_, err := mk().Plan()
		var nu *module.NotUsableError
		if !errors.As(err, &nu) {
			t.Errorf("%s: want NotUsableError, got %v", name, err)
		}
	}
}

func TestWaybarImportIsFirstInCSS(t *testing.T) {
	sandbox(t)
	m := waybar.New()
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "waybar")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "style.css"), []byte("window { color: red; }\n"), 0o644)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, _, _ := engine.Plans([]module.Module{m})
	if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "style.css"))
	if !strings.HasPrefix(string(b), "/* >>> arch-uwu:waybar >>> */\n@import") {
		t.Fatalf("import not at top:\n%s", b)
	}
}

func TestFailedSyntaxCheckRollsBack(t *testing.T) {
	sandbox(t)
	themed.Run = func(_ context.Context, name string, _ ...string) error {
		if name == "fish" {
			return errors.New("syntax error")
		}
		return nil
	}
	m := fish.New()
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, _, _ := engine.Plans([]module.Module{m})
	_, err := engine.Run(context.Background(), bk, "t", plans, nil)
	var rb *engine.RollbackError
	if !errors.As(err, &rb) {
		t.Fatalf("want RollbackError, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "fish", "conf.d", "arch-uwu.fish")); !os.IsNotExist(err) {
		t.Fatal("rejected file was left on disk")
	}
}

func TestFastfetchConfigIsValidJSON(t *testing.T) {
	sandbox(t)
	m := fastfetch.New()
	for _, p := range palette.Presets {
		m.SetPreset(p.ID)
		bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
		plans, _, _ := engine.Plans([]module.Module{m})
		if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
			t.Fatalf("%s: %v", p.ID, err)
		}
	}
}

func apply(t *testing.T, m *themed.Module) error {
	t.Helper()
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, _, err := engine.Plans([]module.Module{m})
	if err != nil {
		return err
	}
	_, err = engine.Run(context.Background(), bk, "t", plans, nil)
	return err
}

func remove(t *testing.T, m *themed.Module) {
	t.Helper()
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	rp, err := engine.RemovePlans([]module.Module{m})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Run(context.Background(), bk, "rm", rp, nil); err != nil {
		t.Fatal(err)
	}
}

// Every value of every option must apply, verify, be read back from disk,
// be idempotent and be removable with the bytes restored exactly.
func TestEveryOptionValueRoundTrips(t *testing.T) {
	for name, mk := range makers {
		for _, opt := range mk().Options() {
			for _, v := range opt.Values {
				t.Run(name+"/"+opt.Key+"="+v.ID, func(t *testing.T) {
					sandbox(t)
					m := mk()
					m.SetOpt(opt.Key, v.ID)
					if m.Opt(opt.Key) != v.ID {
						t.Fatalf("SetOpt did not stick")
					}
					before := snapshotFiles(m.Paths())
					if name == "kitty" && opt.Key == "font" && v.ID != "keep" {
						t.Skip("needs fontconfig; covered in the kitty package")
					}
					if err := apply(t, m); err != nil {
						t.Fatal(err)
					}
					for _, c := range m.Check() {
						if !c.OK {
							t.Errorf("check %q failed: %s", c.Name, c.Detail)
						}
					}
					// A fresh module must read the selection back from disk.
					fresh := mk()
					fresh.LoadOpts()
					if fresh.Opt(opt.Key) != v.ID {
						t.Fatalf("LoadOpts read %q want %q", fresh.Opt(opt.Key), v.ID)
					}
					if fresh.Preset() == "" {
						t.Fatal("preset not detected after options were applied")
					}
					if again, _, _ := engine.Plans([]module.Module{m}); len(again) != 0 {
						t.Fatalf("second plan not empty: %v", again)
					}
					remove(t, m)
					for k, v := range before {
						if got := snapshotFiles([]string{k})[k]; got != v {
							t.Errorf("%s not restored", k)
						}
					}
				})
			}
		}
	}
}

func TestChangingAnOptionReplansAndFailsTheOptionCheck(t *testing.T) {
	sandbox(t)
	m := fastfetch.New()
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	m.SetOpt("cat", "loaf")
	if p, _, _ := engine.Plans([]module.Module{m}); len(p) == 0 {
		t.Fatal("changing the cat produced no plan")
	}
	failed := false
	for _, c := range m.Check() {
		if c.Name == "applied options match the selection" && !c.OK {
			failed = true
		}
	}
	if !failed {
		t.Fatal("selection differs from disk but no check failed")
	}
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	logo, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "fastfetch", "arch-uwu-logo.txt"))
	if !strings.Contains(string(logo), "( -.- )") {
		t.Fatalf("loaf cat not written:\n%s", logo)
	}
	for _, l := range strings.Split(strings.TrimSpace(string(logo)), "\n") {
		if !strings.HasPrefix(l, "$1") {
			t.Fatalf("logo line without color prefix: %q", l)
		}
	}
}

func TestFastfetchCatsAreDistinct(t *testing.T) {
	sandbox(t)
	m := fastfetch.New()
	seen := map[string]string{}
	for _, v := range m.Options()[0].Values {
		m.SetOpt("cat", v.ID)
		if err := apply(t, m); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "fastfetch", "arch-uwu-logo.txt"))
		if prev, dup := seen[string(b)]; dup {
			t.Fatalf("%s and %s have the same logo", v.ID, prev)
		}
		seen[string(b)] = v.ID
	}
	if len(seen) < 5 {
		t.Fatalf("only %d cats", len(seen))
	}
}

func TestRejectedByAppRollsBack(t *testing.T) {
	cases := []struct {
		name string
		mk   func() *themed.Module
		out  string
		ok   bool
	}{
		{"kitty rejects a line", kitty.New, "Ignoring invalid config line: x", false},
		{"kitty fine", kitty.New, "kitty 0.40\nbackground #1e1e2e", true},
		{"rofi parse error", rofi.New, "Failed to parse theme: line 3", false},
		// the dumped default theme contains an `error-message` widget: not an error
		{"rofi dump mentions error-message", rofi.New, "error-message {\n  expand: false;\n}", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sandbox(t)
			themed.Output = func(context.Context, string, ...string) ([]byte, error) {
				return []byte(c.out), errors.New("exit status 1")
			}
			m := c.mk()
			err := apply(t, m)
			var rb *engine.RollbackError
			if c.ok && err != nil {
				t.Fatalf("false positive: %v", err)
			}
			if !c.ok {
				if !errors.As(err, &rb) {
					t.Fatalf("want rollback, got %v", err)
				}
				for _, p := range m.Paths() {
					if _, e := os.Stat(p); e == nil {
						t.Fatalf("%s left on disk after rollback", p)
					}
				}
			}
		})
	}
}

func TestFastfetchRejectionRollsBack(t *testing.T) {
	sandbox(t)
	themed.Output = func(_ context.Context, name string, _ ...string) ([]byte, error) {
		return []byte("Error: unknown module 'foo'"), errors.New("exit status 1")
	}
	var rb *engine.RollbackError
	if err := apply(t, fastfetch.New()); !errors.As(err, &rb) {
		t.Fatalf("want rollback, got %v", err)
	}
}

func TestWaybarDyingAfterReloadRollsBack(t *testing.T) {
	for _, running := range []bool{true, false} {
		t.Run(fmt.Sprint("wasRunning=", running), func(t *testing.T) {
			sandbox(t)
			calls := 0
			themed.Run = func(_ context.Context, name string, args ...string) error {
				if name == "pgrep" {
					calls++
					if calls == 1 {
						if running {
							return nil
						}
						return errors.New("none")
					}
					return errors.New("gone") // after reload it is dead
				}
				return nil
			}
			err := apply(t, waybar.New())
			var rb *engine.RollbackError
			if running && !errors.As(err, &rb) {
				t.Fatalf("waybar died after reload but apply succeeded: %v", err)
			}
			if !running && err != nil {
				t.Fatalf("waybar was not running, apply must not fail: %v", err)
			}
		})
	}
}

func wbDir() string { return filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "waybar") }

func TestWaybarLayoutTakeoverKeepsAndRestoresUserConfig(t *testing.T) {
	sandbox(t)
	os.MkdirAll(wbDir(), 0o755)
	user := "// my own bar\n{ \"layer\": \"top\", \"modules-left\": [\"clock\"] }\n"
	cfg := filepath.Join(wbDir(), "config")
	os.WriteFile(cfg, []byte(user), 0o644)
	m := waybar.New()

	// default layout "keep": the user's config must not be in the plan at all
	plans, _, _ := engine.Plans([]module.Module{m})
	for _, p := range plans {
		for _, c := range p.Changes {
			if b := filepath.Base(c.Path); b == "config" || strings.HasPrefix(b, "config.") {
				t.Fatalf("layout keep touches %s", c.Path)
			}
		}
	}

	m.SetOpt("layout", "floating")
	plans, _, _ = engine.Plans([]module.Module{m})
	var replaces bool
	for _, p := range plans {
		for _, c := range p.Changes {
			if c.Path == cfg && strings.Contains(c.Desc, "REPLACES") {
				replaces = true
			}
		}
	}
	if !replaces {
		t.Fatal("confirmation list does not say that the user's config is replaced")
	}
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cfg + themed.OrigSuffix); string(b) != user {
		t.Fatalf("original not kept: %q", b)
	}
	got, _ := os.ReadFile(cfg)
	if !strings.Contains(string(got), `"margin-top": 8`) || !strings.Contains(string(got), "managed by arch-uwu") {
		t.Fatalf("floating config wrong:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(wbDir(), "config.jsonc")); err == nil {
		t.Fatal("created a second config next to the user's one")
	}
	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("check %q failed", c.Name)
		}
	}

	// switching back to "keep" puts the user's file back byte for byte
	m.SetOpt("layout", "keep")
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cfg); string(b) != user {
		t.Fatalf("user config not restored: %q", b)
	}
	if _, err := os.Stat(cfg + themed.OrigSuffix); err == nil {
		t.Fatal("kept copy not cleaned up")
	}

	// Restore Defaults from an applied layout restores it too
	m.SetOpt("layout", "top")
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	remove(t, m)
	if b, _ := os.ReadFile(cfg); string(b) != user {
		t.Fatalf("Remove did not restore user config: %q", b)
	}
	if _, err := os.Stat(filepath.Join(wbDir(), "arch-uwu.css")); err == nil {
		t.Fatal("css left behind")
	}
}

func TestWaybarLayoutWithoutUserConfigCreatesAndRemovesIt(t *testing.T) {
	sandbox(t)
	m := waybar.New()
	m.SetOpt("layout", "minimal")
	before := snapshotFiles(m.Paths())
	if err := apply(t, m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wbDir(), "config.jsonc")); err != nil {
		t.Fatal("config.jsonc not created")
	}
	remove(t, m)
	for k, v := range before {
		if got := snapshotFiles([]string{k})[k]; got != v {
			t.Errorf("%s not restored", k)
		}
	}
}

func TestWaybarRefusesAmbiguousConfig(t *testing.T) {
	sandbox(t)
	os.MkdirAll(wbDir(), 0o755)
	os.WriteFile(filepath.Join(wbDir(), "config"), []byte("{}"), 0o644)
	os.WriteFile(filepath.Join(wbDir(), "config.jsonc"), []byte("{}"), 0o644)
	m := waybar.New()
	m.SetOpt("layout", "top")
	if _, err := m.Plan(); err == nil || !strings.Contains(err.Error(), "keep only one") {
		t.Fatalf("want an ambiguity error, got %v", err)
	}
}
