package apps

import (
	"errors"
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const (
	btopWas   = "#uwu-was "
	btopAdded = "#uwu-added"
	btopOurs  = `color_theme = "arch-uwu"`
)

// Btop adds a theme file and switches the one color_theme line. btop rewrites
// btop.conf when it exits, so it must not be running while we edit.
func Btop() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "btop", Name: "btop", Bin: "btop", Dir: "btop", Cat: module.CatApps, Cmt: hash,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "themes/arch-uwu.theme", Body: btopTheme(p)}}
		},
		Requires: func(string, themed.Opts) error {
			if out, _ := output("pgrep", "-x", "btop"); strings.TrimSpace(out) != "" {
				return errors.New("btop is running and would overwrite btop.conf on exit - close it first")
			}
			return nil
		},
		Edits: []themed.Edit{{
			Label: "btop.conf selects the theme", Path: in("btop.conf"),
			Apply: func(src, _ string, _ palette.Preset, _ themed.Opts) (string, error) {
				return btopSelect(src), nil
			},
			Revert: func(src string) (string, error) { return btopUnselect(src), nil },
		}},
	})
}

func btopKey(line string) bool {
	k, _, ok := strings.Cut(line, "=")
	return ok && strings.TrimSpace(k) == "color_theme"
}

func btopSelect(src string) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		if !btopKey(l) {
			continue
		}
		if strings.Contains(l, `"arch-uwu"`) {
			return src
		}
		lines[i] = btopWas + l + "\n" + btopOurs
		return strings.Join(lines, "\n")
	}
	if src != "" && !strings.HasSuffix(src, "\n") {
		src += "\n"
	}
	return src + btopAdded + "\n" + btopOurs + "\n"
}

func btopUnselect(src string) string {
	lines := strings.Split(src, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, btopWas):
			out = append(out, strings.TrimPrefix(l, btopWas))
			if i+1 < len(lines) && btopKey(lines[i+1]) {
				i++
			}
		case l == btopAdded:
			if i+1 < len(lines) && btopKey(lines[i+1]) {
				i++
			}
		case btopKey(l) && strings.Contains(l, `"arch-uwu"`):
			// btop rewrote the file and dropped our note: fall back to its default.
			out = append(out, `color_theme = "Default"`)
		default:
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func btopTheme(p palette.Preset) string {
	m := mocha
	var b strings.Builder
	set := func(k string, c palette.RGB) { fmt.Fprintf(&b, "theme[%s]=%q\n", k, hx(c)) }
	set("main_bg", m.Base)
	set("main_fg", m.Text)
	set("title", m.Text)
	set("hi_fg", p.Accent)
	set("selected_bg", m.Surface1)
	set("selected_fg", p.Accent)
	set("inactive_fg", m.Overlay0)
	set("graph_text", m.Subtext0)
	set("meter_bg", m.Surface1)
	set("proc_misc", p.Secondary)
	for _, k := range []string{"cpu_box", "mem_box", "net_box", "proc_box"} {
		set(k, p.Accent)
	}
	set("div_line", m.Surface1)
	gradient := func(k string, a, mid, z palette.RGB) {
		set(k+"_start", a)
		set(k+"_mid", mid)
		set(k+"_end", z)
	}
	gradient("temp", p.Accent, m.Peach, m.Red)
	gradient("cpu", p.Accent, p.Secondary, m.Pink)
	gradient("free", p.Secondary, p.Accent, m.Blue)
	gradient("cached", m.Sapphire, m.Blue, p.Accent)
	gradient("available", m.Peach, m.Flamingo, p.Accent)
	gradient("used", p.Accent, m.Pink, m.Red)
	gradient("download", m.Sapphire, p.Accent, p.Secondary)
	gradient("upload", m.Teal, m.Sky, p.Accent)
	gradient("process", p.Accent, p.Secondary, m.Red)
	return b.String()
}
