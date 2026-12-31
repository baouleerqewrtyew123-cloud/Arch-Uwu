//go:build linux

package tui

import (
	"fmt"
	"path/filepath"

	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/pinkdark"
	"github.com/arch-uwu/arch-uwu/internal/registry"
)

// themesScreen lists a group of PinkDark modules. Enter applies the selected
// module (or every module in the group when the last row is selected).
type themesScreen struct {
	title, sub string
	mods       []module.Module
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

func newThemes(a *App, g registry.Group) *themesScreen {
	s := &themesScreen{title: g.Title, sub: g.Sub, mods: g.Modules}
	s.reload(a)
	return s
}

func (s *themesScreen) reload(a *App) {
	s.rev = a.rev
	s.st = s.st[:0]
	for _, m := range s.mods {
		plan, err := m.Plan()
		preset := ""
		if t, ok := m.(module.Themed); ok {
			preset = t.Preset()
		}
		s.st = append(s.st, themeState{det: m.Detect(), checks: m.Check(), plan: plan, preset: preset, err: err})
	}
}

func (s *themesScreen) rows() int { return len(s.mods) + 1 } // modules + "Apply all"

func (s *themesScreen) move(d int) {
	n := s.rows()
	s.sel = ((s.sel+d)%n + n) % n
}

func (s *themesScreen) apply(a *App, mods []module.Module, title string) {
	plans, skipped, err := engine.Plans(mods)
	switch {
	case err != nil:
		a.info("Error", wrap(err.Error(), 66), pink.Red)
	case len(plans) == 0:
		a.info("Nothing to do", append([]string{"Already up to date (or not available):"}, skippedLines(skipped)...), pink.Blue)
	default:
		body := append([]string{"These files will be changed. They are backed up first:", ""}, a.planLines(plans)...)
		body = append(body, skippedLines(skipped)...)
		a.confirm(title, body, "Apply", func(a *App) {
			a.runPlanSet(title, "apply: "+title, true, plans, skipped)
		})
	}
}

func (s *themesScreen) activate(a *App, i int) {
	if i < 0 || i >= len(s.mods) {
		s.apply(a, s.mods, "Apply all: "+s.title)
		return
	}
	m := s.mods[i]
	s.apply(a, []module.Module{m}, "Apply "+m.Name())
}

func (s *themesScreen) Update(a *App, ev Event) {
	switch e := ev.(type) {
	case KeyEvent:
		switch e.Key {
		case KeyEsc, KeyBackspace:
			a.pop()
		case KeyUp:
			s.move(-1)
		case KeyDown, KeyTab:
			s.move(1)
		case KeyEnter:
			s.activate(a, s.sel)
		case KeyRune:
			switch e.Rune {
			case 'q':
				a.pop()
			case 'k':
				s.move(-1)
			case 'j':
				s.move(1)
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			s.move(e.Wheel)
		}
	}
}

func (s *themesScreen) View(a *App) []string {
	if s.rev != a.rev {
		s.reload(a)
	}
	acc := a.preset
	out := []string{
		" " + paintB(acc.Accent, gradient(s.title, acc.Accent, acc.Secondary)) +
			paint(pink.Overlay1, " - "+s.sub),
		"",
	}
	label := func(i int, text string) string {
		if i == s.sel {
			return paintB(acc.Accent, "▸ "+text)
		}
		return paint(pink.Text, "  "+text)
	}

	var rows []string
	for i, m := range s.mods {
		st := s.st[i]
		state := paint(pink.Overlay0, "not installed")
		switch {
		case !st.det.Installed:
		case !st.det.ConfigFound:
			state = paint(pink.Overlay0, "unavailable")
		case st.err != nil:
			state = paint(pink.Red, "error")
		case st.preset == pinkdark.PresetID && len(st.plan) == 0:
			state = paint(pink.Green, "✓ applied")
		default:
			state = paint(pink.Yellow, "not applied")
		}
		rows = append(rows, label(i, pad(m.Name(), 21))+" "+state)
	}
	rows = append(rows, label(len(s.mods), "[Apply all]"))

	// Scroll so that the selection stays inside the box.
	if s.sel < s.top {
		s.top = s.sel
	} else if s.sel >= s.top+themeRows {
		s.top = s.sel - themeRows + 1
	}
	for i := range rows {
		i := i
		l := i - s.top
		if l < 0 || l >= themeRows {
			continue
		}
		a.hit(1, 3+l, 38, 1, func(a *App, ev MouseEvent) {
			if ev.Wheel != 0 {
				s.move(ev.Wheel)
				return
			}
			s.sel = i
			s.activate(a, i)
		})
	}
	title := "Modules"
	if len(rows) > themeRows {
		title = fmt.Sprintf("Modules %d/%d", s.sel+1, len(rows))
	}
	visible := rows[s.top:]
	if len(visible) > themeRows {
		visible = visible[:themeRows]
	}
	left := box(title, padLines(visible, themeRows), 40, acc.Secondary)

	const rw = canvasW - 40 - 1
	var det []string
	if s.sel >= 0 && s.sel < len(s.mods) {
		st := s.st[s.sel]
		m := s.mods[s.sel]
		det = append(det, " "+paintB(pink.Text, m.Name()))
		if !st.det.Usable() || st.err != nil {
			note := st.det.Note
			if st.err != nil {
				note = st.err.Error()
			}
			det = append(det, "")
			for _, l := range wrap(note, rw-4) {
				det = append(det, " "+paint(pink.Yellow, l))
			}
		}
		if m.ID() == "firefox" && st.det.Usable() {
			det = append(det, " "+paint(pink.Peach, "Restart Firefox after applying."))
		}
		det = append(det, "")
		for _, c := range st.checks {
			mark := paint(pink.Red, "✗ ")
			if c.OK {
				mark = paint(pink.Green, "✓ ")
			}
			det = append(det, " "+mark+paint(pink.Text, truncate(c.Name, rw-5)))
			if c.Detail != "" && !c.OK {
				det = append(det, "   "+paint(pink.Overlay0, truncate(c.Detail, rw-6)))
			}
		}
		if len(st.plan) > 0 {
			det = append(det, "", " "+paint(pink.Overlay1, "Apply would change:"))
			for _, c := range st.plan {
				det = append(det, " "+paint(pink.Text, "• "+filepath.Base(c.Path))+" "+paint(pink.Overlay1, truncate(c.Desc, 22)))
			}
		}
	} else {
		det = []string{
			" " + paint(pink.Subtext1, "Apply every installed PinkDark config"),
			" " + paint(pink.Subtext1, "in this group with one backup and one prompt."),
		}
	}
	if len(det) > themeRows {
		det = append(det[:themeRows-1], " "+paint(pink.Overlay1, "..."))
	}
	out = append(out, joinCols(left, box("Details", padLines(det, themeRows), rw, pink.Surface2), 40, 1)...)
	out = append(out, "", a.mascotFooter("↑/↓ select · Enter apply · Esc back", canvasW))
	return out
}
