package femboyness

import (
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

type fake struct {
	cat      module.Category
	checks   []module.Check
	preset   string
	unusable bool
}

func (f fake) ID() string                { return string(f.cat) }
func (f fake) Name() string              { return string(f.cat) }
func (f fake) Category() module.Category { return f.cat }
func (f fake) Detect() module.Detection {
	return module.Detection{Installed: true, ConfigFound: !f.unusable}
}
func (f fake) Paths() []string { return nil }
func (f fake) Plan() ([]module.Change, error) {
	return nil, nil
}
func (f fake) Check() []module.Check { return f.checks }
func (f fake) Preset() string        { return f.preset }

func checks(ok ...bool) []module.Check {
	var out []module.Check
	for _, o := range ok {
		out = append(out, module.Check{OK: o})
	}
	return out
}

func TestWeightsSumTo100(t *testing.T) {
	sum := 0
	for _, c := range Categories {
		sum += c.Weight
	}
	if sum != 100 {
		t.Fatalf("weights sum to %d", sum)
	}
}

func TestNothingImplementedScoresZero(t *testing.T) {
	r := Compute(nil)
	if r.Total != 0 || r.Level != "Vanilla Arch" {
		t.Fatalf("got %d %q", r.Total, r.Level)
	}
	for _, c := range r.Cats {
		if c.Implemented {
			t.Fatalf("%s reported as implemented", c.Def.Name)
		}
	}
}

func TestPartialScoreIsProportional(t *testing.T) {
	r := Compute([]module.Module{fake{cat: module.CatHyprland, checks: checks(true, true, false, false)}})
	if r.Total != 8 { // 15 * 2/4 = 7.5 -> 8
		t.Fatalf("total %d", r.Total)
	}
}

func TestConsistencyNeedsTwoThemedModules(t *testing.T) {
	one := Compute([]module.Module{fake{cat: module.CatHyprland, checks: checks(true), preset: "a"}})
	if one.Total != 15 {
		t.Fatalf("one module: %d", one.Total)
	}
	same := Compute([]module.Module{
		fake{cat: module.CatHyprland, checks: checks(true), preset: "a"},
		fake{cat: module.CatWaybar, checks: checks(true), preset: "a"},
	})
	if same.Total != 30 { // 15 + 10 + 5
		t.Fatalf("same preset: %d", same.Total)
	}
	mixed := Compute([]module.Module{
		fake{cat: module.CatHyprland, checks: checks(true), preset: "a"},
		fake{cat: module.CatWaybar, checks: checks(true), preset: "b"},
	})
	if mixed.Total >= same.Total {
		t.Fatalf("mixed presets scored %d, same %d", mixed.Total, same.Total)
	}
}

func TestLevels(t *testing.T) {
	cases := map[int]string{
		0: "Vanilla Arch", 10: "Vanilla Arch", 11: "Suspiciously Custom", 25: "Suspiciously Custom",
		26: "Terminal Enjoyer", 40: "Terminal Enjoyer", 41: "Certified Rice Enthusiast",
		60: "Certified Rice Enthusiast", 61: "Lavender Developer", 75: "Lavender Developer",
		76: "Advanced Unixporn Creature", 90: "Advanced Unixporn Creature",
		91: "Senior Femboy Arch", 99: "Senior Femboy Arch", 100: "Ultimate Arch-Uwu Transcendence",
	}
	for p, want := range cases {
		if got := LevelFor(p); got != want {
			t.Errorf("LevelFor(%d) = %q, want %q", p, got, want)
		}
	}
}

func TestConsistencyIsNotInflatedByUnthemedModules(t *testing.T) {
	// two of four applicable modules themed: only half of the 5 points
	r := Compute([]module.Module{
		fake{cat: module.CatHyprland, checks: checks(true), preset: "a"},
		fake{cat: module.CatWaybar, checks: checks(true), preset: "a"},
		fake{cat: module.CatTerminal, checks: checks(true)},
		fake{cat: module.CatApps, checks: checks(true)},
	})
	for _, c := range r.Cats {
		if c.Def.ID == module.CatConsistency && (c.Total != 4 || c.Passed != 2) {
			t.Fatalf("consistency %d/%d, want 2/4", c.Passed, c.Total)
		}
	}
	// an unusable (missing) program does not count against the user
	r = Compute([]module.Module{
		fake{cat: module.CatHyprland, checks: checks(true), preset: "a"},
		fake{cat: module.CatWaybar, checks: checks(true), preset: "a"},
		fake{cat: module.CatTerminal, checks: checks(true), unusable: true},
	})
	for _, c := range r.Cats {
		if c.Def.ID == module.CatConsistency && (c.Total != 2 || c.Passed != 2) {
			t.Fatalf("consistency %d/%d, want 2/2", c.Passed, c.Total)
		}
	}
}

func TestHundredNeedsEverythingAndCleanIsZero(t *testing.T) {
	var full, clean []module.Module
	for _, c := range Categories {
		if c.ID == module.CatConsistency {
			continue
		}
		full = append(full, fake{cat: c.ID, checks: checks(true, true), preset: "p"})
		clean = append(clean, fake{cat: c.ID, checks: checks(false, false)})
	}
	if r := Compute(full); r.Total != 100 {
		t.Fatalf("everything applied: %d, want 100", r.Total)
	}
	if r := Compute(clean); r.Total != 0 {
		t.Fatalf("clean system: %d, want 0", r.Total)
	}
	// one failing check anywhere keeps it below 100
	full[3] = fake{cat: full[3].Category(), checks: checks(true, false), preset: "p"}
	if r := Compute(full); r.Total >= 100 {
		t.Fatalf("a failing check still gave %d", r.Total)
	}
}
