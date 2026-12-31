//go:build linux

package tui

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/apps"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
)

// appsScreen is the Applications tab: install/remove the user's daily
// programs and apply their PinkDark config.
type appsScreen struct {
	sel, top int
	rev      int
	entries  []*apps.Entry
	st       []appState
}

type appState struct {
	installed bool
	plans     []engine.Plan
	skipped   map[string]string
	applied   bool
	planErr   error
}

const appsRows = 14

func newAppsScreen(a *App) *appsScreen {
	s := &appsScreen{entries: a.reg.Apps}
	s.reload(a)
	return s
}

func (s *appsScreen) reload(a *App) {
	s.rev = a.rev
	s.st = s.st[:0]
	for _, e := range s.entries {
		st := appState{installed: e.Installed()}
		if len(e.Modules) > 0 {
			plans, skipped, err := engine.Plans(e.Modules)
			st.plans, st.skipped, st.planErr = plans, skipped, err
			applied := len(skipped) == 0 && err == nil && len(plans) == 0
			for _, m := range e.Modules {
				if _, ok := m.(module.Themed); !ok || !isApplied(m) {
					applied = false
				}
			}
			st.applied = applied
		}
		s.st = append(s.st, st)
	}
}

func (s *appsScreen) move(d int) {
	if len(s.entries) == 0 {
		return
	}
	n := len(s.entries)
	s.sel = ((s.sel+d)%n + n) % n
}

func (s *appsScreen) Update(a *App, ev Event) {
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

func (s *appsScreen) activate(a *App, i int) {
	if i < 0 || i >= len(s.entries) {
		return
	}
	e, st := s.entries[i], s.st[i]
	if e.Kind == apps.KindRemove {
		if !st.installed {
			a.info("Not installed", []string{e.Name + ": package " + e.Pkg + " is not installed."}, pink.Blue)
			return
		}
		body := []string{
			"Remove the package " + e.Pkg + "?",
			"",
			"Command: " + e.CommandString(),
			"",
			"Neovim stays installed; only the old vim package is removed.",
		}
		a.confirm("Remove Vim", body, "Remove", func(a *App) {
			s.runPackage(a, e, "Removing "+e.Name)
		})
		return
	}
	if !st.installed {
		body := []string{
			"Install " + e.Name + " (" + e.Pkg + ")?",
			"",
			"Command: " + e.CommandString(),
		}
		if len(e.Modules) > 0 {
			body = append(body, "", "After installing, the PinkDark config will be applied.")
		}
		a.confirm("Install "+e.Name, body, "Install", func(a *App) {
			s.runPackage(a, e, "Installing "+e.Name)
		})
		return
	}
	if len(e.Modules) > 0 {
		s.applyModules(a, e)
		return
	}
	a.info(e.Name, []string{
		e.Name + " is already installed.",
		"PinkDark: " + e.Theme,
	}, pink.Blue)
}

// runPackage authenticates sudo once, runs the package command in the
// background and reloads the Applications tab when it finishes.
func (s *appsScreen) runPackage(a *App, e *apps.Entry, title string) {
	if err := a.elevate(); err != nil {
		a.info("Nothing was changed", append(wrap(err.Error(), 66), "", "No file was written."), pink.Red)
		return
	}
	argv := e.Command()
	a.async(title, func(p engine.Progress) func(*App) {
		out, err := exec.Command(argv[0], argv[1:]...).CombinedOutput()
		return func(a *App) {
			s.reload(a)
			if err != nil {
				body := append([]string{"Command: " + strings.Join(argv, " "), "Error: " + err.Error()}, tailLines(string(out), 8)...)
				for i, l := range body {
					body[i] = truncate(l, 66)
				}
				a.info("Command failed", body, pink.Red)
				return
			}
			if e.Kind == apps.KindRemove || len(e.Modules) == 0 {
				a.info("Done", []string{e.Name + " finished.", "PinkDark: " + e.Theme}, pink.Green)
				return
			}
			s.applyModules(a, e)
		}
	})
}

func (s *appsScreen) applyModules(a *App, e *apps.Entry) {
	plans, skipped, err := engine.Plans(e.Modules)
	if err != nil {
		a.info("Error", wrap(err.Error(), 66), pink.Red)
		return
	}
	if len(plans) == 0 {
		if len(skipped) > 0 {
			body := append([]string{"PinkDark config is not applied:"}, skippedLines(skipped)...)
			a.info("Unavailable", body, pink.Yellow)
			return
		}
		a.info("PinkDark", []string{e.Name + " already uses the PinkDark config."}, pink.Green)
		return
	}
	body := append([]string{"These files will be changed. They are backed up first:", ""}, a.planLines(plans)...)
	body = append(body, skippedLines(skipped)...)
	a.confirm("Apply PinkDark: "+e.Name, body, "Apply", func(a *App) {
		a.runPlanSet("Apply PinkDark: "+e.Name, "apply: "+e.Name, true, plans, skipped)
	})
}

func tailLines(s string, n int) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return lines
}

func (s *appsScreen) View(a *App) []string {
	if s.rev != a.rev {
		s.reload(a)
	}
	acc := a.preset
	out := []string{
		" " + paintB(acc.Accent, gradient("Applications", acc.Accent, acc.Secondary)) +
			paint(pink.Overlay1, " - install / remove my daily programs (PinkDark)"),
		"",
	}

	label := func(i int, text string) string {
		if i == s.sel {
			return paintB(acc.Accent, "▸ "+text)
		}
		return paint(pink.Text, "  "+text)
	}
	var rows []string
	for i, e := range s.entries {
		st := s.st[i]
		status := paint(pink.Overlay1, "not installed")
		if st.installed {
			status = paint(pink.Green, "installed")
		}
		rows = append(rows, label(i, pad(e.Name, 22))+" "+status)
	}
	if s.sel < s.top {
		s.top = s.sel
	} else if s.sel >= s.top+appsRows {
		s.top = s.sel - appsRows + 1
	}
	for i := range rows {
		i := i
		l := i - s.top
		if l < 0 || l >= appsRows {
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
	title := "Programs"
	if len(rows) > appsRows {
		title = fmt.Sprintf("Programs %d/%d", s.sel+1, len(rows))
	}
	visible := rows[s.top:]
	if len(visible) > appsRows {
		visible = visible[:appsRows]
	}
	left := box(title, padLines(visible, appsRows), 40, acc.Secondary)

	const rw = canvasW - 40 - 1
	var det []string
	if s.sel >= 0 && s.sel < len(s.entries) {
		e, st := s.entries[s.sel], s.st[s.sel]
		state := paint(pink.Yellow, "not installed")
		if st.installed {
			state = paint(pink.Green, "installed")
		}
		det = append(det, " "+paintB(pink.Text, e.Name)+"  "+state)
		if e.Desc != "" {
			det = append(det, " "+paint(pink.Subtext1, truncate(e.Desc, rw-4)))
		}
		src := "repo"
		if e.AUR {
			src = "AUR (yay)"
		}
		det = append(det, " "+paint(pink.Overlay1, "Package: ")+paint(pink.Text, e.Pkg)+paint(pink.Overlay1, " ("+src+")"))
		det = append(det, " "+paint(pink.Overlay1, "PinkDark: ")+paint(pink.Text, e.Theme))
		det = append(det, "")
		for _, l := range wrap("Command: "+e.CommandString(), rw-4) {
			det = append(det, " "+paint(pink.Overlay0, l))
		}
		det = append(det, "")
		if len(e.Modules) > 0 {
			for _, m := range e.Modules {
				mark := paint(pink.Red, "✗ ")
				if isApplied(m) {
					mark = paint(pink.Green, "✓ ")
				}
				det = append(det, " "+mark+paint(pink.Text, m.Name())+" "+paint(pink.Overlay1, "PinkDark"))
			}
			if st.planErr != nil {
				det = append(det, " "+paint(pink.Red, truncate(st.planErr.Error(), rw-4)))
			}
			for id, why := range st.skipped {
				det = append(det, " "+paint(pink.Yellow, truncate(id+": "+why, rw-4)))
			}
			if len(st.plans) > 0 {
				det = append(det, "", " "+paint(pink.Overlay1, "Apply would change:"))
				for _, p := range st.plans {
					for _, c := range p.Changes {
						det = append(det, " "+paint(pink.Text, "• "+truncate(shortPath(c.Path, a.home), rw-9))+" "+paint(pink.Overlay1, c.Desc))
					}
				}
			}
		} else {
			det = append(det, " "+paint(pink.Subtext1, "PinkDark: "+e.Theme+" theme"))
			det = append(det, " "+paint(pink.Overlay1, "applied through the KDE / Qt or GTK module"))
		}
		if e.Kind == apps.KindRemove {
			det = append(det, "", " "+paint(pink.Yellow, "Enter removes the package from the system."))
		}
	} else {
		det = []string{" " + paint(pink.Subtext1, "Select a program.")}
	}
	if len(det) > appsRows {
		det = append(det[:appsRows-1], " "+paint(pink.Overlay1, "..."))
	}
	out = append(out, joinCols(left, box("Details", padLines(det, appsRows), rw, pink.Surface2), 40, 1)...)
	out = append(out, "", a.mascotFooter("↑/↓ select · Enter install/apply/remove · Esc back", canvasW))
	return out
}
