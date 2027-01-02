//go:build linux

package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/femboyness"
	"github.com/arch-uwu/arch-uwu/internal/humor"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/pinkdark"
)

type menuItem struct {
	label string
	act   func(a *App) // nil = not available on this system
}

type home struct {
	sel    int
	pend   bool // kept for compatibility with old key repeats
	pendAt time.Time
}

func newHome() *home { return &home{} }

// items lists the main menu: the four PinkDark config groups plus score,
// backups, apply-all, about and exit. Everything else (wallpapers, cursor,
// sounds, animations, SDDM theme, ...) was removed together with its module.
func (h *home) items() []menuItem {
	return []menuItem{
		{"Applications", func(a *App) { a.push(newAppsScreen(a)) }},
		{"Desktop Customization", func(a *App) { a.push(newThemes(a, a.reg.Groups[0])) }},
		{"Terminal / Bar / Launcher", func(a *App) { a.push(newThemes(a, a.reg.Groups[1])) }},
		{"Application Themes", func(a *App) { a.push(newThemes(a, a.reg.Groups[2])) }},
		{"GTK / Qt Appearance", func(a *App) { a.push(newThemes(a, a.reg.Groups[3])) }},
		{"Femboyness Breakdown", func(a *App) { a.push(newFemboy()) }},
		{"Backup & Restore", func(a *App) { a.push(newBackupScreen(a)) }},
		{"Apply Full PinkDark", func(a *App) { a.applyAll() }},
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
			if it := h.items()[h.sel]; it.act != nil {
				it.act(a)
			}
		case KeyRune:
			switch {
			case e.Rune == 'q':
				a.quit = true
			case e.Rune == 'k':
				h.move(-1)
			case e.Rune == 'j':
				h.move(1)
			case e.Rune >= '1' && e.Rune <= '9':
				h.jump(int(e.Rune - '0'))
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
		paintB(acc.Accent, gradient("ARCH-UWU", acc.Accent, acc.Secondary)) + paint(pink.Overlay1, " v"+Version),
		paint(pink.Subtext1, "PINKDARK RICE APPLIER"),
		paint(pink.Text, "Your own configs, applied exactly."),
		"",
		paintB(pink.Text, fmt.Sprintf("FEMBOYNESS: %d/%d  ", total, femboyness.Max)) + bar(float64(total)/float64(femboyness.Max), 24, acc.Accent, pink.Surface1),
		paint(acc.Accent, a.report.Level) + paint(pink.Overlay1, "  ·  preset: ") + paint(pink.Subtext1, a.preset.Name),
	}
	out = append(out, box("", joinCols(cat, info, 14, 0), canvasW, acc.Accent)...)

	// Menu.
	items := h.items()
	var rows []string
	for i, it := range items {
		label := fmt.Sprintf("[%02d] %s", i+1, it.label)
		if i == h.sel {
			rows = append(rows, paintB(acc.Accent, "▸ "+label))
		} else {
			rows = append(rows, paint(pink.Text, "  "+label))
		}
	}
	menuTop := len(out) + 1
	for i := range items {
		idx := i
		a.hit(1, menuTop+i, 38, 1, func(a *App, ev MouseEvent) {
			if ev.Wheel != 0 {
				h.move(ev.Wheel)
				return
			}
			h.sel = idx
			if it := h.items()[idx]; it.act != nil {
				it.act(a)
			}
		})
	}
	left := box("Menu", rows, 40, acc.Secondary)

	// Right column: PinkDark modules and whether they are applied.
	right := a.modulesPanel(40)
	out = append(out, joinCols(left, right, 40, 0)...)

	// Footer with the cat mascot and a meme phrase.
	out = append(out, a.mascotFooter("↑/↓ move · Enter select · 1-9 jump · click · q quit", canvasW))
	quote := a.mascotQuote()
	if humor.Enabled && a.tagline != "" {
		quote += "  ·  " + a.tagline
	}
	out = append(out, center(paint(a.moodColor(), quote), canvasW))
	return out
}

// isApplied reports whether the module currently carries the PinkDark preset.
func isApplied(m module.Module) bool {
	t, ok := m.(module.Themed)
	return ok && t.Preset() == pinkdark.PresetID
}

// modulesPanel lists every PinkDark module with its real on-disk state in
// two compact columns.
func (a *App) modulesPanel(w int) []string {
	cells := make([]string, 0, len(a.reg.All))
	for _, m := range a.reg.All {
		d := m.Detect()
		var mark, name string
		switch {
		case !d.Usable():
			mark = paint(pink.Overlay0, "○")
			name = paint(pink.Overlay0, m.Name())
		case isApplied(m):
			mark = paint(pink.Green, "✓")
			name = paint(pink.Text, m.Name())
		default:
			mark = paint(pink.Yellow, "•")
			name = paint(pink.Text, m.Name())
		}
		cells = append(cells, " "+mark+" "+name)
	}
	const cols = 2
	rows := (len(cells) + cols - 1) / cols
	body := make([]string, rows)
	for r := 0; r < rows; r++ {
		line := ""
		for c := 0; c < cols; c++ {
			if i := c*rows + r; i < len(cells) {
				line += pad(cells[i], 19)
			} else {
				line += strings.Repeat(" ", 19)
			}
		}
		body[r] = line
	}
	return box(fmt.Sprintf("PinkDark modules (%d)", len(a.reg.All)), body, w, pink.Surface2)
}
