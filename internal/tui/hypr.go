//go:build linux

package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/hyprland"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

type hyprRow struct {
	field   *hyprland.Field // nil for actions
	action  string          // "preview" | "revert" | "apply"
	label   string
	enabled bool
}

type hyprScreen struct {
	sel     int
	rev     int
	fields  []hyprland.Field
	anim    bool // the Animation Settings screen: same module, other rows
	plan    []module.Change
	planErr error
}

func newHypr(a *App) *hyprScreen { return newHyprKind(a, false) }

// newAnim opens the animation manager. It edits the SAME hyprland module
// (one writer of animation rules), only with its own rows.
func newAnim(a *App) *hyprScreen { return newHyprKind(a, true) }

func newHyprKind(a *App, anim bool) *hyprScreen {
	a.reg.Hyprland.Refresh()
	s := &hyprScreen{fields: hyprland.Fields(&a.reg.Hyprland.S), anim: anim}
	if anim {
		s.fields = hyprland.AnimFields(&a.reg.Hyprland.S)
	}
	s.refreshPlan(a)
	s.rev = a.rev
	return s
}

func (s *hyprScreen) refreshPlan(a *App) {
	s.plan, s.planErr = a.reg.Hyprland.Plan()
}

func (s *hyprScreen) rows(a *App) []hyprRow {
	var rows []hyprRow
	for i := range s.fields {
		rows = append(rows, hyprRow{field: &s.fields[i], label: s.fields[i].Label, enabled: true})
	}
	return append(rows,
		hyprRow{action: "preview", label: "Preview Changes", enabled: a.hyprDet.Running},
		hyprRow{action: "revert", label: "Revert Preview", enabled: a.hyprDet.Running},
		hyprRow{action: "apply", label: "Apply to config", enabled: a.hyprDet.Usable()},
	)
}

func (s *hyprScreen) move(a *App, dir int) {
	rows := s.rows(a)
	for i := 1; i <= len(rows); i++ {
		n := ((s.sel+dir*i)%len(rows) + len(rows)) % len(rows)
		if rows[n].enabled {
			s.sel = n
			return
		}
	}
}

func (s *hyprScreen) adjust(a *App, idx, dir int) {
	rows := s.rows(a)
	if idx < 0 || idx >= len(rows) || rows[idx].field == nil {
		return
	}
	rows[idx].field.Adjust(dir)
	a.reg.Hyprland.S.Clamp()
	s.refreshPlan(a)
}

func (s *hyprScreen) run(a *App, idx int) {
	rows := s.rows(a)
	if idx < 0 || idx >= len(rows) || !rows[idx].enabled {
		return
	}
	switch rows[idx].action {
	case "preview":
		a.async("Applying preview to the running session", func(p engine.Progress) func(*App) {
			err := a.reg.Hyprland.Preview(context.Background())
			return func(a *App) {
				if err != nil {
					a.info("Preview failed", wrap(err.Error(), 66), mocha.Red)
					return
				}
				a.info("Preview applied", []string{
					"The settings are live in your session, but NOT saved.",
					"Use Revert Preview to undo, or Apply to config to keep them.",
				}, mocha.Green)
			}
		})
	case "revert":
		a.async("Reverting preview", func(p engine.Progress) func(*App) {
			err := a.reg.Hyprland.RevertPreview(context.Background())
			return func(a *App) {
				if err != nil {
					a.info("Revert failed", wrap(err.Error(), 66), mocha.Red)
					return
				}
				a.info("Preview reverted", []string{"Hyprland re-read your saved config."}, mocha.Blue)
			}
		})
	case "apply":
		s.refreshPlan(a)
		if s.planErr != nil {
			a.info("Cannot apply", wrap(s.planErr.Error(), 66), mocha.Red)
			return
		}
		if len(s.plan) == 0 {
			a.info("Nothing to do", []string{"The config on disk already matches these settings."}, mocha.Blue)
			return
		}
		body := []string{"These files will be changed. They are backed up first:", ""}
		for _, c := range s.plan {
			body = append(body, fmt.Sprintf("• %s  (%s)", shortPath(c.Path, a.home), c.Desc))
		}
		a.confirm("Apply Hyprland "+s.what(), body, "Apply", func(a *App) {
			a.runPlans("Applying Hyprland "+s.what(), "hyprland "+s.what(), true, func() ([]engine.Plan, map[string]string, error) {
				return engine.Plans([]module.Module{a.reg.Hyprland})
			})
		})
	}
}

func (s *hyprScreen) what() string {
	if s.anim {
		return "animations"
	}
	return "settings"
}

func (s *hyprScreen) Update(a *App, ev Event) {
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
			s.adjust(a, s.sel, -1)
		case KeyRight:
			s.adjust(a, s.sel, 1)
		case KeyEnter:
			s.run(a, s.sel)
		case KeyRune:
			switch e.Rune {
			case 'q':
				a.pop()
			case 'k':
				s.move(a, -1)
			case 'j':
				s.move(a, 1)
			case 'h':
				s.adjust(a, s.sel, -1)
			case 'l':
				s.adjust(a, s.sel, 1)
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			s.move(a, e.Wheel)
		}
	}
}

const hyprPanelW = 42

func (s *hyprScreen) View(a *App) []string {
	if s.rev != a.rev { // an apply/restore changed the files on disk
		s.refreshPlan(a)
		s.rev = a.rev
	}
	acc := a.preset
	st := a.reg.Hyprland.S
	cur, _ := palette.ByID(st.Preset)

	out := []string{
		" " + paintB(acc.Accent, gradient(s.title(), acc.Accent, acc.Secondary)) +
			paint(mocha.Overlay1, " › Hyprland"),
		"",
	}

	// Left: editable rows.
	rows := s.rows(a)
	var body []string
	const rowTop = 3 // canvas y of the first row
	for i, r := range rows {
		i, r := i, r
		marker := "  "
		if i == s.sel {
			marker = "▸ "
		}
		var line string
		switch {
		case r.field != nil:
			val := center(r.field.Display(), 15)
			line = marker + pad(r.label, 17) + " ‹ " + val + " ›"
			if i == s.sel {
				line = paintB(cur.Accent, marker+pad(r.label, 17)) + " " + paint(mocha.Subtext0, "‹") + " " +
					paintB(mocha.Text, val) + " " + paint(mocha.Subtext0, "›")
			} else {
				line = paint(mocha.Subtext1, marker+pad(r.label, 17)) + " " + paint(mocha.Overlay1, "‹") + " " +
					paint(mocha.Text, val) + " " + paint(mocha.Overlay1, "›")
			}
			a.hit(1, rowTop+i, hyprPanelW-2, 1, func(a *App, ev MouseEvent) {
				if ev.Wheel != 0 {
					s.adjust(a, i, -ev.Wheel) // wheel up increases
					return
				}
				s.sel = i
			})
			a.hit(20, rowTop+i, 3, 1, func(a *App, ev MouseEvent) { s.sel = i; s.adjust(a, i, -1) })
			a.hit(38, rowTop+i, 3, 1, func(a *App, ev MouseEvent) { s.sel = i; s.adjust(a, i, 1) })
		case !r.enabled:
			line = paint(mocha.Overlay0, "  "+r.label+" (unavailable)")
		case i == s.sel:
			line = paintB(acc.Accent, "▸ ["+r.label+"]")
			a.hit(1, rowTop+i, hyprPanelW-2, 1, func(a *App, ev MouseEvent) { s.sel = i; s.run(a, i) })
		default:
			line = paint(mocha.Text, "  ["+r.label+"]")
			a.hit(1, rowTop+i, hyprPanelW-2, 1, func(a *App, ev MouseEvent) { s.sel = i; s.run(a, i) })
		}
		if r.field == nil && r.enabled && i == s.sel {
			line = paintB(acc.Accent, "▸ ["+r.label+"]")
		}
		body = append(body, line)
		if i == len(s.fields)-1 {
			body = append(body, paint(mocha.Surface2, strings.Repeat("─", hyprPanelW-4)))
		}
	}
	left := box("Hyprland", body, hyprPanelW, cur.Secondary)
	if s.anim {
		left = box("Animations", body, hyprPanelW, cur.Secondary)
	}

	// Right: live mock preview and the files Apply would touch.
	const rw = canvasW - hyprPanelW - 1
	win := func(label string, active bool) []string { return mockWindow(label, rw-4, st, cur, active) }
	mock := win("active", true)
	if st.GapsIn > 0 {
		mock = append(mock, "")
	}
	mock = append(mock, win("inactive", false)...)
	for i := range mock {
		mock[i] = " " + mock[i]
	}
	for len(mock) < 9 {
		mock = append(mock, "")
	}
	right := box("Preview (mock)", mock, rw, mocha.Surface2)
	right = append(right, box("Apply would change", padLines(s.fileLines(a, rw-2), 4), rw, mocha.Surface2)...)
	if s.anim {
		right = box("Where it applies", animNotes(st), rw, mocha.Surface2)
		right = append(right, box("Apply would change", padLines(s.fileLines(a, rw-2), 4), rw, mocha.Surface2)...)
	}

	out = append(out, joinCols(left, right, hyprPanelW, 1)...)

	// Notes.
	note := ""
	switch {
	case !a.hyprDet.Usable():
		note = paint(mocha.Yellow, "! "+a.hyprDet.Note)
	case !a.hyprDet.Running:
		note = paint(mocha.Overlay1, "Preview needs a running Hyprland session; Apply works without one.")
	default:
		note = paint(mocha.Overlay1, "Changing the preset resets the other values to that preset's defaults.")
	}
	out = append(out, " "+truncate(note, canvasW-2))
	if !s.anim {
		out = append(out, " "+paint(mocha.Overlay1, "Palette: ")+
			paint(cur.Accent, "██")+paint(mocha.Overlay1, " accent  ")+
			paint(cur.Secondary, "██")+paint(mocha.Overlay1, " secondary  ")+
			paint(mocha.Surface1, "██")+paint(mocha.Overlay1, " inactive"))
	}
	out = append(out, a.mascotFooter("↑/↓ select · ←/→ or wheel change · Enter run · Esc back", canvasW))
	return out
}

func (s *hyprScreen) title() string {
	if s.anim {
		return "Animation Settings"
	}
	return "Desktop Customization"
}

// animNotes states honestly which program reacts to the animation settings.
func animNotes(st hyprland.Settings) []string {
	t := func(c palette.RGB, s string) string { return " " + paint(c, s) }
	id := st.AnimPresetID()
	if id == "" {
		id = "custom"
	}
	return []string{
		t(mocha.Text, "Hyprland: windows, workspaces,"),
		t(mocha.Text, "  menus, notifications, dock"),
		t(mocha.Overlay1, "  (they are layer surfaces and"),
		t(mocha.Overlay1, "  share one rule: no per-app)"),
		t(mocha.Text, "swww: transition in Wallpapers"),
		t(mocha.Overlay1, "Waybar, dock: no anim settings"),
		t(mocha.Overlay1, "SwayNC: not wired (see README)"),
		t(mocha.Subtext1, "Detected preset: "+id),
	}
}

func (s *hyprScreen) fileLines(a *App, w int) []string {
	switch {
	case s.planErr != nil:
		return []string{" " + paint(mocha.Yellow, "n/a on this system")}
	case len(s.plan) == 0:
		return []string{" " + paint(mocha.Green, "✓ up to date"), " " + paint(mocha.Overlay1, "nothing to write")}
	}
	var out []string
	for _, c := range s.plan {
		out = append(out, " "+paint(mocha.Text, "• "+filepath.Base(c.Path))+" "+paint(mocha.Overlay1, c.Desc))
	}
	return out
}

// padLines appends empty lines until there are n of them.
func padLines(l []string, n int) []string {
	for len(l) < n {
		l = append(l, "")
	}
	return l
}

// mockWindow draws a small window that reflects the current settings:
// rounded vs square corners, border thickness, gradient, opacity.
func mockWindow(label string, w int, s hyprland.Settings, p palette.Preset, active bool) []string {
	tl, tr, bl, br := "┌", "┐", "└", "┘"
	if s.Rounding >= 6 {
		tl, tr, bl, br = "╭", "╮", "╰", "╯"
	}
	h, v := "─", "│"
	if s.BorderSize >= 4 {
		h, v = "━", "┃"
	}
	ca, cb := mocha.Surface1, mocha.Surface1
	if active {
		ca, cb = p.Accent, p.Secondary
	}
	if s.BorderSize == 0 {
		ca, cb = mocha.Surface0, mocha.Surface0
	}
	op := s.InactiveOpacity
	if active {
		op = s.ActiveOpacity
	}
	text := palette.Lerp(mocha.Text, mocha.Surface1, float64(100-op)/100*2)
	inner := w - 2
	l1 := pad(" "+paint(mocha.Red, "●")+" "+paint(mocha.Yellow, "●")+" "+paint(mocha.Green, "●")+"  "+paint(text, label), inner)
	blur := "off"
	if s.Blur {
		blur = fmt.Sprintf("%d", s.BlurSize)
	}
	l2 := pad(paint(text, fmt.Sprintf(" opacity %d%%  blur %s", op, blur)), inner)
	return []string{
		gradient(tl+strings.Repeat(h, inner)+tr, ca, cb),
		paint(ca, v) + l1 + paint(cb, v),
		paint(ca, v) + l2 + paint(cb, v),
		gradient(bl+strings.Repeat(h, inner)+br, ca, cb),
	}
}
