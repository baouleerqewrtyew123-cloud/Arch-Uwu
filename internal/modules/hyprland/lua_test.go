package hyprland

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const userLua = "hl.monitor({ output = \"\", mode = \"preferred\", position = \"auto\", scale = 1 })\nlocal mod = \"SUPER\"\n"

// luaSandbox is sandbox() for a Lua-configured system: hyprland.lua instead of
// hyprland.conf.
func luaSandbox(t *testing.T, running bool) (cfg string, calls *[]string) {
	t.Helper()
	cfg, calls = sandbox(t, running)
	os.Remove(filepath.Join(cfg, "hyprland.conf"))
	if err := os.WriteFile(filepath.Join(cfg, "hyprland.lua"), []byte(userLua), 0o644); err != nil {
		t.Fatal(err)
	}
	return cfg, calls
}

func applyLua(t *testing.T, m *Module) {
	t.Helper()
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	plans, skipped, err := engine.Plans([]module.Module{m})
	if err != nil || len(skipped) != 0 || len(plans) != 1 {
		t.Fatalf("plans: %v %v %d", err, skipped, len(plans))
	}
	if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
		t.Fatal(err)
	}
}

func TestLuaApplyCheckIdempotentRemove(t *testing.T) {
	cfg, _ := luaSandbox(t, false)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	m := New()
	if n := countOK(m.Check()); n != 0 {
		t.Fatalf("untouched system scored %d checks", n)
	}
	applyLua(t, m)

	for _, c := range m.Check() {
		if !c.OK {
			t.Errorf("check failed after apply: %s (%s)", c.Name, c.Detail)
		}
	}
	if m.Preset() != "mocha-lavender" {
		t.Fatalf("preset = %q", m.Preset())
	}
	gen, err := os.ReadFile(filepath.Join(cfg, "arch-uwu.lua"))
	if err != nil || !strings.HasPrefix(string(gen), LuaHeader) {
		t.Fatalf("generated Lua file missing or without header: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.conf")); !os.IsNotExist(err) {
		t.Fatal("a .conf file was written on a Lua system")
	}
	main, _ := os.ReadFile(filepath.Join(cfg, "hyprland.lua"))
	if !strings.HasPrefix(string(main), userLua) || !strings.Contains(string(main), `require("arch-uwu")`) {
		t.Fatalf("hyprland.lua wrong:\n%s", main)
	}

	if plans, _, _ := engine.Plans([]module.Module{m}); len(plans) != 0 {
		t.Fatalf("not idempotent: %d plans", len(plans))
	}

	rp, err := engine.RemovePlans([]module.Module{m})
	if err != nil || len(rp) != 1 {
		t.Fatalf("remove plans: %v %d", err, len(rp))
	}
	if _, err := engine.Run(context.Background(), bk, "defaults", rp, nil); err != nil {
		t.Fatal(err)
	}
	main, _ = os.ReadFile(filepath.Join(cfg, "hyprland.lua"))
	if string(main) != userLua {
		t.Fatalf("hyprland.lua not restored byte for byte:\n%q", main)
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.lua")); !os.IsNotExist(err) {
		t.Fatal("generated file still exists")
	}
}

func TestLuaPresetSwitchAndLoadRoundTrip(t *testing.T) {
	luaSandbox(t, false)
	m := New()
	applyLua(t, m)
	for _, p := range palette.Presets {
		want := DefaultsFor(p.ID)
		want.BorderSize, want.Rounding, want.GapsIn, want.GapsOut = 3, 17, 6, 33
		want.ActiveOpacity, want.InactiveOpacity = 97, 75
		want.BlurSize, want.BlurPasses, want.ShadowRange = 9, 2, 21
		want.AnimSpeed = 125
		m.S = want
		applyLua(t, m)
		if got := m.Preset(); got != p.ID {
			t.Errorf("%s: Preset() = %q", p.ID, got)
		}
		if got := Load(); got != want {
			t.Errorf("%s: Load round trip\n got  %+v\n want %+v", p.ID, got, want)
		}
		for _, c := range m.Check() {
			if !c.OK {
				t.Errorf("%s: check %q failed (%s)", p.ID, c.Name, c.Detail)
			}
		}
	}
	// Switch features off: blur and animations really disappear from disk.
	s := DefaultsFor("mocha-lavender")
	s.Blur, s.Animations, s.ShadowRange = false, false, 0
	m.S = s
	applyLua(t, m)
	got := Load()
	if got.Blur || got.Animations || got.ShadowRange != 0 {
		t.Fatalf("switched-off settings came back as %+v", got)
	}
}

func TestLuaFileEndingWithReturnIsNotUsable(t *testing.T) {
	for _, tail := range []string{"return\n", "return M\n", "return {\n    a = 1,\n}\n", "-- done\nreturn nil\n\n"} {
		cfg, _ := luaSandbox(t, false)
		os.WriteFile(filepath.Join(cfg, "hyprland.lua"), []byte(userLua+tail), 0o644)
		m := New()
		_, err := m.Plan()
		var nu *module.NotUsableError
		if !errors.As(err, &nu) {
			t.Fatalf("tail %q: want NotUsableError, got %v", tail, err)
		}
		if !strings.Contains(nu.Reason, "return") {
			t.Errorf("reason does not explain the problem: %q", nu.Reason)
		}
		if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.lua")); !os.IsNotExist(err) {
			t.Fatal("Plan wrote something")
		}
	}
	// A return in the middle of a function body is fine.
	cfg, _ := luaSandbox(t, false)
	os.WriteFile(filepath.Join(cfg, "hyprland.lua"), []byte(userLua+"local function f()\n    return 1\nend\nf()\n"), 0o644)
	if _, err := New().Plan(); err != nil {
		t.Fatalf("false positive: %v", err)
	}
}

func fakeVersion(ver string) func(context.Context, string, ...string) ([]byte, error) {
	return func(_ context.Context, name string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "--version" {
			return []byte("Hyprland " + ver + " built from branch main at commit abc\n"), nil
		}
		return []byte("ok"), nil
	}
}

func TestVersionDecidesWhetherConfIsUsable(t *testing.T) {
	cases := []struct {
		ver     string
		lua     bool
		usable  bool
		comment string
	}{
		{"0.56.2", false, true, ".conf still read before 0.57"},
		{"0.57.0", false, false, "0.57 ignores .conf"},
		{"1.0.0", false, false, "future major"},
		{"0.57.0", true, true, "Lua works on 0.57"},
	}
	for _, c := range cases {
		cfg, _ := sandbox(t, false)
		if c.lua {
			os.Remove(filepath.Join(cfg, "hyprland.conf"))
			os.WriteFile(filepath.Join(cfg, "hyprland.lua"), []byte(userLua), 0o644)
		}
		runCmd = fakeVersion(c.ver)
		m := New()
		_, err := m.Plan()
		var nu *module.NotUsableError
		if c.usable && err != nil {
			t.Errorf("%s (%s): unexpected %v", c.ver, c.comment, err)
		}
		if !c.usable {
			if !errors.As(err, &nu) {
				t.Errorf("%s (%s): want NotUsable, got %v", c.ver, c.comment, err)
			} else if !strings.Contains(nu.Reason, "hyprland.lua") {
				t.Errorf("%s: reason should point at hyprland.lua: %q", c.ver, nu.Reason)
			}
		}
	}
	// A version we cannot read claims nothing: the .conf stays usable.
	sandbox(t, false)
	runCmd = func(context.Context, string, ...string) ([]byte, error) { return []byte("garbage"), nil }
	if _, err := New().Plan(); err != nil {
		t.Fatalf("unreadable version blocked .conf mode: %v", err)
	}
}

func TestLuaPreviewUsesEvalAndWritesNothing(t *testing.T) {
	cfg, calls := luaSandbox(t, true)
	m := New()
	if err := m.Preview(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range *calls {
		if !strings.Contains(c, "--version") {
			got = append(got, c)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "hyprctl eval ") ||
		!strings.Contains(got[0], "hl.config(") || !strings.Contains(got[0], "border_size = 2") ||
		!strings.Contains(got[0], `hl.animation({ leaf = "windowsIn"`) || strings.Contains(got[0], "keyword") {
		t.Fatalf("unexpected hyprctl calls: %v", *calls)
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.lua")); !os.IsNotExist(err) {
		t.Fatal("preview wrote a file")
	}
	// hyprctl reporting an error is surfaced, not swallowed.
	runCmd = func(context.Context, string, ...string) ([]byte, error) { return []byte("lua error: boom"), nil }
	if err := m.Preview(context.Background()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("eval error swallowed: %v", err)
	}
}

func TestLuaRejectedConfigIsRolledBack(t *testing.T) {
	cfg, _ := luaSandbox(t, true)
	bk := &backup.Manager{Root: filepath.Join(t.TempDir(), "bk")}
	runCmd = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "configerrors" {
			return []byte("lua: " + cfg + "/arch-uwu.lua:4: unexpected symbol\n"), nil
		}
		return []byte("ok"), nil
	}
	m := New()
	plans, _, _ := engine.Plans([]module.Module{m})
	_, err := engine.Run(context.Background(), bk, "t", plans, nil)
	var rb *engine.RollbackError
	if !errors.As(err, &rb) {
		t.Fatalf("want RollbackError, got %v", err)
	}
	if main, _ := os.ReadFile(filepath.Join(cfg, "hyprland.lua")); string(main) != userLua {
		t.Fatal("hyprland.lua not rolled back")
	}
	if _, err := os.Stat(filepath.Join(cfg, "arch-uwu.lua")); !os.IsNotExist(err) {
		t.Fatal("generated file not rolled back")
	}
	// An error in the user's own Lua must NOT trigger a rollback.
	runCmd = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "configerrors" {
			return []byte("lua: " + cfg + "/hyprland.lua:9: user typo\n"), nil
		}
		return []byte("ok"), nil
	}
	m = New()
	plans, _, _ = engine.Plans([]module.Module{m})
	if _, err := engine.Run(context.Background(), bk, "t", plans, nil); err != nil {
		t.Fatalf("user's own Lua error caused a rollback: %v", err)
	}
}

func TestLuaChecksFailWithoutRequire(t *testing.T) {
	cfg, _ := luaSandbox(t, false)
	m := New()
	applyLua(t, m)
	os.WriteFile(filepath.Join(cfg, "hyprland.lua"), []byte(userLua), 0o644)
	for _, c := range m.Check() {
		if c.OK && c.Name != "generated config present" {
			t.Errorf("%q passes although hyprland.lua never loads the file", c.Name)
		}
	}
	if m.Preset() != "" {
		t.Fatal("preset reported for an unloaded file")
	}
}

// stubRun feeds the generated file to a real Lua interpreter with a fake `hl`
// that records its calls, so syntax errors and wrong table shapes are caught.
const luaStub = `
local calls = {}
local function dump(v, ind)
  if type(v) ~= "table" then return tostring(v) end
  local keys = {}
  for k in pairs(v) do keys[#keys+1] = tostring(k) end
  table.sort(keys)
  local out = {}
  for _, k in ipairs(keys) do out[#out+1] = k .. "=" .. dump(v[k] ~= nil and v[k] or v[tonumber(k)]) end
  return "{" .. table.concat(out, ",") .. "}"
end
hl = {
  config = function(t) calls[#calls+1] = "config " .. dump(t) end,
  curve = function(name, t) assert(type(name) == "string" and t.type == "bezier" and #t.points == 2); calls[#calls+1] = "curve " .. name end,
  animation = function(t) assert(type(t.leaf) == "string" and type(t.enabled) == "boolean"); if t.enabled then assert(type(t.speed) == "number" and type(t.bezier) == "string") end; calls[#calls+1] = "anim " .. t.leaf end,
}
dofile(arg[1])
for _, c in ipairs(calls) do print(c) end
`

func TestGeneratedLuaRunsAgainstStub(t *testing.T) {
	texlua, err := exec.LookPath("texlua")
	if err != nil {
		t.Skip("texlua not installed")
	}
	for _, p := range palette.Presets {
		cfg, _ := luaSandbox(t, false)
		m := New()
		m.S = DefaultsFor(p.ID)
		applyLua(t, m)
		stub := filepath.Join(t.TempDir(), "stub.lua")
		os.WriteFile(stub, []byte(luaStub), 0o644)
		out, err := exec.Command(texlua, stub, filepath.Join(cfg, "arch-uwu.lua")).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: generated Lua does not run: %v\n%s", p.ID, err, out)
		}
		s := string(out)
		for _, want := range []string{"config ", "border_size=2", fmt.Sprintf("rounding=%d", DefaultsFor(p.ID).Rounding), "curve uwuSoft", "anim windowsIn", "anim workspaces"} {
			if !strings.Contains(s, want) {
				t.Errorf("%s: stub output lacks %q:\n%s", p.ID, want, s)
			}
		}
		if p.Secondary != p.Accent && !strings.Contains(s, "angle=45") {
			t.Errorf("%s: gradient border not produced:\n%s", p.ID, s)
		}
	}
}
