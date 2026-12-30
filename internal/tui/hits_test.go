//go:build linux

package tui

import "testing"

// Every clickable rectangle of every screen must lie inside the 80x24
// terminal, and clicking its middle must not panic.
func TestHitRectsOfEveryScreenAreInsideAndClickable(t *testing.T) {
	screens := map[string]func(a *App) Screen{
		"home":       func(a *App) Screen { return newHome() },
		"hyprland":   func(a *App) Screen { return newHypr(a) },
		"terminal":   func(a *App) Screen { return newThemes(a) },
		"apps":       func(a *App) Screen { return newAppThemes(a) },
		"desktop":    func(a *App) Screen { return newDesktopThemes(a) },
		"wallpapers": func(a *App) Screen { return newWallpapers(a) },
		"cursor":     func(a *App) Screen { return newCursorSounds(a) },
		"animations": func(a *App) Screen { return newAnim(a) },
		"femboyness": func(a *App) Screen { return newFemboy() },
		"backup":     func(a *App) Screen { return newBackupScreen(a) },
		"about":      func(a *App) Screen { return newAbout() },
	}
	for name, mk := range screens {
		a := managerApp(t)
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
			a2 := managerApp(t)
			a2.w, a2.h = canvasW, canvasH
			a2.push(mk(a2))
			a2.draw0()
			a2.handle(MouseEvent{X: (h.x0 + h.x1) / 2, Y: (h.y0 + h.y1) / 2})
		}
	}
}
