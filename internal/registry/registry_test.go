package registry

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/femboyness"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/pinkdark"
)

// fakeBinaries creates no-op executables for every program the PinkDark
// modules look for, so tests never touch the real programs or run real
// reload commands.
func fakeBinaries(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{
		"hyprland", "hyprctl", "kitty", "fish", "fastfetch", "waybar", "swaync", "swaync-client", "rofi", "cliphist", "wl-copy", "wtype", "jq", "wofi",
		"nvim", "firefox", "yazi", "opencode", "vicinae", "sddm", "zen-browser", "hyprpaper",
		"nfqws", "systemctl",
		"gtk-update-icon-cache", "kwriteconfig6", "kvantummanager", "pkill",
	} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Fake sudo: drop the -n flag and run the rest (sh -s / cat -- / pacman).
	sudo := filepath.Join(dir, "sudo")
	if err := os.WriteFile(sudo, []byte("#!/bin/sh\nshift\nexec \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("PATH", fakeBinaries(t)+":/usr/bin:/bin")

	ini := "[Profile0]\nName=test\nIsRelative=1\nPath=test.default\nDefault=1\n"
	for _, base := range []string{
		filepath.Join(home, ".config", "mozilla", "firefox"),
		filepath.Join(home, ".zen"),
	} {
		if err := os.MkdirAll(filepath.Join(base, "test.default"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, "profiles.ini"), []byte(ini), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// SDDM writes outside $HOME, so tests point its root at a temp dir.
	oldRoot := pinkdark.SDDMBaseDir
	pinkdark.SDDMBaseDir = filepath.Join(home, "root")
	t.Cleanup(func() { pinkdark.SDDMBaseDir = oldRoot })
	if err := os.MkdirAll(filepath.Join(pinkdark.SDDMBaseDir, "usr/share/sddm/themes/silent"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Zapret lives outside $HOME (in /opt/zapret).
	oldZapret := pinkdark.ZapretBaseDir
	pinkdark.ZapretBaseDir = filepath.Join(home, "root")
	t.Cleanup(func() { pinkdark.ZapretBaseDir = oldZapret })
	if err := os.MkdirAll(filepath.Join(pinkdark.ZapretBaseDir, "opt/zapret"), 0o755); err != nil {
		t.Fatal(err)
	}
	return home
}

// The whole PinkDark rice in a sandbox: every module is usable, applying all
// of them is idempotent, removes old arch-uwu leftovers, and produces the
// maximum Femboyness score.
func TestApplyAllPinkDarkIsIdempotent(t *testing.T) {
	home := sandbox(t)
	r := New()
	if len(r.All) != 21 {
		t.Fatalf("registered modules = %d, want 21", len(r.All))
	}
	if len(r.Apps) != 24 {
		t.Fatalf("applications = %d, want 24", len(r.Apps))
	}

	// Simulate old arch-uwu leftovers that must disappear on apply.
	old := []string{
		".config/fish/conf.d/arch-uwu.fish",
		".config/fastfetch/arch-uwu.jsonc",
		".config/waybar/arch-uwu.css",
		".config/kitty/arch-uwu.conf",
		".config/hypr/arch-uwu.lua",
	}
	for _, rel := range old {
		p := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# old arch-uwu file\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if before := femboyness.Compute(r.All).Total; before != 0 {
		t.Fatalf("fresh sandbox score = %d, want 0", before)
	}
	plans, skipped, err := engine.Plans(r.All)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 0 {
		t.Fatalf("unexpected skipped modules: %v", skipped)
	}
	if len(plans) != len(r.All) {
		t.Fatalf("planned modules = %d, want %d", len(plans), len(r.All))
	}
	bk := &backup.Manager{Root: filepath.Join(home, "bk")}
	if _, err := engine.Run(context.Background(), bk, "pinkdark test", plans, nil); err != nil {
		t.Fatal(err)
	}

	if after := femboyness.Compute(r.All).Total; after != femboyness.Max {
		t.Fatalf("score after apply = %d, want %d", after, femboyness.Max)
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
	for _, m := range r.All {
		th, ok := m.(module.Themed)
		if !ok || th.Preset() != pinkdark.PresetID {
			t.Errorf("%s: preset = %v", m.ID(), th)
		}
	}
	for _, rel := range old {
		if _, err := os.Stat(filepath.Join(home, rel)); err == nil {
			t.Errorf("old leftover was not removed: %s", rel)
		}
	}
}

// A module whose program is missing is skipped, never an error.
func TestMissingProgramIsSkipped(t *testing.T) {
	sandbox(t)
	// Drop all fake binaries: nothing is installed.
	t.Setenv("PATH", t.TempDir())
	r := New()
	plans, skipped, err := engine.Plans(r.All)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 0 {
		t.Fatalf("planned %d modules without programs", len(plans))
	}
	if len(skipped) != len(r.All) {
		t.Fatalf("skipped = %d, want %d", len(skipped), len(r.All))
	}
}

func TestSDDMAndOpenCLApplications(t *testing.T) {
	r := New()
	var opencl, sddm, hyprlock bool
	for _, e := range r.Apps {
		switch e.ID {
		case "sddm":
			sddm = true
			if e.Pkg != "sddm-silent-theme" || !e.AUR || len(e.Modules) != 1 || e.Modules[0].ID() != "sddm" {
				t.Errorf("unexpected sddm entry: %+v", e)
			}
			if e.Theme != "PinkDark" {
				t.Errorf("sddm theme = %q, want PinkDark", e.Theme)
			}
			for _, want := range []string{"sddm"} {
				found := false
				for _, p := range append(append([]string{}, e.NeedPkgs...), e.ExtraPkgs...) {
					if p == want {
						found = true
					}
				}
				if !found {
					t.Errorf("sddm entry is missing dependency %q", want)
				}
			}
		case "hyprlock":
			hyprlock = true
		case "opencl-nvidia":
			opencl = true
			cmd := e.CommandString()
			for _, want := range []string{"nvidia-smi", "opencl-nvidia", "ocl-icd", "sudo -n pacman"} {
				if !strings.Contains(cmd, want) {
					t.Errorf("OpenCL command is missing %q: %s", want, cmd)
				}
			}
			if e.Pkg != "ocl-icd" || len(e.NeedPkgs) != 1 || e.NeedPkgs[0] != "opencl-nvidia" {
				t.Errorf("unexpected OpenCL entry packages: %+v", e)
			}
		}
	}
	if !opencl || !sddm {
		t.Fatalf("opencl=%v sddm=%v, want both", opencl, sddm)
	}
	if hyprlock {
		t.Error("Hyprlock must not be in the Applications list")
	}
}

func TestGroupLookup(t *testing.T) {
	r := New()
	if len(r.Groups) != 4 {
		t.Fatalf("groups = %d, want 4", len(r.Groups))
	}
	if got := len(r.Group("terminal")); got != 7 {
		t.Errorf("terminal group = %d modules, want 7", got)
	}
	if got := len(r.Group("desktop")); got != 3 {
		t.Errorf("desktop group = %d modules, want 3", got)
	}
	if got := len(r.Group("apps")); got != 3 {
		t.Errorf("apps group = %d modules, want 3", got)
	}
	if r.Group("nope") != nil {
		t.Error("unknown group must be nil")
	}
	if len(r.Paths()) == 0 {
		t.Error("Paths() is empty")
	}
}
