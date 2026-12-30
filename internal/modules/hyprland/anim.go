package hyprland

// Animation manager. It lives inside the Hyprland module on purpose: there
// is ONE writer of animation rules (Directives -> arch-uwu.lua/.conf and the
// live preview). The chosen values are also recorded in a "uwu-anim:" header
// comment of the generated file so Load() can read them back exactly; Check()
// then verifies that the real animation lines still match that header.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// AnimPreset is a named combination of the animation settings.
type AnimPreset struct {
	ID, Name         string
	Speed, Intensity int
	Curve            string
	Win, Ws, Layer   string // styles
	// which groups are animated
	Windows, Move, Workspaces, Layers, Fade, Border bool
}

// AnimPresets are the presets offered in the UI, in menu order.
var AnimPresets = []AnimPreset{
	{"smooth", "Smooth", 100, 100, "soft", "popin", "slide", "fade", true, true, true, true, true, true},
	{"liquid", "Liquid Glass", 80, 120, "liquid", "popin", "slidefade", "fade", true, true, true, true, true, true},
	{"dream", "Lavender Dream", 70, 150, "bounce", "gnomed", "slidefade", "slide", true, true, true, true, true, true},
	{"minimal", "Minimal", 200, 50, "snappy", "popin", "fade", "fade", true, false, true, false, true, false},
	{"max", "Maximum Aesthetic", 60, 200, "bounce", "popin", "slidefade", "popin", true, true, true, true, true, true},
}

// Bezier curves (control points P1, P2). Springs exist in Hyprland's Lua API
// but not in hyprland.conf, so only beziers are used to keep both modes equal.
var animCurves = []struct {
	ID, Name string
	Pts      [4]string
}{
	{"soft", "uwuSoft", [4]string{"0.05", "0.9", "0.1", "1.05"}},
	{"snappy", "uwuSnap", [4]string{"0.25", "1", "0.5", "1"}},
	{"bounce", "uwuBounce", [4]string{"0.34", "1.56", "0.64", "1"}},
	{"liquid", "uwuLiquid", [4]string{"0.22", "1", "0.36", "1"}},
}

// Style names accepted by Hyprland for each group (animations.md).
var (
	WinStyles   = []string{"popin", "slide", "gnomed"}
	WsStyles    = []string{"slide", "slidevert", "fade", "slidefade", "slidefadevert"}
	LayerStyles = []string{"fade", "slide", "popin"}
)

// CurveIDs lists the selectable curve names.
func CurveIDs() []string {
	var o []string
	for _, c := range animCurves {
		o = append(o, c.ID)
	}
	return o
}

func indexOf(list []string, v string) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return -1
}

// ApplyAnimPreset overwrites the animation settings with a preset.
func (s *Settings) ApplyAnimPreset(id string) bool {
	for _, p := range AnimPresets {
		if p.ID == id {
			s.Animations = true
			s.AnimSpeed, s.AnimIntensity, s.AnimCurve = p.Speed, p.Intensity, p.Curve
			s.AnimWinStyle, s.AnimWsStyle, s.AnimLayerStyle = p.Win, p.Ws, p.Layer
			s.AnimWindows, s.AnimMove, s.AnimWorkspaces = p.Windows, p.Move, p.Workspaces
			s.AnimLayers, s.AnimFade, s.AnimBorder = p.Layers, p.Fade, p.Border
			return true
		}
	}
	return false
}

// AnimPresetID returns the preset the animation settings equal, or "" (custom).
func (s Settings) AnimPresetID() string {
	if !s.Animations {
		return ""
	}
	for _, p := range AnimPresets {
		t := s
		t.ApplyAnimPreset(p.ID)
		if t.AnimSpeed == s.AnimSpeed && t.AnimIntensity == s.AnimIntensity && t.AnimCurve == s.AnimCurve &&
			t.AnimWinStyle == s.AnimWinStyle && t.AnimWsStyle == s.AnimWsStyle && t.AnimLayerStyle == s.AnimLayerStyle &&
			t.AnimWindows == s.AnimWindows && t.AnimMove == s.AnimMove && t.AnimWorkspaces == s.AnimWorkspaces &&
			t.AnimLayers == s.AnimLayers && t.AnimFade == s.AnimFade && t.AnimBorder == s.AnimBorder {
			return p.ID
		}
	}
	return ""
}

func (s *Settings) clampAnim() {
	s.AnimSpeed = clamp(s.AnimSpeed, 25, 300)
	s.AnimIntensity = clamp(s.AnimIntensity, 50, 200)
	if indexOf(CurveIDs(), s.AnimCurve) < 0 {
		s.AnimCurve = "soft"
	}
	if indexOf(WinStyles, s.AnimWinStyle) < 0 {
		s.AnimWinStyle = "popin"
	}
	if indexOf(WsStyles, s.AnimWsStyle) < 0 {
		s.AnimWsStyle = "slide"
	}
	if indexOf(LayerStyles, s.AnimLayerStyle) < 0 {
		s.AnimLayerStyle = "fade"
	}
}

// animDirectives expands the animation settings (Animations must be on).
func animDirectives(st Settings) []Directive {
	curve := animCurves[0]
	for _, c := range animCurves {
		if c.ID == st.AnimCurve {
			curve = c
		}
	}
	pt := curve.Pts
	d := []Directive{
		{"animations", "bezier", fmt.Sprintf("%s, %s, %s, %s, %s", curve.Name, pt[0], pt[1], pt[2], pt[3])},
		{"animations", "bezier", "uwuLinear, 0, 0, 1, 1"},
	}
	t := func(base float64) string { return fmt.Sprintf("%.2f", base*100/float64(st.AnimSpeed)) }
	rule := func(leaf string, on bool, base float64, bez, style string) {
		if !on {
			d = append(d, Directive{"animations", "animation", leaf + ", 0"})
			return
		}
		v := leaf + ", 1, " + t(base) + ", " + bez
		if style != "" {
			v += ", " + style
		}
		d = append(d, Directive{"animations", "animation", v})
	}
	popin := "popin " + strconv.Itoa(clamp(100-20*st.AnimIntensity/100, 50, 95)) + "%"
	win := st.AnimWinStyle
	if win == "popin" {
		win = popin
	}
	ws := st.AnimWsStyle
	switch ws {
	case "slide", "slidevert":
		if st.AnimIntensity < 100 {
			ws += fmt.Sprintf(" %d%%", st.AnimIntensity)
		}
	case "slidefade", "slidefadevert":
		ws += fmt.Sprintf(" %d%%", st.AnimIntensity*20/100)
	}
	rule("windowsIn", st.AnimWindows, 5, curve.Name, win)
	rule("windowsOut", st.AnimWindows, 4, curve.Name, win)
	rule("windowsMove", st.AnimMove, 3, curve.Name, "")
	rule("layersIn", st.AnimLayers, 4, curve.Name, st.AnimLayerStyle)
	rule("layersOut", st.AnimLayers, 3, curve.Name, st.AnimLayerStyle)
	rule("fade", st.AnimFade, 4, curve.Name, "")
	rule("border", st.AnimBorder, 8, "uwuLinear", "")
	rule("workspaces", st.AnimWorkspaces, 5, curve.Name, ws)
	return d
}

var groupNames = []string{"windows", "move", "workspaces", "layers", "fade", "border"}

func (s Settings) groupOn() []bool {
	return []bool{s.AnimWindows, s.AnimMove, s.AnimWorkspaces, s.AnimLayers, s.AnimFade, s.AnimBorder}
}

// animHeader is the machine-readable line recorded in the generated file.
func animHeader(st Settings, cm string) string {
	var on []string
	for i, v := range st.groupOn() {
		if v {
			on = append(on, groupNames[i])
		}
	}
	if len(on) == 0 {
		on = []string{"none"}
	}
	return fmt.Sprintf("%s uwu-anim: speed=%d intensity=%d curve=%s win=%s ws=%s layers=%s on=%s\n",
		cm, st.AnimSpeed, st.AnimIntensity, st.AnimCurve, st.AnimWinStyle, st.AnimWsStyle, st.AnimLayerStyle, strings.Join(on, ","))
}

var animHeaderRe = regexp.MustCompile(`(?m)^(?:#|--) uwu-anim: (.*)$`)

// parseAnimHeader reads the header back. It reports false if there is none.
func parseAnimHeader(data string, s *Settings) bool {
	m := animHeaderRe.FindStringSubmatch(data)
	if m == nil {
		return false
	}
	for _, kv := range strings.Fields(m[1]) {
		k, v, _ := strings.Cut(kv, "=")
		n, _ := strconv.Atoi(v)
		switch k {
		case "speed":
			s.AnimSpeed = n
		case "intensity":
			s.AnimIntensity = n
		case "curve":
			s.AnimCurve = v
		case "win":
			s.AnimWinStyle = v
		case "ws":
			s.AnimWsStyle = v
		case "layers":
			s.AnimLayerStyle = v
		case "on":
			on := strings.Split(v, ",")
			has := func(g string) bool { return indexOf(on, g) >= 0 }
			s.AnimWindows, s.AnimMove, s.AnimWorkspaces = has("windows"), has("move"), has("workspaces")
			s.AnimLayers, s.AnimFade, s.AnimBorder = has("layers"), has("fade"), has("border")
		}
	}
	return true
}

// AnimFields returns the editable animation rows bound to s.
func AnimFields(s *Settings) []Field {
	onOff := []string{"off", "on"}
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	names := []string{}
	for _, p := range AnimPresets {
		names = append(names, p.Name)
	}
	names = append(names, "Custom")
	toggle := func(label string, dst *bool) Field {
		return Field{Label: label, Min: 0, Max: 1, Step: 1, Names: onOff,
			Get: func() int { return b2i(*dst) }, Set: func(v int) { *dst = v == 1 }}
	}
	enum := func(label string, list []string, dst *string) Field {
		return Field{Label: label, Min: 0, Max: len(list) - 1, Step: 1, Names: list,
			Get: func() int { return max(indexOf(list, *dst), 0) }, Set: func(v int) { *dst = list[v] }}
	}
	return []Field{
		{Label: "Preset", Min: 0, Max: len(names) - 1, Step: 1, Names: names,
			Get: func() int {
				for i, p := range AnimPresets {
					if p.ID == s.AnimPresetID() {
						return i
					}
				}
				return len(AnimPresets)
			},
			Set: func(i int) {
				if i < len(AnimPresets) {
					s.ApplyAnimPreset(AnimPresets[i].ID)
				}
			}},
		toggle("Animations", &s.Animations),
		{Label: "Speed", Min: 25, Max: 300, Step: 25, Unit: " %",
			Get: func() int { return s.AnimSpeed }, Set: func(v int) { s.AnimSpeed = v }},
		{Label: "Intensity", Min: 50, Max: 200, Step: 25, Unit: " %",
			Get: func() int { return s.AnimIntensity }, Set: func(v int) { s.AnimIntensity = v }},
		enum("Curve", CurveIDs(), &s.AnimCurve),
		toggle("Window open/close", &s.AnimWindows),
		enum("  window style", WinStyles, &s.AnimWinStyle),
		toggle("Window move/size", &s.AnimMove),
		toggle("Workspaces", &s.AnimWorkspaces),
		enum("  workspace style", WsStyles, &s.AnimWsStyle),
		toggle("Menus/notifs/dock", &s.AnimLayers),
		enum("  layer style", LayerStyles, &s.AnimLayerStyle),
		toggle("Fade", &s.AnimFade),
		toggle("Border color", &s.AnimBorder),
	}
}
