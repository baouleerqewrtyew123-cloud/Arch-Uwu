// Package palette holds the PinkDark colors and the single PinkDark preset.
//
// PinkDark is the user's own dark pink/purple theme: base #1b1320, pink
// accent #ff8ad8, purple accent #c792ea. Every module's config files are
// embedded verbatim in package pinkdark; this package only supplies the
// colors for the TUI itself and the preset name stored in checks.
package palette

import (
	"fmt"
	"strings"
)

// RGB is a 24-bit color.
type RGB struct{ R, G, B uint8 }

// Hex returns the color as six lowercase hex digits, without '#'.
func (c RGB) Hex() string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }

// ParseHex parses "rrggbb" or "#rrggbb".
func ParseHex(s string) (RGB, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	var c RGB
	if len(s) != 6 {
		return c, fmt.Errorf("palette: bad color %q", s)
	}
	_, err := fmt.Sscanf(s, "%02x%02x%02x", &c.R, &c.G, &c.B)
	if err != nil {
		return c, fmt.Errorf("palette: bad color %q: %w", s, err)
	}
	return c, nil
}

func hex(s string) RGB {
	c, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// Lerp blends a and b; t is clamped to [0,1].
func Lerp(a, b RGB, t float64) RGB {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return RGB{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B)}
}

// Colors is the PinkDark palette (see dark-pink-theme.txt).
type Colors struct {
	Rosewater, Flamingo, Pink, Mauve, Red, Maroon, Peach, Yellow, Green,
	Teal, Sky, Sapphire, Blue, Lavender,
	Text, Subtext1, Subtext0, Overlay2, Overlay1, Overlay0,
	Surface2, Surface1, Surface0, Base, Mantle, Crust RGB
}

// PinkDark is the palette used everywhere in the UI.
var PinkDark = Colors{
	Rosewater: hex("ffd6f2"), Flamingo: hex("ff9edc"), Pink: hex("ff8ad8"),
	Mauve: hex("c792ea"), Red: hex("ff6b9d"), Maroon: hex("e06c9f"),
	Peach: hex("ffb4a8"), Yellow: hex("f9e2af"), Green: hex("a6e3a1"),
	Teal: hex("89dceb"), Sky: hex("89dceb"), Sapphire: hex("a6c8ff"),
	Blue: hex("89b4fa"), Lavender: hex("d8a8ff"),
	Text: hex("f3e6f1"), Subtext1: hex("e2d0df"), Subtext0: hex("d9c7d6"),
	Overlay2: hex("b9a5b8"), Overlay1: hex("9b6d8d"), Overlay0: hex("7a4a6e"),
	Surface2: hex("5c3555"), Surface1: hex("33203d"), Surface0: hex("2a1f30"),
	Base: hex("1b1320"), Mantle: hex("170f1b"), Crust: hex("120b15"),
}

// Preset is a named accent scheme. PinkDark is the only preset.
type Preset struct {
	ID        string
	Name      string
	Accent    RGB // primary accent, also the active border start color
	Secondary RGB // gradient end
	Calm      bool
}

// Presets lists the built-in presets. The first one is the default.
var Presets = []Preset{
	{ID: "pinkdark", Name: "PinkDark", Accent: PinkDark.Pink, Secondary: PinkDark.Mauve},
}

// Default returns the project's main preset.
func Default() Preset { return Presets[0] }

// ByID looks a preset up by ID; ok is false if it does not exist.
func ByID(id string) (Preset, bool) {
	for _, p := range Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}
