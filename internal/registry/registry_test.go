package registry

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/femboyness"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Every themed module that can run in the sandbox must report the SAME
// preset after SetPreset + one apply, for every preset. Modules that cannot be
// made usable generically are listed in the log, never silently dropped.
func TestSetPresetReachesEveryUsableModule(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	ol, or, oo := themed.LookPath, themed.Run, themed.Output
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output = ol, or, oo })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }

	r := New()
	// give every module the config directory it looks for
	for _, m := range r.All {
		if d := m.Detect().ConfigDir; d != "" {
			os.MkdirAll(d, 0o755)
		}
	}
	var usable []module.Module
	for _, m := range r.All {
		if _, ok := m.(module.Themed); !ok {
			continue
		}
		if u, ok := m.(interface{ UsesPalette() bool }); ok && !u.UsesPalette() {
			continue
		}
		if o, ok := m.(interface{ IsOff() bool }); ok && o.IsOff() {
			continue // opt-in modules are off by default and report no preset
		}
		if m.Detect().Usable() {
			usable = append(usable, m)
		} else {
			t.Logf("not exercised in the sandbox (not usable here): %s", m.ID())
		}
	}
	if len(usable) < 8 {
		t.Fatalf("only %d themed modules usable in the sandbox; the test would prove little", len(usable))
	}
	bk := &backup.Manager{Root: filepath.Join(home, "bk")}
	for _, p := range palette.Presets {
		r.SetPreset(p.ID)
		plans, skipped, err := engine.Plans(usable)
		if err != nil {
			t.Fatal(p.ID, err)
		}
		if _, err := engine.Run(context.Background(), bk, "preset "+p.ID, plans, nil); err != nil {
			t.Fatal(p.ID, err)
		}
		for _, m := range usable {
			if why, ok := skipped[m.ID()]; ok {
				t.Logf("preset %s: %s skipped by its own check: %s", p.ID, m.ID(), why)
				continue
			}
			if got := m.(module.Themed).Preset(); got != p.ID {
				t.Errorf("preset %s: module %s reports %q", p.ID, m.ID(), got)
			}
		}
	}
}

// The whole rice in a sandbox: apply everything that can run, a second plan
// must be empty (idempotent), the score must go up, and Restore Defaults must
// bring the score back down. Fake binaries only: this proves the wiring, not
// that any real program accepts the files.
func TestWholeRiceApplyIdempotentAndRemovable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	ol, or, oo := themed.LookPath, themed.Run, themed.Output
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output = ol, or, oo })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }

	r := New()
	for _, m := range r.All {
		if d := m.Detect().ConfigDir; d != "" {
			os.MkdirAll(d, 0o755)
		}
	}
	before := femboyness.Compute(r.All).Total
	bk := &backup.Manager{Root: filepath.Join(home, "bk")}

	plans, _, err := engine.Plans(r.All)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) == 0 {
		t.Fatal("nothing to apply in the sandbox")
	}
	if _, err := engine.Run(context.Background(), bk, "whole rice", plans, nil); err != nil {
		t.Fatal(err)
	}
	after := femboyness.Compute(r.All).Total
	if after <= before {
		t.Errorf("score did not rise: %d -> %d", before, after)
	}
	again, _, err := engine.Plans(r.All)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range again {
		for _, c := range p.Changes {
			t.Errorf("not idempotent: %s still wants to change %s (%s)", p.Module.ID(), c.Path, c.Desc)
		}
	}
	rm, err := engine.RemovePlans(r.All)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Run(context.Background(), bk, "defaults", rm, nil); err != nil {
		t.Fatal(err)
	}
	if end := femboyness.Compute(r.All).Total; end >= after {
		t.Errorf("Restore Defaults did not lower the score: %d -> %d", after, end)
	}
}
