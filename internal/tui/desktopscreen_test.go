//go:build linux

package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/palette"
	"github.com/arch-uwu/arch-uwu/internal/registry"
)

// Menu 04 now lists 14 modules with options; the screen must still fit the
// canvas at every scroll position.
func TestDesktopScreenFitsWithAllModules(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("PATH", "")
	os.MkdirAll(home, 0o755)
	a := &App{preset: palette.Default(), reg: registry.New(), bk: &backup.Manager{Root: filepath.Join(home, "bk")}, installed: map[string]bool{}}
	for name, s := range map[string]*themesScreen{"terminal": newThemes(a), "apps": newAppThemes(a), "desktop": newDesktopThemes(a)} {
		checkScreenFits(t, a, name, s)
	}
}

func checkScreenFits(t *testing.T, a *App, name string, s *themesScreen) {
	for i := 0; i < len(s.layout(a))+2; i++ {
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
	}
}
