//go:build linux

package tui

import (
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// The About screen is drawn on the fixed 80x24 canvas: it must neither be
// taller nor wider, otherwise the bottom lines are cut off.
func TestAboutFitsTheCanvas(t *testing.T) {
	a := &App{preset: palette.Default()}
	lines := newAbout().View(a)
	if len(lines) > canvasH {
		t.Errorf("About has %d lines, canvas has %d", len(lines), canvasH)
	}
	for i, l := range lines {
		if w := visibleWidth(l); w > canvasW {
			t.Errorf("About line %d is %d wide, canvas is %d", i, w, canvasW)
		}
	}
}
