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

func managerApp(t *testing.T) *App {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("PATH", "")
	os.MkdirAll(home, 0o755)
	return &App{preset: palette.Default(), reg: registry.New(), bk: &backup.Manager{Root: filepath.Join(home, "bk")}, installed: map[string]bool{}, home: home}
}

// walkFits drives a screen through Down/Right/Left presses and checks the 80x24 canvas.
func walkFits(t *testing.T, a *App, name string, s Screen, steps int) {
	t.Helper()
	for i := 0; i < steps; i++ {
		lines := s.View(a)
		if len(lines) > canvasH {
			t.Fatalf("%s step %d: %d lines > %d", name, i, len(lines), canvasH)
		}
		for j, l := range lines {
			if w := visibleWidth(l); w > canvasW {
				t.Fatalf("%s step %d line %d: width %d", name, i, j, w)
			}
		}
		s.Update(a, KeyEvent{Key: KeyDown})
		if i%3 == 0 {
			s.Update(a, KeyEvent{Key: KeyRight})
		}
	}
}

func TestAnimationScreenFits(t *testing.T) {
	a := managerApp(t)
	walkFits(t, a, "animations", newAnim(a), 40)
}

func TestWallpaperAndCursorSoundScreensFit(t *testing.T) {
	a := managerApp(t)
	walkFits(t, a, "wallpapers", newWallpapers(a), 40)
	walkFits(t, a, "cursor+sounds", newCursorSounds(a), 60)
}

func TestSDDMRowsAndLoginScreenFit(t *testing.T) {
	a := managerApp(t)
	walkFits(t, a, "cursor+sounds+login", newCursorSounds(a), 80)
	rs := sddmRows(a, a.reg.SDDM)
	if len(rs) == 0 || !rs[0].head {
		t.Fatal("the login section must start with an info line")
	}
	for _, r := range rs[1:] { // no dead rows: every selectable row does something
		if r.act == nil && r.adj == nil {
			t.Fatalf("row %q does nothing", r.label)
		}
	}
}

func TestBackupScreenFileModeFits(t *testing.T) {
	a := managerApp(t)
	p := filepath.Join(a.home, "f.conf")
	os.WriteFile(p, []byte("x"), 0o644)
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
	a := managerApp(t)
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
