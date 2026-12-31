//go:build linux

package tui

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// RGB is a 24-bit color.
type RGB = palette.RGB

const rst = "\x1b[0m"

var pink = palette.PinkDark

func fg(c RGB) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B) }

// paint colors s; paintB does the same in bold.
func paint(c RGB, s string) string  { return fg(c) + s + rst }
func paintB(c RGB, s string) string { return "\x1b[1m" + fg(c) + s + rst }

// gradient colors each rune of s along a->b.
func gradient(s string, a, b RGB) string {
	rs := []rune(s)
	var sb strings.Builder
	for i, r := range rs {
		t := 0.0
		if len(rs) > 1 {
			t = float64(i) / float64(len(rs)-1)
		}
		sb.WriteString(fg(palette.Lerp(a, b, t)))
		sb.WriteRune(r)
	}
	sb.WriteString(rst)
	return sb.String()
}

// runeWidth is a small approximation of terminal cell width.
func runeWidth(r rune) int {
	switch {
	case r < 0x20, r == 0x200d, r == 0xfe0f, r >= 0x300 && r <= 0x36f:
		return 0
	case r >= 0x1100 && r <= 0x115f, r >= 0x2e80 && r <= 0xa4cf, r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff, r >= 0xfe30 && r <= 0xfe6f, r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6, r >= 0x1f300 && r <= 0x1f64f, r >= 0x1f900 && r <= 0x1f9ff:
		return 2
	}
	return 1
}

// visibleWidth is the on-screen width of s, ignoring ANSI sequences.
func visibleWidth(s string) int {
	w, esc := 0, false
	for _, r := range s {
		if esc {
			if r >= '@' && r <= '~' && r != '[' {
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			continue
		}
		w += runeWidth(r)
	}
	return w
}

// truncate cuts s to at most w cells, keeping ANSI sequences intact.
func truncate(s string, w int) string {
	if visibleWidth(s) <= w {
		return s
	}
	var sb strings.Builder
	cur, esc := 0, false
	for _, r := range s {
		if esc {
			sb.WriteRune(r)
			if r >= '@' && r <= '~' && r != '[' {
				esc = false
			}
			continue
		}
		if r == 0x1b {
			esc = true
			sb.WriteRune(r)
			continue
		}
		rw := runeWidth(r)
		if cur+rw > w {
			break
		}
		cur += rw
		sb.WriteRune(r)
	}
	sb.WriteString(rst)
	return sb.String()
}

// pad truncates or right-pads s to exactly w cells.
func pad(s string, w int) string {
	s = truncate(s, w)
	if n := w - visibleWidth(s); n > 0 {
		s += strings.Repeat(" ", n)
	}
	return s
}

// center pads s on both sides to exactly w cells.
func center(s string, w int) string {
	s = truncate(s, w)
	n := w - visibleWidth(s)
	if n <= 0 {
		return s
	}
	l := n / 2
	return strings.Repeat(" ", l) + s + strings.Repeat(" ", n-l)
}

// box draws a rounded panel of total width w around body.
func box(title string, body []string, w int, border RGB) []string {
	inner := w - 2
	top := paint(border, "╭"+strings.Repeat("─", inner)+"╮")
	if title != "" {
		t := truncate(" "+title+" ", inner-2)
		tw := visibleWidth(t)
		// "╭─" + title + dashes + "╮" must add up to exactly inner+2 cells.
		top = paint(border, "╭─") + paintB(pink.Text, t) + paint(border, strings.Repeat("─", inner-1-tw)+"╮")
	}
	out := []string{top}
	for _, l := range body {
		out = append(out, paint(border, "│")+pad(l, inner)+paint(border, "│"))
	}
	out = append(out, paint(border, "╰"+strings.Repeat("─", inner)+"╯"))
	return out
}

// bar renders a progress bar of w cells.
func bar(frac float64, w int, on, off RGB) string {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	n := int(frac*float64(w) + 0.5)
	return paint(on, strings.Repeat("█", n)) + paint(off, strings.Repeat("░", w-n))
}

// joinCols places two blocks side by side; the left one is padded to lw.
func joinCols(left, right []string, lw, gap int) []string {
	n := len(left)
	if len(right) > n {
		n = len(right)
	}
	out := make([]string, n)
	for i := 0; i < n; i++ {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = pad(l, lw) + strings.Repeat(" ", gap) + r
	}
	return out
}

// shortPath replaces the home directory with ~.
func shortPath(p, home string) string {
	if home != "" && strings.HasPrefix(p, home+"/") {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}

// padLines appends empty lines until there are n of them.
func padLines(l []string, n int) []string {
	for len(l) < n {
		l = append(l, "")
	}
	return l
}
