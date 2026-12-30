package waybar

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func parse(t *testing.T, s string) map[string]any {
	var c map[string]any
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, s)
	}
	return c
}

func list(c map[string]any, k string) []string {
	var out []string
	for _, v := range c[k].([]any) {
		out = append(out, v.(string))
	}
	return out
}

func withThermal(t *testing.T, ok bool) {
	old := thermal
	t.Cleanup(func() { thermal = old })
	thermal = func() (string, any, bool) {
		if !ok {
			return "", nil, false
		}
		return "thermal-zone", 0, true
	}
}

func TestEveryLayoutSeparatorClockIsValid(t *testing.T) {
	withThermal(t, true)
	for _, l := range layouts[1:] {
		for _, s := range seps {
			for _, c := range clocks {
				o := themed.Opts{"layout": l.ID, "separators": s.ID, "clock": c.ID}
				body := config(o)
				if err := validateConfig(context.Background(), "x", []byte("// header\n"+body)); err != nil {
					t.Fatalf("%v: %v", o, err)
				}
			}
		}
	}
}

func TestLayoutsDiffer(t *testing.T) {
	withThermal(t, true)
	top := parse(t, config(themed.Opts{"layout": "top"}))
	bottom := parse(t, config(themed.Opts{"layout": "bottom"}))
	float := parse(t, config(themed.Opts{"layout": "floating"}))
	min := parse(t, config(themed.Opts{"layout": "minimal"}))
	if top["position"] != "top" || bottom["position"] != "bottom" {
		t.Fatalf("positions: %v %v", top["position"], bottom["position"])
	}
	if _, ok := top["margin-top"]; ok {
		t.Fatal("docked top bar has margins")
	}
	if float["margin-top"] == nil || float["margin-left"] == nil {
		t.Fatal("floating bar has no margins")
	}
	if len(list(min, "modules-right")) >= len(list(top, "modules-right")) {
		t.Fatal("minimal is not smaller than top")
	}
	for _, want := range []string{"cpu", "memory", "temperature", "network", "pulseaudio"} {
		found := false
		for _, m := range list(top, "modules-right") {
			found = found || m == want
		}
		if !found {
			t.Errorf("top layout lacks %s", want)
		}
	}
	if w := list(top, "modules-left"); len(w) != 1 || w[0] != "hyprland/workspaces" {
		t.Fatalf("workspaces missing: %v", w)
	}
}

func TestTemperatureIsDroppedWithoutSensor(t *testing.T) {
	withThermal(t, false)
	c := parse(t, config(themed.Opts{"layout": "top"}))
	for _, m := range list(c, "modules-right") {
		if m == "temperature" {
			t.Fatal("temperature listed although no sensor exists")
		}
	}
	if _, ok := c["temperature"]; ok {
		t.Fatal("temperature defined without a sensor")
	}
}

func TestSeparatorsAndClock(t *testing.T) {
	withThermal(t, true)
	c := parse(t, config(themed.Opts{"layout": "top", "separators": "dot", "clock": "12h"}))
	r := list(c, "modules-right")
	for i, m := range r {
		isSep := strings.HasPrefix(m, "custom/sep#")
		if isSep != (i%2 == 1) {
			t.Fatalf("separators must sit between modules: %v", r)
		}
		if isSep && c[m].(map[string]any)["format"] != "•" {
			t.Fatalf("separator %s has no glyph", m)
		}
	}
	if f := c["clock"].(map[string]any)["format"].(string); !strings.Contains(f, "%I:%M %p") {
		t.Fatalf("12h clock format: %q", f)
	}
}

func TestValidateRejectsBrokenConfig(t *testing.T) {
	ctx := context.Background()
	if validateConfig(ctx, "x", []byte("{ nope")) == nil {
		t.Fatal("broken JSON accepted")
	}
	if validateConfig(ctx, "x", []byte(`{"modules-left": ["ghost"]}`)) == nil {
		t.Fatal("undefined module accepted")
	}
	if err := validateConfig(ctx, "x", []byte(`{"modules-left": ["clock", "custom/x"], "custom/x": {}}`)); err != nil {
		t.Fatal(err)
	}
}

func TestDockedCSSHasBarBackground(t *testing.T) {
	p := themedPreset()
	top := css(p, themed.Opts{"layout": "top"})
	keep := css(p, themed.Opts{"layout": "keep"})
	if !strings.Contains(top, "border-bottom: 2px solid") || strings.Contains(keep, "border-bottom") {
		t.Fatal("docked and floating CSS are not different")
	}
}

func themedPreset() palette.Preset { return palette.Default() }
