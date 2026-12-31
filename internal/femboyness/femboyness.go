// Package femboyness computes the joke "Femboyness %" score.
//
// The score measures how complete the applied aesthetic is. It is computed
// ONLY from module.Check results, which read the real config files, so:
//   - installed-but-unthemed programs earn nothing;
//   - settings that do not take effect earn nothing;
//   - removing a component's styling lowers the score again.
//
// Categories that no module implements yet score zero and are reported as
// not implemented, so the number never overstates what the tool can do.
package femboyness

import (
	"math"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

// CategoryDef is a scoring bucket.
type CategoryDef struct {
	ID     module.Category
	Name   string
	Weight int
}

// Max is the maximum Femboyness score (1000).
const Max = 1000

// Categories are the buckets and weights; they sum to Max (1000).
var Categories = []CategoryDef{
	{module.CatHyprland, "Hyprland", 150},
	{module.CatWaybar, "Waybar", 100},
	{module.CatTerminal, "Terminal", 150},
	{module.CatGTKQt, "GTK / Qt", 150},
	{module.CatApps, "Application themes", 200},
	{module.CatLogin, "Login screen", 100},
	{module.CatCursor, "Cursor", 50},
	{module.CatWallpapers, "Wallpaper", 50},
	{module.CatConsistency, "Overall consistency", 50},
}

// ModuleChecks is the verified state of one module.
type ModuleChecks struct {
	Module string
	Checks []module.Check
}

// CatScore is the result for one category.
type CatScore struct {
	Def         CategoryDef
	Implemented bool
	Points      float64
	Passed      int
	Total       int
	Modules     []ModuleChecks
	Note        string
}

// Report is the full breakdown.
type Report struct {
	Cats  []CatScore
	Total int // 0..Max (1000)
	Level string
}

// Compute scores the given modules against the real state of the system.
func Compute(mods []module.Module) Report {
	var rep Report
	sum := 0.0
	for _, def := range Categories {
		cs := CatScore{Def: def}
		if def.ID == module.CatConsistency {
			scoreConsistency(&cs, mods)
		} else {
			for _, m := range applicable(mods, def.ID) {
				cs.Implemented = true
				checks := m.Check()
				cs.Modules = append(cs.Modules, ModuleChecks{Module: m.Name(), Checks: checks})
				for _, c := range checks {
					cs.Total++
					if c.OK {
						cs.Passed++
					}
				}
			}
			if cs.Total > 0 {
				cs.Points = float64(def.Weight) * float64(cs.Passed) / float64(cs.Total)
			}
		}
		sum += cs.Points
		rep.Cats = append(rep.Cats, cs)
	}
	rep.Total = int(math.Round(sum))
	if rep.Total > Max {
		rep.Total = Max
	}
	rep.Level = LevelFor(rep.Total)
	return rep
}

// applicable returns the modules of a category that count for the score.
// A program that is missing here (not installed, or not set up) cannot be
// themed, so it is left out as long as another module of the category can be.
// If none can, all of them stay and the category scores what it really has: 0.
func applicable(mods []module.Module, cat module.Category) []module.Module {
	var all, usable []module.Module
	for _, m := range mods {
		if m.Category() != cat {
			continue
		}
		all = append(all, m)
		if m.Detect().Usable() {
			usable = append(usable, m)
		}
	}
	if len(usable) > 0 {
		return usable
	}
	return all
}

// scoreConsistency rewards ALL applicable themed modules agreeing on one
// preset. The denominator is every module that can show a preset on this
// system (usable, and not a NoPalette one such as the cursor), not only the
// ones already themed, so applying two modules out of twenty does not earn
// the points. It needs at least two such modules.
func scoreConsistency(cs *CatScore, mods []module.Module) {
	var all, usable []module.Module
	for _, m := range mods {
		if _, ok := m.(module.Themed); !ok {
			continue
		}
		if u, ok := m.(interface{ UsesPalette() bool }); ok && !u.UsesPalette() {
			continue
		}
		all = append(all, m)
		if m.Detect().Usable() {
			usable = append(usable, m)
		}
	}
	eligible := usable
	if len(eligible) == 0 {
		eligible = all
	}
	cs.Implemented = len(eligible) >= 2
	if !cs.Implemented {
		cs.Note = "needs at least two themed modules"
		return
	}
	counts := map[string]int{}
	for _, m := range eligible {
		if p := m.(module.Themed).Preset(); p != "" {
			counts[p]++
		}
	}
	best := 0
	for _, n := range counts {
		if n > best {
			best = n
		}
	}
	cs.Total = len(eligible)
	cs.Passed = best
	cs.Points = float64(cs.Def.Weight) * float64(best) / float64(len(eligible))
}

// LevelFor returns the joke level for a percentage.
func LevelFor(p int) string {
	switch {
	case p <= 100:
		return "Vanilla Arch"
	case p <= 250:
		return "Suspiciously Custom"
	case p <= 400:
		return "Terminal Enjoyer"
	case p <= 600:
		return "Certified Rice Enthusiast"
	case p <= 750:
		return "PinkDark Developer"
	case p <= 900:
		return "Advanced Unixporn Creature"
	case p < 1000:
		return "Senior Femboy Arch"
	default:
		return "Ultimate Arch-Uwu Transcendence"
	}
}

// NextLevel returns the threshold and name of the next level, ok=false at Max.
func NextLevel(p int) (threshold int, name string, ok bool) {
	for _, t := range []int{110, 260, 410, 610, 760, 910, 1000} {
		if p < t {
			return t, LevelFor(t), true
		}
	}
	return 0, "", false
}

// Congrats is shown when the score reaches Max.
const Congrats = `   /\_/\
  ( ^.^ )
   > ^ <

Congratulations!

Your Arch Linux has reached maximum aesthetic.

You no longer use your computer.

You configure it.

I use Arch btw.

nya~ 💜`
