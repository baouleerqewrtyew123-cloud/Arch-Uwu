//go:build linux

package tui

import (
	"fmt"
	"path/filepath"

	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// themesScreen lists a set of themed modules. Row 0 picks the preset, then
// each module with its options, and the last row applies several at once.
type themesScreen struct {
	title, sub string
	list       []*themed.Module
	toggle     bool // modules can be excluded from "apply selected"
	off        map[string]bool
	sel, top   int
	rev        int
	st         []themeState
}

const themeRows = 14

type themeState struct {
	det    module.Detection
	checks []module.Check
	plan   []module.Change
	preset string
	err    error
}

func newThemes(a *App) *themesScreen {
	s := &themesScreen{title: "Terminal / Bar / Launcher", sub: "Kitty, Fish, Fastfetch, Waybar, Rofi", list: a.reg.Themed}
	s.reload(a)
	return s
}

func newDesktopThemes(a *App) *themesScreen {
	s := &themesScreen{title: "GTK / Qt / Desktop", sub: "space include · x remove theme", list: a.reg.Desktop,
		toggle: true, off: map[string]bool{}}
	s.reload(a)
	return s
}

func newAppThemes(a *App) *themesScreen {
	s := &themesScreen{title: "Application Themes", sub: "space include · x remove theme", list: a.reg.Apps,
		toggle: true, off: map[string]bool{}}
	s.reload(a)
	return s
}

func (s *themesScreen) reload(a *App) {
	s.rev = a.rev
	s.st = s.st[:0]
	for _, m := range s.list {
		plan, err := m.Plan()
		s.st = append(s.st, themeState{m.Detect(), m.Check(), plan, m.Preset(), err})
	}
}

func (s *themesScreen) mods(a *App) []module.Module {
	var out []module.Module
	for _, m := range s.list {
		if !s.off[m.ID()] {
			out = append(out, m)
		}
	}
	return out
}

// trow is one selectable row: the preset, a module, one option of a module,
// or "apply all". Options are listed right under their module.
type trow struct {
	kind byte // 'p' preset, 'm' module, 'o' option, 'a' apply all
	mod  int  // index into themesScreen.list
	key  string
}

func (s *themesScreen) layout(a *App) []trow {
	rows := []trow{{kind: 'p'}}
	for i, m := range s.list {
		rows = append(rows, trow{kind: 'm', mod: i})
		for _, o := range m.Options() {
			rows = append(rows, trow{kind: 'o', mod: i, key: o.Key})
		}
	}
	return append(rows, trow{kind: 'a'})
}

func (s *themesScreen) rows(a *App) int { return len(s.layout(a)) }

func (s *themesScreen) cyclePreset(a *App, dir int) {
	idx := 0
	for i, p := range palette.Presets {
		if p.ID == a.reg.PresetID {
			idx = i
		}
	}
	n := len(palette.Presets)
	a.reg.SetPreset(palette.Presets[((idx+dir)%n+n)%n].ID)
	s.reload(a)
}

func (s *themesScreen) apply(a *App, mods []module.Module, title string) {
	plans, skipped, err := engine.Plans(mods)
	switch {
	case err != nil:
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
	case len(plans) == 0:
		a.info("Nothing to do", append([]string{"Already up to date (or not available):"}, skippedLines(skipped)...), mocha.Blue)
	default:
		body := append([]string{"These files will be changed. They are backed up first:", ""}, a.planLines(plans)...)
		body = append(body, skippedLines(skipped)...)
		a.confirm(title, body, "Apply", func(a *App) {
			a.runPlanSet(title, "theme: "+title, true, plans, skipped)
		})
	}
}

func (s *themesScreen) cycleOpt(a *App, r trow, dir int) {
	s.list[r.mod].CycleOpt(r.key, dir)
	s.reload(a)
}

// horizontal handles ←/→ (and clicks) on preset and option rows.
func (s *themesScreen) horizontal(a *App, dir int) {
	switch r := s.layout(a)[s.sel]; r.kind {
	case 'p':
		s.cyclePreset(a, dir)
	case 'o':
		s.cycleOpt(a, r, dir)
	}
}

func (s *themesScreen) activate(a *App, i int) {
	r := s.layout(a)[i]
	switch r.kind {
	case 'p':
		s.cyclePreset(a, 1)
	case 'o':
		s.cycleOpt(a, r, 1)
	case 'm':
		m := s.list[r.mod]
		s.apply(a, []module.Module{m}, "Apply "+m.Name())
	default:
		s.apply(a, s.mods(a), "Apply all themes")
	}
}

// include toggles whether the selected module takes part in "apply selected".
func (s *themesScreen) include(a *App) {
	r := s.layout(a)[s.sel]
	if !s.toggle || (r.kind != 'm' && r.kind != 'o') {
		return
	}
	id := s.list[r.mod].ID()
	s.off[id] = !s.off[id]
}

// remove takes the theme of the selected module off again, after confirmation.
func (s *themesScreen) remove(a *App) {
	r := s.layout(a)[s.sel]
	if r.kind != 'm' && r.kind != 'o' {
		return
	}
	m := s.list[r.mod]
	mods := []module.Module{m}
	plans, err := engine.RemovePlans(mods)
	switch {
	case err != nil:
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
	case len(plans) == 0:
		a.info("Nothing to remove", []string{"arch-uwu has not changed anything for " + m.Name() + "."}, mocha.Blue)
	default:
		body := append([]string{"Remove the arch-uwu theme from " + m.Name() + ". A backup is made first:", ""}, a.planLines(plans)...)
		a.confirm("Remove "+m.Name()+" theme", body, "Remove", func(a *App) {
			a.runPlanSet("Removing theme", "remove theme: "+m.Name(), false, plans, nil)
		})
	}
}

func (s *themesScreen) move(a *App, d int) {
	n := s.rows(a)
	s.sel = ((s.sel+d)%n + n) % n
}

func (s *themesScreen) Update(a *App, ev Event) {
	switch e := ev.(type) {
	case KeyEvent:
		switch e.Key {
		case KeyEsc, KeyBackspace:
			a.pop()
		case KeyUp:
			s.move(a, -1)
		case KeyDown, KeyTab:
			s.move(a, 1)
		case KeyLeft:
			s.horizontal(a, -1)
		case KeyRight:
			s.horizontal(a, 1)
		case KeyEnter:
			s.activate(a, s.sel)
		case KeyRune:
			switch e.Rune {
			case ' ':
				s.include(a)
			case 'x':
				s.remove(a)
			case 'q':
				a.pop()
			case 'k':
				s.move(a, -1)
			case 'j':
				s.move(a, 1)
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			s.move(a, e.Wheel)
		}
	}
}

func (s *themesScreen) View(a *App) []string {
	if s.rev != a.rev {
		s.reload(a)
	}
	acc := a.preset
	cur, _ := palette.ByID(a.reg.PresetID)
	out := []string{
		" " + paintB(acc.Accent, gradient(s.title, acc.Accent, acc.Secondary)) +
			paint(mocha.Overlay1, " - "+s.sub),
		"",
	}
	var rows []string
	label := func(i int, text string) string {
		if i == s.sel {
			return paintB(acc.Accent, "▸ "+text)
		}
		return paint(mocha.Text, "  "+text)
	}
	layout := s.layout(a)
	for i, r := range layout {
		switch r.kind {
		case 'p':
			rows = append(rows, label(i, fmt.Sprintf("Preset  ‹ %s ›", pad(cur.Name, 14))))
			rows = append(rows, paint(mocha.Surface2, " "+fmt.Sprintf("%36s", "")))
		case 'm':
			m, st := s.list[r.mod], s.st[r.mod]
			state := paint(mocha.Overlay0, "not installed")
			switch {
			case !st.det.Installed:
			case !st.det.ConfigFound:
				state = paint(mocha.Overlay0, "unavailable")
			case st.preset != "" && len(st.plan) == 0:
				state = paint(mocha.Green, "✓ themed")
			case st.err != nil:
				state = paint(mocha.Red, "error")
			default:
				state = paint(mocha.Yellow, "not applied")
			}
			name := m.Name()
			if s.toggle {
				mark := "[x] "
				if s.off[m.ID()] {
					mark = "[ ] "
				}
				name = mark + name
			}
			rows = append(rows, label(i, pad(name, 21))+" "+state)
		case 'o':
			m := s.list[r.mod]
			rows = append(rows, label(i, fmt.Sprintf("  %s ‹ %s ›", pad(optLabel(m, r.key), 10), pad(optValueLabel(m, r.key), 16))))
		default:
			if s.toggle {
				rows = append(rows, label(i, "[Apply selected]"))
			} else {
				rows = append(rows, label(i, "[Apply all]"))
			}
		}
	}
	// rows has one extra line (the spacer under the preset row); scroll so
	// that the selection stays inside the box.
	line := func(i int) int {
		if i > 0 {
			return i + 1
		}
		return i
	}
	if l := line(s.sel); l < s.top {
		s.top = l
	} else if l >= s.top+themeRows {
		s.top = l - themeRows + 1
	}
	for i := range layout {
		i := i
		l := line(i) - s.top
		if l < 0 || l >= themeRows {
			continue
		}
		a.hit(1, 3+l, 38, 1, func(a *App, ev MouseEvent) {
			if ev.Wheel != 0 {
				s.move(a, ev.Wheel)
				return
			}
			s.sel = i
			s.activate(a, i)
		})
	}
	title := "Modules"
	if len(rows) > themeRows {
		title = fmt.Sprintf("Modules %d/%d", s.sel+1, len(layout))
	}
	visible := rows[s.top:]
	if len(visible) > themeRows { // never draw past the box: the canvas is only 24 lines tall
		visible = visible[:themeRows]
	}
	left := box(title, padLines(visible, themeRows), 40, cur.Secondary)

	const rw = canvasW - 40 - 1
	var det []string
	if r := layout[s.sel]; r.kind == 'm' || r.kind == 'o' {
		st := s.st[r.mod]
		m := s.list[r.mod]
		det = append(det, " "+paintB(mocha.Text, m.Name()))
		if !st.det.Usable() || st.err != nil {
			note := st.det.Note
			if st.err != nil {
				note = st.err.Error()
			}
			det = append(det, "")
			for _, l := range wrap(note, rw-4) {
				det = append(det, " "+paint(mocha.Yellow, l))
			}
		}
		if m.ID() == "firefox" && st.det.Usable() {
			det = append(det, " "+paint(mocha.Peach, "Restart Firefox after applying."))
		}
		for _, c := range st.checks {
			mark := paint(mocha.Red, "✗ ")
			if c.OK {
				mark = paint(mocha.Green, "✓ ")
			}
			det = append(det, " "+mark+paint(mocha.Text, truncate(c.Name, rw-5)))
		}
		if m.ID() == "waybar" && m.Opt("layout") != "keep" {
			det = append(det, "", " "+paint(mocha.Peach, "A layout replaces your Waybar"), " "+paint(mocha.Peach, "config (copy kept, backed up)."))
		}
		if len(st.plan) > 0 {
			det = append(det, "", " "+paint(mocha.Overlay1, "Apply would change:"))
			for _, c := range st.plan {
				det = append(det, " "+paint(mocha.Text, "• "+filepath.Base(c.Path))+" "+paint(mocha.Overlay1, truncate(c.Desc, 22)))
			}
		}
	} else if layout[s.sel].kind == 'p' {
		det = []string{" " + paint(mocha.Subtext1, "Colors for every module below."), " " + paint(mocha.Subtext1, "←/→ changes the preset."),
			"", " " + paint(mocha.Overlay1, "Hyprland has its own preset"), " " + paint(mocha.Overlay1, "(Desktop Customization).")}
	} else {
		det = []string{" " + paint(mocha.Subtext1, "Apply every installed module"), " " + paint(mocha.Subtext1, "with one backup + one prompt.")}
	}
	if len(det) > themeRows {
		det = append(det[:themeRows-1], " "+paint(mocha.Overlay1, "..."))
	}
	out = append(out, joinCols(left, box("Details", padLines(det, themeRows), rw, mocha.Surface2), 40, 1)...)
	out = append(out, "", a.mascotFooter("↑/↓ select · ←/→ change · Enter apply · Esc back", canvasW))
	return out
}

func optLabel(m interface {
	Options() []themed.Option
}, key string) string {
	for _, o := range m.Options() {
		if o.Key == key {
			return o.Label
		}
	}
	return key
}

func optValueLabel(m interface {
	Options() []themed.Option
	Opt(string) string
}, key string) string {
	cur := m.Opt(key)
	for _, o := range m.Options() {
		if o.Key == key {
			for _, v := range o.Values {
				if v.ID == cur {
					return v.Label
				}
			}
		}
	}
	return cur
}
