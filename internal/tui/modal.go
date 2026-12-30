//go:build linux

package tui

import (
	"fmt"
	"strings"
)

// Button is one choice in a modal dialog.
type Button struct {
	Label string
	Key   rune // shortcut, 0 for none
	Do    func(a *App)
}

// Modal is a centered dialog that takes over input until closed.
type Modal struct {
	Title   string
	Body    []string
	Buttons []Button
	Sel     int
	Color   RGB

	// Text input (a.prompt): typed runes go to Text; Enter calls OnText.
	Input  bool
	Text   string
	OnText func(a *App, text string)
}

// prompt asks for one line of text (a file path, say).
func (a *App) prompt(title string, body []string, onText func(a *App, text string)) {
	a.mood = moodCurious
	a.modal = &Modal{Title: title, Body: body, Color: a.preset.Accent, Input: true, OnText: onText,
		Buttons: []Button{{Label: "OK"}, {Label: "Cancel"}}}
}

const (
	modalW     = 72
	modalLines = 12 // body lines shown before "... and N more" (the rest is the cat mascot)
)

// info shows a message with a single OK button.
func (a *App) info(title string, body []string, color RGB) {
	switch color {
	case mocha.Red:
		a.mood = moodCry
	case mocha.Green:
		a.mood = moodHappy
	case mocha.Yellow:
		a.mood = moodCurious
	}
	a.modal = &Modal{Title: title, Body: body, Color: color, Buttons: []Button{{Label: "OK"}}}
}

// confirm asks before doing anything that changes files.
func (a *App) confirm(title string, body []string, yes string, do func(a *App)) {
	a.mood = moodCurious
	a.modal = &Modal{
		Title: title, Body: body, Color: a.preset.Accent,
		Buttons: []Button{{Label: yes, Key: 'y', Do: do}, {Label: "Cancel", Key: 'n'}},
	}
}

func (m *Modal) activate(a *App, i int) {
	if i < 0 || i >= len(m.Buttons) {
		return
	}
	b := m.Buttons[i]
	a.modal = nil // close first so Do may open another dialog
	if b.Do != nil {
		b.Do(a)
	}
}

func (m *Modal) update(a *App, ev Event) {
	switch e := ev.(type) {
	case KeyEvent:
		if m.Input {
			switch e.Key {
			case KeyRune:
				m.Text += string(e.Rune)
			case KeyBackspace:
				if r := []rune(m.Text); len(r) > 0 {
					m.Text = string(r[:len(r)-1])
				}
			case KeyEnter:
				a.modal = nil
				if m.OnText != nil && strings.TrimSpace(m.Text) != "" {
					m.OnText(a, strings.TrimSpace(m.Text))
				}
			case KeyEsc:
				a.modal = nil
			}
			return
		}
		switch e.Key {
		case KeyLeft, KeyUp:
			m.Sel = (m.Sel + len(m.Buttons) - 1) % len(m.Buttons)
		case KeyRight, KeyDown, KeyTab:
			m.Sel = (m.Sel + 1) % len(m.Buttons)
		case KeyEnter:
			m.activate(a, m.Sel)
		case KeyEsc:
			a.modal = nil
		case KeyRune:
			for i, b := range m.Buttons {
				if b.Key != 0 && b.Key == e.Rune {
					m.activate(a, i)
					return
				}
			}
		}
	}
}

func (m *Modal) view(a *App) []string {
	body := m.Body
	if len(body) > modalLines {
		extra := len(body) - (modalLines - 1)
		body = append(append([]string{}, body[:modalLines-1]...), fmt.Sprintf("... and %d more", extra))
	}
	inner := modalW - 2
	var lines []string
	for _, l := range body {
		lines = append(lines, " "+l)
	}
	if m.Input {
		t := m.Text
		if r := []rune(t); len(r) > inner-6 {
			t = "…" + string(r[len(r)-(inner-7):])
		}
		lines = append(lines, "", " "+paintB(m.Color, "> ")+paint(mocha.Text, t)+paint(m.Color, "▏"))
		lines = append(lines, " "+paint(a.moodColor(), a.mascotFace())+" "+paint(a.preset.Accent, a.mascotShort()))
		lines = append(lines, "", " "+paint(mocha.Overlay1, "Enter = OK · Esc = cancel"))
		return place(box(m.Title, lines, modalW, m.Color), modalW)
	}
	// Cat mascot inside every dialog: happy on success, crying on errors.
	lines = append(lines, "")
	lines = append(lines, a.mascotArtLines(inner)...)
	lines = append(lines, "")

	// Buttons row; remember where each one is for the mouse.
	total := 0
	for _, b := range m.Buttons {
		total += visibleWidth(b.Label) + 4
	}
	total += 2 * (len(m.Buttons) - 1)
	var row strings.Builder
	startX := (inner - total) / 2
	row.WriteString(strings.Repeat(" ", startX))
	x := startX
	boxH := len(lines) + 1 + 2
	boxY := (canvasH - boxH) / 2
	boxX := (canvasW - modalW) / 2
	for i, b := range m.Buttons {
		w := visibleWidth(b.Label) + 4
		if i == m.Sel {
			row.WriteString(paintB(m.Color, "[ "+b.Label+" ]"))
		} else {
			row.WriteString(paint(mocha.Subtext0, "[ "+b.Label+" ]"))
		}
		idx := i
		a.hit(boxX+1+x, boxY+1+len(lines), w, 1, func(a *App, ev MouseEvent) {
			if ev.Wheel == 0 {
				m.activate(a, idx)
			}
		})
		x += w + 2
		row.WriteString("  ")
	}
	lines = append(lines, row.String())
	return place(box(m.Title, lines, modalW, m.Color), modalW)
}
