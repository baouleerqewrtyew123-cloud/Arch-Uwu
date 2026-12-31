//go:build linux

package tui

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/femboyness"
)

type femboyScreen struct{ sel int }

func newFemboy() *femboyScreen { return &femboyScreen{} }

func (s *femboyScreen) Update(a *App, ev Event) {
	n := len(a.report.Cats)
	switch e := ev.(type) {
	case KeyEvent:
		switch e.Key {
		case KeyEsc, KeyBackspace:
			a.pop()
		case KeyUp:
			s.sel = (s.sel + n - 1) % n
		case KeyDown, KeyTab:
			s.sel = (s.sel + 1) % n
		case KeyRune:
			switch e.Rune {
			case 'q':
				a.pop()
			case 'k':
				s.sel = (s.sel + n - 1) % n
			case 'j':
				s.sel = (s.sel + 1) % n
			case 'r':
				a.Refresh()
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			s.sel = ((s.sel+e.Wheel)%n + n) % n
		}
	}
}

func (s *femboyScreen) View(a *App) []string {
	acc := a.preset
	rep := a.report
	out := []string{
		" " + paintB(acc.Accent, gradient("Femboyness Breakdown", acc.Accent, acc.Secondary)) +
			paint(pink.Overlay1, " - computed from the real config files"),
		"",
	}

	var body []string
	for i, c := range rep.Cats {
		i, c := i, c
		marker := "  "
		if i == s.sel {
			marker = "▸ "
		}
		var line string
		if !c.Implemented {
			line = paint(pink.Overlay0, marker+pad(c.Def.Name, 20)+" "+strings.Repeat("░", 10)+" "+
				pad("planned", 8))
		} else {
			frac := c.Points / float64(c.Def.Weight)
			name := paint(pink.Text, marker+pad(c.Def.Name, 20))
			if i == s.sel {
				name = paintB(acc.Accent, marker+pad(c.Def.Name, 20))
			}
			line = name + " " + bar(frac, 10, acc.Accent, pink.Surface1) + " " +
				paint(pink.Subtext1, pad(fmt.Sprintf("%.1f/%d", c.Points, c.Def.Weight), 8))
		}
		a.hit(1, 3+i, 42, 1, func(a *App, ev MouseEvent) { s.sel = i })
		body = append(body, line)
	}
	body = append(body, "",
		paintB(pink.Text, fmt.Sprintf(" TOTAL %4d/%d  ", rep.Total, femboyness.Max))+bar(float64(rep.Total)/float64(femboyness.Max), 24, acc.Accent, pink.Surface1),
		" "+paint(acc.Accent, rep.Level),
	)
	if t, name, ok := femboyness.NextLevel(rep.Total); ok {
		body = append(body, paint(pink.Overlay1, fmt.Sprintf(" next: %d%% %s", t, name)))
	}
	left := box("Score", body, 44, acc.Secondary)

	const rw = canvasW - 44 - 1
	right := box("Details", padLines(s.details(a, rw-2), 15), rw, pink.Surface2)
	out = append(out, joinCols(left, right, 44, 1)...)
	out = append(out, "")
	out = append(out, a.mascotFooter("↑/↓ select · r re-scan · Esc back", canvasW))
	return out
}

func (s *femboyScreen) details(a *App, w int) []string {
	rep := a.report
	const maxLines = 15
	if rep.Total == femboyness.Max {
		var out []string
		for _, l := range strings.Split(femboyness.Congrats, "\n") {
			out = append(out, " "+paint(a.preset.Accent, l))
		}
		return out
	}
	if len(rep.Cats) == 0 {
		return []string{" " + paint(pink.Overlay1, "No score yet - press r to re-scan.")}
	}
	if s.sel >= len(rep.Cats) {
		s.sel = len(rep.Cats) - 1
	}
	c := rep.Cats[s.sel]
	out := []string{" " + paintB(pink.Text, c.Def.Name) + paint(pink.Overlay1, fmt.Sprintf("  weight %d%%", c.Def.Weight)), ""}
	if !c.Implemented {
		out = append(out, wrapIndent("Not implemented yet. Until a module exists, this category scores 0.", w-2)...)
		if c.Note != "" {
			out = append(out, "", " "+paint(pink.Yellow, c.Note))
		}
		return out
	}
	if c.Note != "" {
		out = append(out, " "+paint(pink.Yellow, c.Note), "")
	}
	// Many modules do not fit as individual checks: show one line each.
	if len(c.Modules) > 3 {
		for _, m := range c.Modules {
			n := 0
			for _, ch := range m.Checks {
				if ch.OK {
					n++
				}
			}
			mark := paint(pink.Red, "✗ ")
			if n == len(m.Checks) {
				mark = paint(pink.Green, "✓ ")
			}
			out = append(out, " "+mark+paint(pink.Text, pad(m.Module, w-12))+paint(pink.Overlay1, fmt.Sprintf("%d/%d", n, len(m.Checks))))
		}
		if len(out) > maxLines {
			out = append(out[:maxLines-1], " "+paint(pink.Overlay1, "..."))
		}
		return out
	}
	for _, m := range c.Modules {
		for _, ch := range m.Checks {
			if ch.OK {
				out = append(out, " "+paint(pink.Green, "✓ ")+paint(pink.Text, truncate(ch.Name, w-4)))
			} else {
				out = append(out, " "+paint(pink.Red, "✗ ")+paint(pink.Text, truncate(ch.Name, w-4)))
				if ch.Detail != "" {
					out = append(out, "   "+paint(pink.Overlay0, truncate(ch.Detail, w-5)))
				}
			}
		}
	}
	if len(out) > maxLines {
		out = append(out[:maxLines-1], " "+paint(pink.Overlay1, "..."))
	}
	return out
}

func wrapIndent(s string, w int) []string {
	var out []string
	for _, l := range wrap(s, w) {
		out = append(out, " "+paint(pink.Subtext1, l))
	}
	return out
}
