package hyprland

import (
	"fmt"

	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Settings are the user-tunable Hyprland values. Percent fields are integers
// (95 means 0.95) so they round-trip through the config file exactly.
type Settings struct {
	Preset          string // palette preset ID
	BorderSize      int    // px
	Rounding        int    // px
	GapsIn          int    // px
	GapsOut         int    // px
	ActiveOpacity   int    // percent
	InactiveOpacity int    // percent
	Blur            bool
	BlurSize        int
	BlurPasses      int
	ShadowRange     int // 0 disables shadows
	Animations      bool
	AnimSpeed       int // percent; 100 = normal, higher = faster

	// Animation manager (anim.go). Intensity scales popin/slide distance.
	AnimIntensity                                        int // percent, 100 = normal
	AnimCurve, AnimWinStyle, AnimWsStyle, AnimLayerStyle string
	AnimWindows, AnimMove, AnimWorkspaces, AnimLayers    bool
	AnimFade, AnimBorder                                 bool
}

// DefaultsFor returns the starting values of a preset. Calm presets
// (Mocha Minimal) get less transparency and slower animations.
func DefaultsFor(presetID string) Settings {
	p, ok := palette.ByID(presetID)
	if !ok {
		p = palette.Default()
	}
	s := Settings{
		Preset: p.ID, BorderSize: 2, Rounding: 12, GapsIn: 5, GapsOut: 12,
		ActiveOpacity: 95, InactiveOpacity: 85,
		Blur: true, BlurSize: 6, BlurPasses: 3,
		ShadowRange: 16, Animations: true, AnimSpeed: 100,
	}
	s.ApplyAnimPreset("smooth")
	if p.Calm {
		s.Rounding, s.GapsIn, s.GapsOut = 8, 4, 8
		s.ActiveOpacity, s.InactiveOpacity = 100, 96
		s.BlurSize, s.BlurPasses = 3, 1
		s.ShadowRange = 6
		s.AnimSpeed = 70
	}
	return s
}

// Clamp forces every value into its valid range.
func (s *Settings) Clamp() {
	if _, ok := palette.ByID(s.Preset); !ok {
		s.Preset = palette.Default().ID
	}
	s.BorderSize = clamp(s.BorderSize, 0, 8)
	s.Rounding = clamp(s.Rounding, 0, 30)
	s.GapsIn = clamp(s.GapsIn, 0, 30)
	s.GapsOut = clamp(s.GapsOut, 0, 60)
	s.ActiveOpacity = clamp(s.ActiveOpacity, 50, 100)
	s.InactiveOpacity = clamp(s.InactiveOpacity, 50, 100)
	s.BlurSize = clamp(s.BlurSize, 1, 20)
	s.BlurPasses = clamp(s.BlurPasses, 1, 6)
	s.ShadowRange = clamp(s.ShadowRange, 0, 40)
	s.clampAnim()
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Field describes one editable setting for UIs. Enumerations and booleans
// use Names (value is an index into it).
type Field struct {
	Label string
	Min   int
	Max   int
	Step  int
	Unit  string
	Names []string
	Get   func() int
	Set   func(int)
}

// Display renders the current value.
func (f Field) Display() string {
	v := f.Get()
	if f.Names != nil {
		if v >= 0 && v < len(f.Names) {
			return f.Names[v]
		}
		return "?"
	}
	return fmt.Sprintf("%d%s", v, f.Unit)
}

// Adjust moves the value by dir steps (dir is +1 or -1) and clamps it.
func (f Field) Adjust(dir int) {
	v := f.Get() + dir*f.Step
	if f.Names != nil {
		n := len(f.Names)
		v = ((v % n) + n) % n // enumerations wrap around
	} else {
		v = clamp(v, f.Min, f.Max)
	}
	f.Set(v)
}

// Fields returns the editable fields bound to s. Changing the preset resets
// the other values to that preset's defaults.
func Fields(s *Settings) []Field {
	names := make([]string, len(palette.Presets))
	for i, p := range palette.Presets {
		names[i] = p.Name
	}
	presetIdx := func() int {
		for i, p := range palette.Presets {
			if p.ID == s.Preset {
				return i
			}
		}
		return 0
	}
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	onOff := []string{"off", "on"}
	return []Field{
		{Label: "Preset", Min: 0, Max: len(names) - 1, Step: 1, Names: names,
			Get: presetIdx, Set: func(i int) { *s = DefaultsFor(palette.Presets[i].ID) }},
		{Label: "Border thickness", Min: 0, Max: 8, Step: 1, Unit: " px",
			Get: func() int { return s.BorderSize }, Set: func(v int) { s.BorderSize = v }},
		{Label: "Border radius", Min: 0, Max: 30, Step: 1, Unit: " px",
			Get: func() int { return s.Rounding }, Set: func(v int) { s.Rounding = v }},
		{Label: "Gaps (inner)", Min: 0, Max: 30, Step: 1, Unit: " px",
			Get: func() int { return s.GapsIn }, Set: func(v int) { s.GapsIn = v }},
		{Label: "Gaps (outer)", Min: 0, Max: 60, Step: 1, Unit: " px",
			Get: func() int { return s.GapsOut }, Set: func(v int) { s.GapsOut = v }},
		{Label: "Active opacity", Min: 50, Max: 100, Step: 5, Unit: " %",
			Get: func() int { return s.ActiveOpacity }, Set: func(v int) { s.ActiveOpacity = v }},
		{Label: "Inactive opacity", Min: 50, Max: 100, Step: 5, Unit: " %",
			Get: func() int { return s.InactiveOpacity }, Set: func(v int) { s.InactiveOpacity = v }},
		{Label: "Blur", Min: 0, Max: 1, Step: 1, Names: onOff,
			Get: func() int { return b2i(s.Blur) }, Set: func(v int) { s.Blur = v == 1 }},
		{Label: "Blur strength", Min: 1, Max: 20, Step: 1,
			Get: func() int { return s.BlurSize }, Set: func(v int) { s.BlurSize = v }},
		{Label: "Shadow strength", Min: 0, Max: 40, Step: 2,
			Get: func() int { return s.ShadowRange }, Set: func(v int) { s.ShadowRange = v }},
		{Label: "Animations", Min: 0, Max: 1, Step: 1, Names: onOff,
			Get: func() int { return b2i(s.Animations) }, Set: func(v int) { s.Animations = v == 1 }},
		{Label: "Animation speed", Min: 25, Max: 300, Step: 25, Unit: " %",
			Get: func() int { return s.AnimSpeed }, Set: func(v int) { s.AnimSpeed = v }},
	}
}
