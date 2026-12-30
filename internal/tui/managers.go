//go:build linux

package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
)

// mrow is one line of a manager screen: a section head, a value that ←/→
// changes, or an action run by Enter.
type mrow struct {
	label, value string
	head         bool
	adj          func(dir int)
	act          func(a *App)
}

// mgrScreen is the shared list screen of the wallpaper and sound managers.
type mgrScreen struct {
	title, sub string
	rows       func(a *App) []mrow
	side       func(a *App, w int) []string
	sync       func(a *App) // re-read the applied state from disk
	rev        int
	sel, top   int
}

const (
	mgrListW   = 46
	mgrVisible = 15
)

func (s *mgrScreen) selectable(rs []mrow) []int {
	var o []int
	for i, r := range rs {
		if !r.head {
			o = append(o, i)
		}
	}
	return o
}

func (s *mgrScreen) move(a *App, d int) {
	rs := s.rows(a)
	sel := s.selectable(rs)
	if len(sel) == 0 {
		return
	}
	pos := 0
	for i, v := range sel {
		if v == s.sel {
			pos = i
		}
	}
	s.sel = sel[((pos+d)%len(sel)+len(sel))%len(sel)]
}

func (s *mgrScreen) Update(a *App, ev Event) {
	switch e := ev.(type) {
	case KeyEvent:
		rs := s.rows(a)
		cur := func() mrow {
			if s.sel < len(rs) {
				return rs[s.sel]
			}
			return mrow{head: true}
		}
		switch e.Key {
		case KeyEsc, KeyBackspace:
			a.pop()
		case KeyUp:
			s.move(a, -1)
		case KeyDown, KeyTab:
			s.move(a, 1)
		case KeyLeft:
			if r := cur(); r.adj != nil {
				r.adj(-1)
			}
		case KeyRight:
			if r := cur(); r.adj != nil {
				r.adj(1)
			}
		case KeyEnter:
			if r := cur(); r.act != nil {
				r.act(a)
			} else if r.adj != nil {
				r.adj(1)
			}
		case KeyRune:
			switch e.Rune {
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

func (s *mgrScreen) View(a *App) []string {
	if s.rev != a.rev {
		s.rev = a.rev
		if s.sync != nil {
			s.sync(a)
		}
	}
	acc := a.preset
	rs := s.rows(a)
	if s.sel >= len(rs) || rs[s.sel].head {
		s.sel = 0
		for i, r := range rs {
			if !r.head {
				s.sel = i
				break
			}
		}
	}
	if s.sel < s.top {
		s.top = s.sel
	}
	if s.sel >= s.top+mgrVisible {
		s.top = s.sel - mgrVisible + 1
	}
	if s.top > 0 && s.top+mgrVisible > len(rs) {
		s.top = max(0, len(rs)-mgrVisible)
	}
	var body []string
	for i := s.top; i < len(rs) && i < s.top+mgrVisible; i++ {
		r := rs[i]
		if !r.head {
			// Same behaviour as Enter: run the action, or step the value forward.
			a.hit(1, 3+(i-s.top), mgrListW-2, 1, func(a *App, ev MouseEvent) {
				if ev.Wheel != 0 {
					s.move(a, ev.Wheel)
					return
				}
				s.sel = i
				cur := s.rows(a)
				if i >= len(cur) {
					return
				}
				if row := cur[i]; row.act != nil {
					row.act(a)
				} else if row.adj != nil {
					row.adj(1)
				}
			})
		}
		switch {
		case r.head:
			body = append(body, " "+paintB(acc.Secondary, r.label))
		case r.adj != nil:
			l := pad(r.label, 17)
			v := "‹ " + truncate(r.value, mgrListW-27) + " ›"
			if i == s.sel {
				body = append(body, paintB(acc.Accent, "▸ "+l)+paint(acc.Accent, v))
			} else {
				body = append(body, paint(mocha.Text, "  "+l)+paint(mocha.Subtext0, v))
			}
		default:
			if i == s.sel {
				body = append(body, paintB(acc.Accent, "▸ "+r.label))
			} else {
				body = append(body, paint(mocha.Text, "  "+r.label))
			}
		}
	}
	for len(body) < mgrVisible {
		body = append(body, "")
	}
	left := box(s.title, body, mgrListW, acc.Secondary)
	rw := canvasW - mgrListW - 1
	var right []string
	if s.side != nil {
		right = box("Details", padLines(s.side(a, rw-2), mgrVisible), rw, mocha.Surface2)
	}
	out := []string{" " + paintB(acc.Accent, gradient(s.title, acc.Accent, acc.Secondary)) + paint(mocha.Overlay1, " - "+s.sub), ""}
	out = append(out, joinCols(left, right, mgrListW, 1)...)
	out = append(out, a.mascotFooter("↑↓ select · ←→ change · Enter run · Esc back", canvasW))
	return out
}

// ---- helpers -------------------------------------------------------------------

func cycle(list []string, cur string, dir int) string {
	if len(list) == 0 {
		return cur
	}
	i := 0
	for j, v := range list {
		if v == cur {
			i = j
		}
	}
	return list[((i+dir)%len(list)+len(list))%len(list)]
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}

// applyMods shows the files and asks, then applies through the engine.
func applyMods(a *App, title string, mods ...module.Module) {
	(&themesScreen{}).apply(a, mods, title)
}

// restoreMods removes what the modules created ("Restore Defaults").
func restoreMods(a *App, title string, before func(), mods ...module.Module) {
	plans, err := engine.RemovePlans(mods)
	switch {
	case err != nil:
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
	case len(plans) == 0:
		a.info("Nothing to restore", []string{"arch-uwu has changed nothing here."}, mocha.Blue)
	default:
		body := append([]string{"These files are restored or deleted (backed up first):", ""}, a.planLines(plans)...)
		a.confirm(title, body, "Restore", func(a *App) {
			if before != nil {
				before()
			}
			a.runPlanSet(title, "restore: "+title, false, plans, nil)
		})
	}
}

// ---- Wallpapers -------------------------------------------------------------------

func newWallpapers(a *App) Screen {
	w := a.reg.Wall
	w.Refresh()
	var cacheName, cacheNote string
	var cache []string
	rowsFn := func(a *App) []mrow {
		names := []string{"", "random"}
		for _, im := range w.Images() {
			names = append(names, im.Name)
		}
		show := func(n string) string {
			switch {
			case n == "":
				return "(not managed)"
			case n == "random":
				return "random"
			}
			for _, b := range desktop.BuiltinWallpapers {
				if b == n {
					return n + " · generated"
				}
			}
			return n + " · mine"
		}
		return []mrow{
			{label: "Wallpaper", head: true},
			{label: "Image", value: show(w.S.Pick), adj: func(d int) { w.S.Pick = cycle(names, w.S.Pick, d) }},
			{label: "Transition", value: w.S.Transition, adj: func(d int) { w.S.Transition = cycle(desktop.WallTransitions, w.S.Transition, d) }},
			{label: "Duration", value: w.S.Duration + " s", adj: func(d int) { w.S.Duration = cycle(desktop.WallDurations, w.S.Duration, d) }},
			{label: "Transition fps", value: w.S.FPS, adj: func(d int) { w.S.FPS = cycle(desktop.WallFPS, w.S.FPS, d) }},
			{label: "Auto-change", value: intervalLabel(w.S.Interval), adj: func(d int) {
				var l []string
				for _, i := range desktop.WallIntervals {
					l = append(l, fmt.Sprint(i))
				}
				v := cycle(l, fmt.Sprint(w.S.Interval), d)
				fmt.Sscan(v, &w.S.Interval)
			}},
			{label: "Actions", head: true},
			{label: "Apply wallpaper settings", act: func(a *App) {
				if w.S.Pick == "" {
					a.info("Choose an image", []string{"Pick an image (or random) first."}, mocha.Blue)
					return
				}
				applyMods(a, "Apply wallpaper", w)
			}},
			{label: "Import my image…", act: func(a *App) {
				a.prompt("Import image", []string{"Path of a png/jpg/gif/webp/bmp file (copied, never moved):"}, func(a *App, p string) {
					name, err := desktop.Import(expandHome(p))
					if err != nil {
						a.info("Import failed", wrap(err.Error(), 66), mocha.Red)
						return
					}
					w.S.Pick = name
					a.info("Imported", []string{name + " is now in the wallpaper folder and selected.", "Press \"Apply wallpaper settings\" to use it."}, mocha.Green)
				})
			}},
			{label: "Restore defaults (remove)", act: func(a *App) {
				restoreMods(a, "Restore wallpapers", func() { w.Stop(context.Background()) }, w)
			}},
		}
	}
	return &mgrScreen{title: "Wallpapers", sub: "swww", rows: rowsFn,
		sync: func(a *App) { w.Refresh() },
		side: func(a *App, wd int) []string {
			t := func(c RGB, s string) string { return " " + paint(c, s) }
			var out []string
			pick := w.S.Pick
			switch {
			case pick == "":
				out = append(out, t(mocha.Overlay1, "No wallpaper is managed."))
			case pick == "random":
				out = append(out, t(mocha.Text, "A random image from the folder"), t(mocha.Text, "every time (never the same twice)."))
			default:
				if cacheName != pick {
					cacheName = pick
					cache, cacheNote = nil, ""
					if g, ok := desktop.WallpaperPreview(pick, wd-2, 18); ok {
						for y := 0; y+1 < len(g); y += 2 {
							var b strings.Builder
							for x := range g[y] {
								b.WriteString(fgbg(g[y][x], g[y+1][x]) + "▀")
							}
							cache = append(cache, " "+b.String()+rst)
						}
					} else {
						cacheNote = "No preview (png/jpg/gif only)"
					}
				}
				out = append(out, cache...)
				if cacheNote != "" {
					out = append(out, t(mocha.Overlay1, cacheNote))
				}
			}
			out = append(out, "", t(mocha.Overlay1, "Built-in images are drawn by"), t(mocha.Overlay1, "arch-uwu, not downloaded."))
			if w.S.Interval > 0 {
				out = append(out, t(mocha.Subtext0, "Timer: a script started by"), t(mocha.Subtext0, "Hyprland, no systemd needed."))
			}
			out = append(out, t(mocha.Overlay1, "Lock screen: Desktop > Hyprlock"))
			return out
		}}
}

func intervalLabel(m int) string {
	switch {
	case m == 0:
		return "off"
	case m >= 60:
		return fmt.Sprintf("every %d h", m/60)
	}
	return fmt.Sprintf("every %d min", m)
}

func fgbg(top, bot RGB) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm", top.R, top.G, top.B, bot.R, bot.G, bot.B)
}

// ---- Cursor & Sounds ----------------------------------------------------------------

func newCursorSounds(a *App) Screen {
	cur, snd, sddm := a.reg.Cursor, a.reg.Sounds, a.reg.SDDM
	snd.Refresh()
	optLabel := func(key string) string {
		for _, o := range cur.Options() {
			if o.Key == key {
				for _, v := range o.Values {
					if v.ID == cur.Opt(key) {
						return v.Label
					}
				}
			}
		}
		return cur.Opt(key)
	}
	themes := func() []string { return append([]string{"keep"}, desktop.SoundThemes()...) }
	modes := []string{"off", "theme", "custom"}
	vols := []string{}
	for _, v := range desktop.SoundVolumes {
		vols = append(vols, fmt.Sprint(v))
	}
	play := func(a *App, ev desktop.SoundEvent) {
		mode := snd.S.Login
		if ev.ID == "greeting" {
			mode = snd.S.Greeting
		}
		if mode == "off" {
			mode = "theme"
		}
		a.async("Playing "+ev.Label+" sound", func(engine.Progress) func(*App) {
			err := snd.Preview(context.Background(), ev, mode)
			return func(a *App) {
				if err != nil {
					a.info("Cannot play", wrap(err.Error(), 66), mocha.Red)
				}
			}
		})
	}
	rowsFn := func(a *App) []mrow {
		rs := []mrow{
			{label: "Cursor", head: true},
			{label: "Theme", value: optLabel("theme"), adj: func(d int) { cur.CycleOpt("theme", d) }},
			{label: "Size", value: optLabel("size"), adj: func(d int) { cur.CycleOpt("size", d) }},
			{label: "Apply cursor", act: func(a *App) { applyMods(a, "Apply cursor", cur) }},
			{label: "Sounds", head: true},
			{label: "Sound theme", value: snd.S.Theme, adj: func(d int) { snd.S.Theme = cycle(themes(), snd.S.Theme, d) }},
			{label: "GTK event sounds", value: snd.S.Events, adj: func(d int) { snd.S.Events = cycle([]string{"keep", "on", "off"}, snd.S.Events, d) }},
			{label: "Login sound", value: snd.S.Login, adj: func(d int) { snd.S.Login = cycle(modes, snd.S.Login, d) }},
			{label: "Greeting sound", value: snd.S.Greeting, adj: func(d int) { snd.S.Greeting = cycle(modes, snd.S.Greeting, d) }},
			{label: "Volume", value: fmt.Sprint(snd.S.Volume, " %"), adj: func(d int) {
				v := cycle(vols, fmt.Sprint(snd.S.Volume), d)
				fmt.Sscan(v, &snd.S.Volume)
			}},
		}
		for _, ev := range desktop.SoundEvents {
			ev := ev
			rs = append(rs,
				mrow{label: "Play " + strings.ToLower(ev.Label), act: func(a *App) { play(a, ev) }},
				mrow{label: "Import my " + strings.ToLower(ev.Label) + " sound…", act: func(a *App) {
					a.prompt("Import sound", []string{"Path of an oga/ogg/wav/mp3/flac file (copied):"}, func(a *App, p string) {
						if err := desktop.ImportSound(ev.ID, expandHome(p)); err != nil {
							a.info("Import failed", wrap(err.Error(), 66), mocha.Red)
							return
						}
						if ev.ID == "login" {
							snd.S.Login = "custom"
						} else {
							snd.S.Greeting = "custom"
						}
						a.info("Imported", []string{"Set to \"custom\". Press Apply sounds."}, mocha.Green)
					})
				}})
		}
		rs = append(rs,
			mrow{label: "Apply sounds", act: func(a *App) { applyMods(a, "Apply sounds", snd) }},
			mrow{label: "Restore defaults (cursor + sounds)", act: func(a *App) {
				restoreMods(a, "Restore cursor and sounds", nil, cur, snd)
			}},
			mrow{label: "Login screen (SDDM)", head: true})
		return append(rs, sddmRows(a, sddm)...)
	}
	return &mgrScreen{title: "Cursor, Sounds & Login", sub: "optional, nothing is installed", rows: rowsFn,
		sync: func(a *App) { cur.LoadOpts(); snd.Refresh() },
		side: func(a *App, w int) []string {
			t := func(c RGB, s string) string { return " " + paint(c, s) }
			out := []string{t(mocha.Text, "Cursor: Hyprland env (Qt, Xwayland),")}
			out = append(out, t(mocha.Text, "GTK 3/4 settings.ini; live with"), t(mocha.Text, "hyprctl only for hyprcursor themes."))
			feat := 0
			for _, c := range desktop.CursorThemes() {
				if c.Featured {
					feat++
				}
			}
			out = append(out, t(mocha.Subtext0, fmt.Sprintf("%d themes found, %d lavender/pastel/paw", len(desktop.CursorThemes()), feat)))
			out = append(out, "", t(mocha.Text, "Sounds: login/greeting are played"), t(mocha.Text, "by Hyprland at start. Error, done"), t(mocha.Text, "and notification sounds come from"), t(mocha.Text, "the sound theme (GTK apps only)."))
			if desktop.Player("x", 50) == nil {
				out = append(out, t(mocha.Red, "No pw-play/paplay/aplay found."))
			}
			return out
		}}
}

// sddmRows describes the login screen: what would be applied (or why not),
// and the two actions. Both need sudo, which the confirmation dialog says.
func sddmRows(a *App, m *desktop.SDDM) []mrow {
	_, err := m.Plan()
	var nu *module.NotUsableError
	info := "uses an installed Catppuccin theme"
	if errors.As(err, &nu) {
		info = "not available: " + nu.Reason
	}
	rs := []mrow{{label: "  " + truncate(info, 66), head: true}}
	if err == nil || !errors.As(err, &nu) {
		rs = append(rs, mrow{label: "Apply SDDM theme (sudo)", act: func(a *App) { applyMods(a, "Apply SDDM theme", m) }})
	}
	if rm, _ := m.Remove(); len(rm) > 0 {
		rs = append(rs, mrow{label: "Remove SDDM theme (sudo)", act: func(a *App) { restoreMods(a, "Remove SDDM theme", nil, m) }})
	}
	return rs
}
