package kitty

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
)

func sandbox(t *testing.T, families []string, famErr error) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	a, b, c, d := themed.LookPath, themed.Run, themed.Output, themed.Sleep
	f := installedFamilies
	t.Cleanup(func() { themed.LookPath, themed.Run, themed.Output, themed.Sleep, installedFamilies = a, b, c, d, f })
	themed.LookPath = func(string) (string, error) { return "/usr/bin/fake", nil }
	themed.Run = func(context.Context, string, ...string) error { return nil }
	themed.Output = func(context.Context, string, ...string) ([]byte, error) { return nil, nil }
	themed.Sleep = func(time.Duration) {}
	installedFamilies = func(context.Context) ([]string, error) { return families, famErr }
}

func run(t *testing.T, m *themed.Module) error {
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, _, err := engine.Plans([]module.Module{m})
	if err != nil {
		return err
	}
	_, err = engine.Run(context.Background(), bk, "t", plans, nil)
	return err
}

func conf(t *testing.T) string {
	b, err := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "kitty", "arch-uwu.conf"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInstalledFontIsWritten(t *testing.T) {
	sandbox(t, []string{"Noto Sans", "FiraCode Nerd Font", "FiraCode NF"}, nil)
	m := New()
	m.SetOpt("font", "FiraCode Nerd Font")
	m.SetOpt("size", "13")
	m.SetOpt("opacity", "0.80")
	if err := run(t, m); err != nil {
		t.Fatal(err)
	}
	c := conf(t)
	for _, want := range []string{"font_family FiraCode Nerd Font\n", "font_size 13.0\n", "background_opacity 0.80\n"} {
		if !strings.Contains(c, want) {
			t.Errorf("missing %q in:\n%s", want, c)
		}
	}
}

func TestMissingFontIsRefusedAndNothingIsWritten(t *testing.T) {
	sandbox(t, []string{"Noto Sans"}, nil)
	m := New()
	m.SetOpt("font", "Hack Nerd Font")
	err := run(t, m)
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("want a 'not installed' error, got %v", err)
	}
	if _, e := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "kitty", "arch-uwu.conf")); e == nil {
		t.Fatal("file written although the font is missing")
	}
}

func TestUnverifiableFontIsRefused(t *testing.T) {
	sandbox(t, nil, errors.New("fc-list: not found"))
	m := New()
	m.SetOpt("font", "Hack Nerd Font")
	if _, err := m.Plan(); err == nil {
		t.Fatal("font accepted although it could not be verified")
	}
	// "keep mine" never needs fontconfig
	m.SetOpt("font", "keep")
	if _, err := m.Plan(); err != nil {
		t.Fatal(err)
	}
}

func TestKeepFontWritesNoFontLines(t *testing.T) {
	sandbox(t, nil, nil)
	if err := run(t, New()); err != nil {
		t.Fatal(err)
	}
	c := conf(t)
	if strings.Contains(c, "font_family") || strings.Contains(c, "font_size") {
		t.Fatalf("font lines written although the user keeps their own:\n%s", c)
	}
}
