package hyprland

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const userConf = "monitor=,preferred,auto,1\n$mod = SUPER\nbind = $mod, Q, killactive\n"

// sandbox points the module at a temp config dir with a fake install.
func sandbox(t *testing.T, running bool) (cfg string, calls *[]string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	t.Setenv("HOME", root)
	if running {
		t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	} else {
		t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	}
	cfg = filepath.Join(root, "config", "hypr")
	os.MkdirAll(cfg, 0o755)
	os.WriteFile(filepath.Join(cfg, "hyprland.conf"), []byte(userConf), 0o644)

	oldLook, oldRun := lookPath, runCmd
	t.Cleanup(func() { lookPath, runCmd = oldLook, oldRun })
	lookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	var log []string
	runCmd = func(_ context.Context, name string, args ...string) ([]byte, error) {
		log = append(log, name+" "+strings.Join(args, " "))
		return []byte("ok"), nil
	}
	return cfg, &log
}

func TestRenderParseRoundTrip(t *testing.T) {
	for _, p := range palette.Presets {
		want := DefaultsFor(p.ID)
		want.Rounding, want.GapsOut, want.AnimSpeed, want.InactiveOpacity = 17, 33, 150, 75
		got := parseConf(string(render(want)))
		if g := got.kv["decoration:rounding"]; g != "17" {
			t.Errorf("%s rounding = %q", p.ID, g)
		}
		if g := got.kv["decoration:inactive_opacity"]; g != "0.75" {
			t.Errorf("%s inactive = %q", p.ID, g)
		}
		a, b, ok := colorsOf(got.kv["general:col.active_border"])
		pr, found := palette.ByColors(a, b)
		if !ok || !found || pr.ID != p.ID {
			t.Errorf("preset %s not recognised from its own output (got %v)", p.ID, pr.ID)
		}
	}
}

func TestApplyCheckAndRemove(t *testing.T) {
	cfg, _ := sandbox(t, false)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	m := New()

	if n := countOK(m.Check()); n != 0 {
		t.Fatalf("untouched system scored %d checks", n)
	}

	plans, skipped, err := engine.Plans([]module.Module{m})
	if err != nil || len(skipped) != 0 || len(plans) != 1 {
		t.Fatalf("plans: %v %v %d", err, skipped, len(plans))
	}
	if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
		t.Fatal(err)
	}

	checks := m.Check()
	for _, c := range checks {
		if !c.OK {
			t.Errorf("check failed after apply: %s (%s)", c.Name, c.Detail)
		}
	}
	if m.Preset() != "mocha-lavender" {
		t.Fatalf("preset = %q", m.Preset())
	}
	main, _ := os.ReadFile(filepath.Join(cfg, "hyprland.conf"))
	if !strings.HasPrefix(string(main), userConf) {
		t.Fatal("user content was modified")
	}

	// Second run is a no-op.
	if plans, _, _ := engine.Plans([]module.Module{m}); len(plans) != 0 {
		t.Fatalf("not idempotent: %d plans", len(plans))
	}

	// Restore Defaults brings back the original file byte for byte.
	rp, err := engine.RemovePlans([]module.Module{m})
	if err != nil || len(rp) != 1 {
		t.Fatalf("remove plans: %v %d", err, len(rp))
	}
	if _, err := engine.Run(context.Background(), bk, "defaults", rp, nil); err != nil {
		t.Fatal(err)
	}
	main, _ = os.ReadFile(filepath.Join(cfg, "hyprland.conf"))
	if string(main) != userConf {
		t.Fatalf("hyprland.conf not restored:\n%q", main)
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.conf")); !os.IsNotExist(err) {
		t.Fatal("generated file still exists")
	}
}

func TestDeletingStylingLowersScore(t *testing.T) {
	cfg, _ := sandbox(t, false)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	m := New()
	plans, _, _ := engine.Plans([]module.Module{m})
	engine.Run(context.Background(), bk, "t", plans, nil)
	full := countOK(m.Check())

	// The user deletes the blur block from the generated file.
	p := filepath.Join(cfg, "arch-uwu.conf")
	data, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.ReplaceAll(string(data), "enabled = true\n        size", "enabled = false\n        size")), 0o644)
	if countOK(m.Check()) >= full {
		t.Fatal("score did not drop after the styling was removed")
	}

	// And removing the source line makes every setting stop counting:
	// only "the file exists" may still pass, since that is simply true.
	os.WriteFile(filepath.Join(cfg, "hyprland.conf"), []byte(userConf), 0o644)
	for _, c := range m.Check() {
		if c.OK && c.Name != "generated config present" {
			t.Errorf("%q still passes although Hyprland would never load the file", c.Name)
		}
	}
	if m.Preset() != "" {
		t.Fatal("preset reported for an unsourced config")
	}
}

func TestRejectedConfigIsRolledBack(t *testing.T) {
	cfg, _ := sandbox(t, true)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	// Hyprland "rejects" the generated file.
	runCmd = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "configerrors" {
			return []byte("Config error in file " + cfg + "/arch-uwu.conf at line 3: bad value\n"), nil
		}
		return []byte("ok"), nil
	}
	m := New()
	plans, _, _ := engine.Plans([]module.Module{m})
	_, err := engine.Run(context.Background(), bk, "t", plans, nil)
	var rb *engine.RollbackError
	if !errors.As(err, &rb) {
		t.Fatalf("want RollbackError, got %v", err)
	}
	main, _ := os.ReadFile(filepath.Join(cfg, "hyprland.conf"))
	if string(main) != userConf {
		t.Fatal("hyprland.conf not rolled back")
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.conf")); !os.IsNotExist(err) {
		t.Fatal("generated file not rolled back")
	}
}

func TestErrorsInUsersOwnConfigDoNotRollBack(t *testing.T) {
	cfg, _ := sandbox(t, true)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	runCmd = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "configerrors" {
			return []byte("Config error in file " + cfg + "/hyprland.conf at line 9: user typo\n"), nil
		}
		return []byte("ok"), nil
	}
	m := New()
	plans, _, _ := engine.Plans([]module.Module{m})
	if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
		t.Fatalf("user's own error caused a rollback: %v", err)
	}
}

func TestSkippedWhenNotInstalledOrNoConfig(t *testing.T) {
	sandbox(t, false)
	lookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	_, skipped, err := engine.Plans([]module.Module{New()})
	if err != nil || skipped["hyprland"] == "" {
		t.Fatalf("not skipped: %v %v", err, skipped)
	}

	cfg, _ := sandbox(t, false)
	os.Remove(filepath.Join(cfg, "hyprland.conf"))
	_, skipped, _ = engine.Plans([]module.Module{New()})
	if !strings.Contains(skipped["hyprland"], "start Hyprland once") {
		t.Fatalf("unexpected reason: %q", skipped["hyprland"])
	}
}

func TestPreviewUsesKeywordsAndWritesNothing(t *testing.T) {
	cfg, calls := sandbox(t, true)
	m := New()
	if err := m.Preview(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range *calls {
		if !strings.Contains(c, "--version") { // Detect() asks the compositor for its version
			got = append(got, c)
		}
	}
	if len(got) != 1 || !strings.Contains(got[0], "keyword general:border_size 2") ||
		!strings.Contains(got[0], "keyword animation windows") {
		t.Fatalf("unexpected hyprctl calls: %v", *calls)
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.conf")); !os.IsNotExist(err) {
		t.Fatal("preview wrote a file")
	}
}

func countOK(cs []module.Check) int {
	n := 0
	for _, c := range cs {
		if c.OK {
			n++
		}
	}
	return n
}
