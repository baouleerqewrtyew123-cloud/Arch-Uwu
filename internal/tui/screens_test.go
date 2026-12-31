//go:build linux

package tui

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
	"github.com/arch-uwu/arch-uwu/internal/registry"
)

func testApp(t *testing.T) *App {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("PATH", "")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	a := &App{
		preset: palette.Default(),
		reg:    registry.New(),
		bk:     &backup.Manager{Root: filepath.Join(home, "bk")},
		home:   home,
	}
	a.Refresh()
	return a
}

// walkFits drives a screen through key presses and checks the 80x24 canvas.
func walkFits(t *testing.T, a *App, name string, s Screen, steps int) {
	t.Helper()
	for i := 0; i < steps; i++ {
		lines := s.View(a)
		if len(lines) > canvasH {
			t.Fatalf("%s step %d: %d lines > %d", name, i, len(lines), canvasH)
		}
		for j, l := range lines {
			if w := visibleWidth(l); w > canvasW {
				t.Fatalf("%s step %d line %d: width %d > %d", name, i, j, w, canvasW)
			}
		}
		s.Update(a, KeyEvent{Key: KeyDown})
	}
}

func TestEveryScreenFitsTheCanvas(t *testing.T) {
	a := testApp(t)
	walkFits(t, a, "home", newHome(), 12)
	walkFits(t, a, "applications", newAppsScreen(a), 14)
	for _, g := range a.reg.Groups {
		walkFits(t, a, "themes/"+g.ID, newThemes(a, g), 10)
	}
	walkFits(t, a, "femboyness", newFemboy(), 10)
	walkFits(t, a, "about", newAbout(), 3)
	walkFits(t, a, "backup", newBackupScreen(a), 5)
}

func TestEveryScreenMatchesTheMenu(t *testing.T) {
	h := newHome()
	items := h.items()
	// Applications + 4 config groups + Femboyness + Backup + Apply Full + About + Exit
	if len(items) != 10 {
		t.Fatalf("home menu items = %d, want 10", len(items))
	}
	if items[0].label != "Applications" {
		t.Errorf("first menu item = %q, want Applications", items[0].label)
	}
	for i, it := range items {
		if it.act == nil {
			t.Errorf("menu item %d (%q) has no action", i, it.label)
		}
	}
}

// Every clickable rectangle of every screen must lie inside the 80x24
// terminal, and clicking its middle must not panic.
func TestHitRectsOfEveryScreenAreInsideAndClickable(t *testing.T) {
	a := testApp(t)
	type mk func(a *App) Screen
	screens := map[string]mk{
		"home":         func(a *App) Screen { return newHome() },
		"applications": func(a *App) Screen { return newAppsScreen(a) },
		"femboyness":   func(a *App) Screen { return newFemboy() },
		"backup":       func(a *App) Screen { return newBackupScreen(a) },
		"about":        func(a *App) Screen { return newAbout() },
	}
	for _, g := range a.reg.Groups {
		g := g
		screens["themes/"+g.ID] = func(a *App) Screen { return newThemes(a, g) }
	}
	for name, mk := range screens {
		a := testApp(t)
		a.w, a.h = canvasW, canvasH
		s := mk(a)
		a.push(s)
		a.hits = a.hits[:0]
		a.top().View(a)
		if len(a.hits) == 0 && name != "about" && name != "femboyness" {
			t.Errorf("%s: no clickable areas registered", name)
		}
		hits := append([]hit(nil), a.hits...)
		for i, h := range hits {
			if h.x0 < 0 || h.y0 < 0 || h.x1 > a.w || h.y1 > a.h || h.x1 <= h.x0 || h.y1 <= h.y0 {
				t.Errorf("%s hit %d outside the %dx%d terminal: %+v", name, i, a.w, a.h, h)
			}
		}
		for _, h := range hits {
			a2 := testApp(t)
			a2.w, a2.h = canvasW, canvasH
			a2.push(mk(a2))
			a2.draw0()
			a2.handle(MouseEvent{X: (h.x0 + h.x1) / 2, Y: (h.y0 + h.y1) / 2})
		}
	}
}

func TestBackupScreenFileModeFits(t *testing.T) {
	a := testApp(t)
	p := filepath.Join(a.home, "f.conf")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.bk.Snapshot("named", []string{p, p + ".2"}); err != nil {
		t.Fatal(err)
	}
	s := newBackupScreen(a)
	s.Update(a, KeyEvent{Key: KeyRune, Rune: 'f'})
	if !s.fileMode {
		t.Fatal("f must enter single-file mode")
	}
	walkFits(t, a, "backup file mode", s, 6)
	s.Update(a, KeyEvent{Key: KeyEsc})
	if s.fileMode {
		t.Fatal("Esc must leave single-file mode")
	}
}

func TestElevationIsAskedOnceBeforeRootPlansOnly(t *testing.T) {
	a := testApp(t)
	calls := 0
	old := elevateFn
	elevateFn = func(io.Reader, io.Writer, io.Writer) error {
		calls++
		return errors.New("sudo: 3 incorrect password attempts")
	}
	defer func() { elevateFn = old }()
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	a.out = null

	// a plan without root files never touches the terminal
	a.runPlanSet("t", "t", false, []engine.Plan{{Changes: []module.Change{{Path: filepath.Join(a.home, "x"), Content: []byte("x")}}}}, nil)
	if calls != 0 {
		t.Fatal("sudo asked for a user-only plan")
	}
	// a failed password stops BEFORE anything is written
	target := filepath.Join(a.home, "etc-fake")
	a.runPlanSet("t", "t", false, []engine.Plan{{Changes: []module.Change{{Path: target, Content: []byte("x"), Root: true}}}}, nil)
	if calls != 1 {
		t.Fatalf("sudo asked %d times, want 1", calls)
	}
	if _, err := os.Stat(target); err == nil {
		t.Fatal("something was written although authentication failed")
	}
	if a.modal == nil || a.modal.Title != "Nothing was changed" {
		t.Fatalf("modal %+v", a.modal)
	}
}
