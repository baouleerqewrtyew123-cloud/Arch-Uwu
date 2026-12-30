// Package waybar themes Waybar.
//
// Always: ~/.config/waybar/arch-uwu.css + one managed `@import` at the TOP of
// style.css (CSS needs imports first; the user's own rules still override).
//
// Opt-in: the "layout" option (Top / Bottom / Floating / Minimal). Waybar's
// `include` key has LOWER priority than the including file ("the first
// defined value takes precedence"), so an include cannot override a user's
// modules or position. Therefore a layout replaces the user's config file
// (config or config.jsonc) after confirmation; the original is kept as
// <name>.arch-uwu-orig and is put back when the layout is set to "keep mine"
// or on Restore Defaults. With layout "keep mine" (default) the config is
// never touched.
package waybar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Nerd Font glyphs (Font Awesome range). They need a Nerd Font to render.
const (
	icClock = "\uf017"
	icCal   = "\uf073"
	icCPU   = "\uf2db"
	icMem   = "\uf538"
	icTemp  = "\uf2c9"
	icWifi  = "\uf1eb"
	icEth   = "\uf0ac"
	icWarn  = "\uf071"
	icVolHi = "\uf028"
	icVolLo = "\uf027"
	icMute  = "\uf026"
	icDot   = "\uf111"
	icRing  = "\uf10c"
)

// thermal finds a temperature source. Overridable in tests.
var thermal = func() (key string, val any, ok bool) {
	if _, err := os.Stat("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		return "thermal-zone", 0, true
	}
	if m, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp1_input"); len(m) > 0 {
		return "hwmon-path", m[0], true
	}
	return "", nil, false
}

var layouts = []themed.OptValue{
	{ID: "keep", Label: "keep my config"}, {ID: "top", Label: "Top"}, {ID: "bottom", Label: "Bottom"},
	{ID: "floating", Label: "Floating"}, {ID: "minimal", Label: "Minimal"},
}

var seps = []themed.OptValue{{ID: "none", Label: "none"}, {ID: "dot", Label: "dots"}, {ID: "bar", Label: "bars"}}

var clocks = []themed.OptValue{{ID: "24h", Label: "24 h"}, {ID: "12h", Label: "12 h"}}

func New() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "waybar", Name: "Waybar", Bin: "waybar", Dir: "waybar", Cat: module.CatWaybar,
		Cmt: func(s string) string { return "/* " + s + " */" },
		Options: []themed.Option{
			{Key: "layout", Label: "Layout", Values: layouts, Default: "keep"},
			{Key: "separators", Label: "Separators", Values: seps, Default: "none"},
			{Key: "clock", Label: "Clock", Values: clocks, Default: "24h"},
		},
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.css", Body: css(p, o)}}
		},
		Main: "style.css", MainCmt: "/*|*/", MainTop: true,
		Include: func(string) string { return `@import "arch-uwu.css";` },
		Takeover: &themed.Takeover{
			Label:      "Waybar config uses the selected layout",
			Candidates: []string{"config", "config.jsonc"},
			Create:     "config.jsonc",
			Cmt:        func(s string) string { return "// " + s },
			Enabled:    func(o themed.Opts) bool { return o["layout"] != "" && o["layout"] != "keep" },
			Body:       func(_ palette.Preset, o themed.Opts) string { return config(o) },
			Validate:   validateConfig,
		},
		ReloadCmd: []string{"pkill", "-SIGUSR2", "-x", "waybar"},
		AliveProc: "waybar",
	})
}

// ---- config (JSONC) --------------------------------------------------------

func config(o themed.Opts) string {
	pos, margin := "top", false
	left := []string{"hyprland/workspaces"}
	center := []string{"clock"}
	right := []string{"cpu", "memory", "temperature", "network", "pulseaudio", "tray"}
	switch o["layout"] {
	case "bottom":
		pos = "bottom"
	case "floating":
		margin = true
	case "minimal":
		right = []string{"pulseaudio", "network", "tray"}
	}
	tkey, tval, hasTemp := thermal()
	if !hasTemp {
		right = without(right, "temperature")
	}

	c := map[string]any{
		"layer": "top", "position": pos, "height": 34, "spacing": 4,
		"hyprland/workspaces": map[string]any{
			"format": "{icon}", "on-click": "activate",
			"format-icons": map[string]string{"active": icDot, "default": icRing, "urgent": icWarn},
		},
		"clock": map[string]any{
			"format":         icClock + " " + clockFmt(o["clock"]),
			"format-alt":     icCal + " {:%a %d %b %Y}",
			"tooltip-format": "{:%A, %d %B %Y}",
		},
		"cpu":    map[string]any{"format": icCPU + " {usage}%", "interval": 2},
		"memory": map[string]any{"format": icMem + " {percentage}%", "interval": 5},
		"network": map[string]any{
			"format-wifi": icWifi + " {essid}", "format-ethernet": icEth + " {ipaddr}",
			"format-disconnected": icWarn + " offline", "tooltip-format": "{ifname} {ipaddr}",
		},
		"pulseaudio": map[string]any{
			"format": "{icon} {volume}%", "format-muted": icMute + " muted", "on-click": "pavucontrol",
			"format-icons": map[string]any{"default": []string{icVolLo, icVolHi}},
		},
		"tray": map[string]any{"spacing": 8},
	}
	if hasTemp {
		c["temperature"] = map[string]any{"critical-threshold": 80, "format": icTemp + " {temperatureC}°C", tkey: tval}
	}
	if margin {
		c["margin-top"], c["margin-left"], c["margin-right"] = 8, 12, 12
	}
	if g := map[string]string{"dot": "•", "bar": "│"}[o["separators"]]; g != "" {
		right = interleave(right, g, c)
	}
	c["modules-left"], c["modules-center"], c["modules-right"] = left, center, right

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(c)
	return buf.String()
}

func clockFmt(v string) string {
	if v == "12h" {
		return "{:%I:%M %p}"
	}
	return "{:%H:%M}"
}

func without(s []string, x string) []string {
	var out []string
	for _, v := range s {
		if v != x {
			out = append(out, v)
		}
	}
	return out
}

// interleave puts a custom separator module between modules. Waybar names
// repeated modules with a `#suffix`.
func interleave(mods []string, glyph string, c map[string]any) []string {
	var out []string
	for i, m := range mods {
		if i > 0 {
			name := fmt.Sprintf("custom/sep#%d", i)
			c[name] = map[string]any{"format": glyph, "tooltip": false}
			out = append(out, name)
		}
		out = append(out, m)
	}
	return out
}

var builtin = map[string]bool{"hyprland/workspaces": true, "clock": true, "cpu": true, "memory": true,
	"temperature": true, "network": true, "pulseaudio": true, "tray": true}

// validateConfig parses the JSONC file (only whole-line // comments, which is
// all we generate) and checks that every listed module is a known module or
// defined in the file. It cannot start Waybar itself.
func validateConfig(_ context.Context, path string, data []byte) error {
	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "//") {
			lines = append(lines, l)
		}
	}
	var c map[string]any
	if err := json.Unmarshal([]byte(strings.Join(lines, "\n")), &c); err != nil {
		return fmt.Errorf("%s is not valid JSON: %w", path, err)
	}
	for _, k := range []string{"modules-left", "modules-center", "modules-right"} {
		list, _ := c[k].([]any)
		for _, v := range list {
			name, _ := v.(string)
			if _, def := c[name]; !def && !builtin[name] {
				return fmt.Errorf("%s: module %q in %s is neither built in nor defined", path, name, k)
			}
		}
	}
	return nil
}

// ---- style -----------------------------------------------------------------

func css(p palette.Preset, o themed.Opts) string {
	m, h := palette.Mocha, themed.Hex
	alpha, rad := "0.72", "14px"
	if p.Calm {
		alpha, rad = "0.92", "8px"
	}
	// Docked layouts get one translucent bar with an accent line on the screen
	// side; every other layout (and "keep") keeps the floating pill look.
	win, pill := "background: transparent;", fmt.Sprintf("background: rgba(%d, %d, %d, %s);", m.Base.R, m.Base.G, m.Base.B, alpha)
	switch o["layout"] {
	case "top":
		win = fmt.Sprintf("background: rgba(%d, %d, %d, %s); border-bottom: 2px solid %s;", m.Base.R, m.Base.G, m.Base.B, alpha, h(p.Accent))
		pill = "background: transparent;"
	case "bottom":
		win = fmt.Sprintf("background: rgba(%d, %d, %d, %s); border-top: 2px solid %s;", m.Base.R, m.Base.G, m.Base.B, alpha, h(p.Accent))
		pill = "background: transparent;"
	}
	return fmt.Sprintf(`* { font-family: "JetBrainsMono Nerd Font", "Noto Sans", sans-serif; font-size: 13px; border: none; min-height: 0; }
window#waybar { %[16]s color: %[1]s; }
#workspaces, #clock, #cpu, #memory, #temperature, #network, #pulseaudio, #window, #tray {
  %[17]s color: %[1]s;
  border-radius: %[7]s; margin: 4px 3px; padding: 0 12px;
}
#workspaces { padding: 0 4px; }
#workspaces button { color: %[2]s; background: transparent; padding: 0 8px; margin: 3px 2px; border-radius: 10px; }
#workspaces button.active, #workspaces button.focused { background: %[8]s; color: %[9]s; }
#workspaces button.urgent { background: %[10]s; color: %[9]s; }
#workspaces button:hover { background: %[11]s; }
#custom-sep { color: %[2]s; padding: 0 2px; margin: 4px 0; }
#clock { color: %[8]s; font-weight: bold; }
#cpu { color: %[8]s; }
#memory { color: %[12]s; }
#temperature { color: %[13]s; }
#temperature.critical { color: %[10]s; }
#network { color: %[14]s; }
#network.disconnected { color: %[10]s; }
#pulseaudio { color: %[15]s; }
#pulseaudio.muted { color: %[2]s; }
tooltip { background: %[9]s; border: 1px solid %[8]s; border-radius: 10px; }
`, h(m.Text), h(m.Overlay1), 0, 0, 0, "", rad, h(p.Accent), h(m.Base),
		h(m.Red), h(m.Surface1), h(p.Secondary), h(m.Peach), h(m.Teal), h(m.Pink), win, pill)
}
