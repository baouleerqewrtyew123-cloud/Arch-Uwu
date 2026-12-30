package hyprland

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// animModes runs f once for the Lua and once for the classic conf mode.
func animModes(t *testing.T, f func(t *testing.T, lua bool)) {
	for _, lua := range []bool{true, false} {
		lua := lua
		name := "conf"
		if lua {
			name = "lua"
		}
		t.Run(name, func(t *testing.T) {
			if lua {
				luaSandbox(t, false)
			} else {
				sandbox(t, false)
			}
			f(t, lua)
		})
	}
}

func TestAnimPresetsRoundTripOnDisk(t *testing.T) {
	animModes(t, func(t *testing.T, _ bool) {
		m := New()
		for _, ap := range AnimPresets {
			want := DefaultsFor("mocha-lavender")
			want.ApplyAnimPreset(ap.ID)
			m.S = want
			applyLua(t, m)
			if got := Load(); got != want {
				t.Errorf("%s: Load\n got  %+v\n want %+v", ap.ID, got, want)
			}
			if id := Load().AnimPresetID(); id != ap.ID {
				t.Errorf("%s: detected as %q", ap.ID, id)
			}
			for _, c := range m.Check() {
				if !c.OK {
					t.Errorf("%s: check %q fails (%s)", ap.ID, c.Name, c.Detail)
				}
			}
			if plans, _, _ := planOnly(m); len(plans) != 0 {
				t.Errorf("%s: second plan not empty", ap.ID)
			}
		}
	})
}

// Every single knob must survive write -> Load, not only the presets.
func TestEveryAnimKnobRoundTrips(t *testing.T) {
	animModes(t, func(t *testing.T, _ bool) {
		m := New()
		var cases []func(*Settings)
		for _, c := range CurveIDs() {
			c := c
			cases = append(cases, func(s *Settings) { s.AnimCurve = c })
		}
		for _, v := range WinStyles {
			v := v
			cases = append(cases, func(s *Settings) { s.AnimWinStyle = v })
		}
		for _, v := range WsStyles {
			v := v
			cases = append(cases, func(s *Settings) { s.AnimWsStyle = v; s.AnimIntensity = 175 })
		}
		for _, v := range LayerStyles {
			v := v
			cases = append(cases, func(s *Settings) { s.AnimLayerStyle = v })
		}
		cases = append(cases,
			func(s *Settings) { s.AnimWindows = false },
			func(s *Settings) { s.AnimMove = false },
			func(s *Settings) { s.AnimWorkspaces = false },
			func(s *Settings) { s.AnimLayers = false },
			func(s *Settings) { s.AnimFade = false },
			func(s *Settings) { s.AnimBorder = false },
			func(s *Settings) {
				s.AnimWindows, s.AnimMove, s.AnimWorkspaces = false, false, false
				s.AnimLayers, s.AnimFade, s.AnimBorder = false, false, false
			},
			func(s *Settings) { s.AnimSpeed, s.AnimIntensity = 250, 50 },
			func(s *Settings) { s.Animations = false },
		)
		for i, mut := range cases {
			want := DefaultsFor("mocha-lavender")
			mut(&want)
			m.S = want
			applyLua(t, m)
			if got := Load(); got != want {
				t.Errorf("case %d: Load\n got  %+v\n want %+v", i, got, want)
			}
			for _, c := range m.Check() {
				if !c.OK && c.Name != "custom animations" { // all groups off is a legit user choice
					t.Errorf("case %d: check %q fails (%s)", i, c.Name, c.Detail)
				}
			}
		}
	})
}

func TestHandEditedAnimationLinesAreReported(t *testing.T) {
	animModes(t, func(t *testing.T, _ bool) {
		cfg, _ := os.UserConfigDir()
		m := New()
		applyLua(t, m)
		f := filepath.Join(cfg, "hypr", "arch-uwu.conf")
		if IsLua() {
			f = filepath.Join(cfg, "hypr", "arch-uwu.lua")
		}
		data, _ := os.ReadFile(f)
		os.WriteFile(f, []byte(strings.Replace(string(data), "5.00", "9.00", 1)), 0o644)
		for _, c := range m.Check() {
			if c.Name == "animation rules match the saved style" && c.OK {
				t.Error("edited animation line not noticed")
			}
		}
	})
}

func TestIntensityChangesStyleParameters(t *testing.T) {
	s := DefaultsFor("mocha-lavender")
	vals := func() string {
		var o []string
		for _, d := range s.Directives() {
			if d.Key == "animation" {
				o = append(o, d.Value)
			}
		}
		return strings.Join(o, "\n")
	}
	s.AnimIntensity = 100
	a := vals()
	s.AnimIntensity = 200
	b := vals()
	if a == b || !strings.Contains(a, "popin 80%") || !strings.Contains(b, "popin 60%") {
		t.Fatalf("intensity has no effect:\n%s\n--\n%s", a, b)
	}
	s.AnimSpeed = 200
	if !strings.Contains(vals(), "windowsIn, 1, 2.50,") {
		t.Fatalf("speed not applied:\n%s", vals())
	}
}

// The generated Lua of every preset runs under a real Lua interpreter and
// produces exactly the hl.animation/hl.curve calls Directives() describes.
const luaAnimStub = `
local calls = {}
hl = {
  config = function(t) end,
  curve = function(name, t) assert(t.type == "bezier" and #t.points == 2); calls[#calls+1] = "curve " .. name end,
  animation = function(t)
    assert(type(t.leaf) == "string" and type(t.enabled) == "boolean")
    if t.enabled then
      assert(type(t.speed) == "number" and type(t.bezier) == "string")
      calls[#calls+1] = string.format("anim %s on %.2f %s %s", t.leaf, t.speed, t.bezier, t.style or "-")
    else
      calls[#calls+1] = "anim " .. t.leaf .. " off"
    end
  end,
}
dofile(arg[1])
for _, c in ipairs(calls) do print(c) end
`

func TestAnimLuaRunsUnderTexlua(t *testing.T) {
	texlua, err := exec.LookPath("texlua")
	if err != nil {
		t.Skip("texlua not installed")
	}
	cfg, _ := luaSandbox(t, false)
	stub := filepath.Join(t.TempDir(), "stub.lua")
	os.WriteFile(stub, []byte(luaAnimStub), 0o644)
	m := New()
	for _, ap := range AnimPresets {
		m.S = DefaultsFor("mocha-lavender")
		m.S.ApplyAnimPreset(ap.ID)
		applyLua(t, m)
		out, err := exec.Command(texlua, stub, filepath.Join(cfg, "arch-uwu.lua")).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", ap.ID, err, out)
		}
		var want []string
		for _, d := range m.S.Directives() {
			f := strings.Split(d.Value, ", ")
			switch {
			case d.Key == "bezier":
				want = append(want, "curve "+f[0])
			case d.Key == "animation" && f[1] == "0":
				want = append(want, "anim "+f[0]+" off")
			case d.Key == "animation":
				style := "-"
				if len(f) > 4 {
					style = strings.Join(f[4:], " ")
				}
				var sp float64
				fmt.Sscan(f[2], &sp)
				want = append(want, fmt.Sprintf("anim %s on %.2f %s %s", f[0], sp, f[3], style))
			}
		}
		if got := strings.TrimSpace(string(out)); got != strings.Join(want, "\n") {
			t.Errorf("%s: Lua calls differ\n got:\n%s\n want:\n%s", ap.ID, got, strings.Join(want, "\n"))
		}
	}
}

func planOnly(m *Module) ([]struct{}, error, error) {
	c, err := m.Plan()
	return make([]struct{}, len(c)), nil, err
}
