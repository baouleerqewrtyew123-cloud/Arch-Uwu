// Package palette holds the Catppuccin Mocha colors and the theme presets.
//
// Every module takes its colors from here and from nowhere else, so that
// switching a preset recolors the whole rice consistently.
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

// Colors is the Catppuccin Mocha flavor.
type Colors struct {
	Rosewater, Flamingo, Pink, Mauve, Red, Maroon, Peach, Yellow, Green,
	Teal, Sky, Sapphire, Blue, Lavender,
	Text, Subtext1, Subtext0, Overlay2, Overlay1, Overlay0,
	Surface2, Surface1, Surface0, Base, Mantle, Crust RGB
}

// Mocha is the only flavor arch-uwu ships.
var Mocha = Colors{
	Rosewater: hex("f5e0dc"), Flamingo: hex("f2cdcd"), Pink: hex("f5c2e7"),
	Mauve: hex("cba6f7"), Red: hex("f38ba8"), Maroon: hex("eba0ac"),
	Peach: hex("fab387"), Yellow: hex("f9e2af"), Green: hex("a6e3a1"),
	Teal: hex("94e2d5"), Sky: hex("89dceb"), Sapphire: hex("74c7ec"),
	Blue: hex("89b4fa"), Lavender: hex("b4befe"),
	Text: hex("cdd6f4"), Subtext1: hex("bac2de"), Subtext0: hex("a6adc8"),
	Overlay2: hex("9399b2"), Overlay1: hex("7f849c"), Overlay0: hex("6c7086"),
	Surface2: hex("585b70"), Surface1: hex("45475a"), Surface0: hex("313244"),
	Base: hex("1e1e2e"), Mantle: hex("181825"), Crust: hex("11111b"),
}

// Preset is a named accent scheme on top of Mocha.
//
// A (Accent, Secondary) pair is unique per preset: modules detect the active
// preset by reading the colors back from their config files.
type Preset struct {
	ID        string
	Name      string
	Accent    RGB  // primary accent, also the active border start color
	Secondary RGB  // gradient end; equal to Accent for a flat look
	Calm      bool // less transparency, slower animations
}

// Presets lists the built-in presets. The first one is the default.
var Presets = []Preset{
	{ID: "mocha-lavender", Name: "Mocha Lavender", Accent: Mocha.Lavender, Secondary: Mocha.Mauve},
	{ID: "mocha-mauve", Name: "Mocha Mauve", Accent: Mocha.Mauve, Secondary: Mocha.Lavender},
	{ID: "mocha-pink", Name: "Mocha Pink", Accent: Mocha.Pink, Secondary: Mocha.Mauve},
	{ID: "mocha-minimal", Name: "Mocha Minimal", Accent: Mocha.Lavender, Secondary: Mocha.Lavender, Calm: true},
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

// ByColors finds the preset whose (Accent, Secondary) pair matches.
func ByColors(accent, secondary RGB) (Preset, bool) {
	for _, p := range Presets {
		if p.Accent == accent && p.Secondary == secondary {
			return p, true
		}
	}
	return Preset{}, false
}

// Xterm256 returns the index of the closest color in the fixed part of the
// xterm 256-color table (cube 16-231 and gray ramp 232-255), for programs
// that only accept color indices.
func Xterm256(c RGB) int {
	levels := []int{0, 95, 135, 175, 215, 255}
	dist := func(r, g, b int) int {
		dr, dg, db := int(c.R)-r, int(c.G)-g, int(c.B)-b
		return dr*dr + dg*dg + db*db
	}
	best, bestD := 16, 1<<30
	for i := 16; i < 232; i++ {
		n := i - 16
		if d := dist(levels[n/36], levels[n/6%6], levels[n%6]); d < bestD {
			best, bestD = i, d
		}
	}
	for i := 232; i < 256; i++ {
		v := 8 + 10*(i-232)
		if d := dist(v, v, v); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}
