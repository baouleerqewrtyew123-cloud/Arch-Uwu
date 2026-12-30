//go:build linux

package tui

import (
	"fmt"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/humor"
	"github.com/arch-uwu/arch-uwu/internal/registry"
)

type menuItem struct {
	label string
	act   func(a *App) // nil = not implemented yet: shown dimmed, not selectable
}

type home struct {
	sel    int
	pend   bool // a leading "1" was typed; a second digit may follow
	pendAt time.Time
}

func newHome() *home { return &home{} }

// items lists the main menu. Entries without an action are NOT buttons: they
// are rendered dimmed and cannot be selected.
func (h *home) items() []menuItem {
	return []menuItem{
		{"Desktop Customization", func(a *App) { a.push(newHypr(a)) }},
		{"Terminal / Bar / Launcher", func(a *App) { a.push(newThemes(a)) }},
		{"Application Themes", func(a *App) { a.push(newAppThemes(a)) }},
		{"GTK / Qt Appearance", func(a *App) { a.push(newDesktopThemes(a)) }},
		{"Wallpapers", func(a *App) { a.push(newWallpapers(a)) }},
		{"Cursor, Sounds & Login", func(a *App) { a.push(newCursorSounds(a)) }},
		{"Animation Settings", func(a *App) { a.push(newAnim(a)) }},
		{"Femboyness Breakdown", func(a *App) { a.push(newFemboy()) }},
		{"Backup & Restore", func(a *App) { a.push(newBackupScreen(a)) }},
		{"Apply Full Rice", func(a *App) { a.applyAll() }},
		{"About", func(a *App) { a.push(newAbout()) }},
		{"Exit", func(a *App) { a.quit = true }},
	}
}

func (h *home) move(dir int) {
	items := h.items()
	for i := 1; i <= len(items); i++ {
		n := ((h.sel+dir*i)%len(items) + len(items)) % len(items)
		if items[n].act != nil {
			h.sel = n
			return
		}
	}
}

func (h *home) jump(n int) {
	items := h.items()
	if n >= 1 && n <= len(items) && items[n-1].act != nil {
		h.sel = n - 1
	}
}

func (h *home) digit(d int) {
	if h.pend && time.Since(h.pendAt) < 900*time.Millisecond && d <= 2 {
		h.pend = false
		h.jump(10 + d)
		return
	}
	h.pend = false
	if d == 1 {
		h.pend, h.pendAt = true, time.Now()
	}
	h.jump(d)
}

func (h *home) Update(a *App, ev Event) {
	switch e := ev.(type) {
	case KeyEvent:
		switch e.Key {
		case KeyUp:
			h.move(-1)
		case KeyDown, KeyTab:
			h.move(1)
		case KeyHome:
			h.sel = 0
		case KeyEnd:
			h.sel = len(h.items()) - 1
		case KeyEnter:
			h.items()[h.sel].act(a)
		case KeyRune:
			switch {
			case e.Rune == 'q':
				a.quit = true
			case e.Rune == 'k':
				h.move(-1)
			case e.Rune == 'j':
				h.move(1)
			case e.Rune >= '0' && e.Rune <= '9':
				h.digit(int(e.Rune - '0'))
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			h.move(e.Wheel)
		}
	}
}

func catLines(frame int) []string {
	eyes := "o.o"
	if frame%30 >= 28 { // blink
		eyes = "-.-"
	}
	return []string{" /\\_/\\", "( " + eyes + " )", " > ^ <"}
}

func (h *home) View(a *App) []string {
	acc := a.preset
	var out []string

	// Banner. The cat mascot changes face with the mood (happy/crying/etc.).
	cat := []string{""}
	for _, l := range a.mascotArt() {
		cat = append(cat, " "+paint(a.moodColor(), l))
	}
	cat = append(cat, "", "")
	total := a.report.Total
	info := []string{
		paintB(acc.Accent, gradient("ARCH-UWU", acc.Accent, acc.Secondary)) + paint(mocha.Overlay1, " v"+Version),
		paint(mocha.Subtext1, "THE ULTIMATE RICE ENGINE"),
		paint(mocha.Text, "Your Arch needs more lavender."),
		"",
		paintB(mocha.Text, fmt.Sprintf("FEMBOYNESS: %d%%  ", total)) + bar(float64(total)/100, 24, acc.Accent, mocha.Surface1),
		paint(acc.Accent, a.report.Level) + paint(mocha.Overlay1, "  ·  preset: ") + paint(mocha.Subtext1, a.presetLabel()),
	}
	out = append(out, box("", joinCols(cat, info, 14, 0), canvasW, acc.Accent)...)

	// Menu.
	items := h.items()
	var rows []string
	for i, it := range items {
		label := fmt.Sprintf("[%02d] %s", i+1, it.label)
		switch {
		case it.act == nil:
			rows = append(rows, paint(mocha.Overlay0, "  "+pad(label, 28)+"planned"))
		case i == h.sel:
			rows = append(rows, paintB(acc.Accent, "▸ "+label))
		default:
			rows = append(rows, paint(mocha.Text, "  "+label))
		}
	}
	menuTop := len(out) + 1
	for i, it := range items {
		idx := i
		if it.act != nil {
			a.hit(1, menuTop+i, 38, 1, func(a *App, ev MouseEvent) {
				if ev.Wheel != 0 {
					h.move(ev.Wheel)
					return
				}
				h.sel = idx
				h.items()[idx].act(a)
			})
		}
	}
	left := box("Menu", rows, 40, acc.Secondary)

	// Right column: Hyprland status + detected apps.
	right := append(a.hyprPanel(40), a.appsPanel(40)...)
	out = append(out, joinCols(left, right, 40, 0)...)

	// Footer with the cat mascot and a meme phrase.
	out = append(out, a.mascotFooter("↑/↓ move · Enter select · 1-12 jump · click · q quit", canvasW))
	quote := a.mascotQuote()
	if humor.Enabled && a.tagline != "" {
		quote += "  ·  " + a.tagline
	}
	out = append(out, center(paint(a.moodColor(), quote), canvasW))
	return out
}

func (a *App) presetLabel() string {
	if a.reg.Hyprland.Preset() == "" {
		return "none applied"
	}
	return a.preset.Name
}

func (a *App) hyprPanel(w int) []string {
	d := a.hyprDet
	var status, cfg string
	switch {
	case !d.Installed:
		status = paint(mocha.Red, "○ not installed")
	case d.Running:
		status = paint(mocha.Green, "● running")
	default:
		status = paint(mocha.Yellow, "◐ installed, not running")
	}
	if d.ConfigFound {
		cfg = paint(mocha.Green, "✓ Hyprland config found")
	} else {
		cfg = paint(mocha.Red, "✗ Hyprland config missing")
	}
	preset := paint(mocha.Overlay1, "— not applied")
	if p := a.reg.Hyprland.Preset(); p != "" {
		preset = paint(a.preset.Accent, a.preset.Name)
	}
	return box("Hyprland", []string{
		" Status: " + status,
		" Config: " + cfg,
		" Preset: " + preset,
	}, w, mocha.Surface2)
}

func (a *App) appsPanel(w int) []string {
	n := 0
	cells := make([]string, len(registry.Apps))
	for i, app := range registry.Apps {
		if a.installed[app.Name] {
			n++
			cells[i] = paint(mocha.Green, "● ") + paint(mocha.Text, app.Name)
		} else {
			cells[i] = paint(mocha.Overlay0, "○ "+app.Name)
		}
	}
	const cols = 3
	rows := (len(cells) + cols - 1) / cols
	body := make([]string, rows)
	for r := 0; r < rows; r++ {
		line := " "
		for c := 0; c < cols; c++ {
			if i := c*rows + r; i < len(cells) {
				line += pad(cells[i], 12)
			}
		}
		body[r] = line
	}
	return box(fmt.Sprintf("Detected apps %d/%d", n, len(cells)), body, w, mocha.Surface2)
}
