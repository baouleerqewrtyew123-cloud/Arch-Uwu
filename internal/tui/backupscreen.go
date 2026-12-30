//go:build linux

package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
)

type backupScreen struct {
	snaps []*backup.Snapshot
	sel   int
	off   int
	err   error

	fileMode bool // Up/Down pick one file of the snapshot, Enter restores just it
	fsel     int
}

const backupRows = 15

func newBackupScreen(a *App) *backupScreen {
	s := &backupScreen{}
	s.reload(a)
	return s
}

func (s *backupScreen) reload(a *App) {
	s.snaps, s.err = a.bk.List()
	if s.sel >= len(s.snaps) {
		s.sel = len(s.snaps) - 1
	}
	if s.sel < 0 {
		s.sel = 0
	}
	s.scroll()
}

func (s *backupScreen) scroll() {
	if s.sel < s.off {
		s.off = s.sel
	}
	if s.sel >= s.off+backupRows {
		s.off = s.sel - backupRows + 1
	}
}

func (s *backupScreen) move(d int) {
	if len(s.snaps) == 0 {
		return
	}
	s.sel = ((s.sel+d)%len(s.snaps) + len(s.snaps)) % len(s.snaps)
	s.scroll()
}

func (s *backupScreen) fileKeys(a *App, e KeyEvent) {
	n := 0
	if len(s.snaps) > 0 {
		n = len(s.snaps[s.sel].Entries)
	}
	switch {
	case e.Key == KeyEsc || e.Key == KeyBackspace || (e.Key == KeyRune && (e.Rune == 'f' || e.Rune == 'q')):
		s.fileMode = false
	case n == 0:
		s.fileMode = false
	case e.Key == KeyUp || (e.Key == KeyRune && e.Rune == 'k'):
		s.fsel = (s.fsel - 1 + n) % n
	case e.Key == KeyDown || e.Key == KeyTab || (e.Key == KeyRune && e.Rune == 'j'):
		s.fsel = (s.fsel + 1) % n
	case e.Key == KeyEnter:
		s.restoreSel(a, []string{s.snaps[s.sel].Entries[s.fsel].Path})
		s.fileMode = false
	}
}

func (s *backupScreen) Update(a *App, ev Event) {
	if k, ok := ev.(KeyEvent); ok && s.fileMode {
		s.fileKeys(a, k)
		return
	}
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
			s.restore(a)
		case KeyRune:
			switch e.Rune {
			case 'q':
				a.pop()
			case 'k':
				s.move(-1)
			case 'j':
				s.move(1)
			case 'n':
				s.newBackup(a)
			case 'f':
				if len(s.snaps) > 0 {
					s.fileMode, s.fsel = true, 0
				}
			case 'd':
				s.restoreDefaults(a)
			}
		}
	case MouseEvent:
		if e.Wheel != 0 {
			s.move(e.Wheel)
		}
	}
}

func (s *backupScreen) restore(a *App) { s.restoreSel(a, nil) }

// restoreSel restores the selected snapshot, or only the listed files of it.
func (s *backupScreen) restoreSel(a *App, only []string) {
	if len(s.snaps) == 0 {
		return
	}
	snap := s.snaps[s.sel]
	want := map[string]bool{}
	for _, p := range only {
		want[p] = true
	}
	body := []string{
		fmt.Sprintf("Restore backup %s (%s)?", snap.ID, snap.Label), "",
	}
	needRoot := false
	for _, e := range snap.Entries {
		if len(want) > 0 && !want[e.Path] {
			continue
		}
		if e.Root {
			needRoot = true
		}
		if e.Existed {
			body = append(body, "• restore "+shortPath(e.Path, a.home))
		} else {
			body = append(body, "• remove  "+shortPath(e.Path, a.home)+" (did not exist then)")
		}
	}
	body = append(body, "", "Your current files are saved first, so this can be undone.")
	if needRoot {
		body = append(body, "System files in this backup need sudo (asked once, in this terminal).")
	}
	a.confirm("Restore backup", body, "Restore", func(a *App) {
		id := snap.ID
		if needRoot {
			if err := a.elevate(); err != nil {
				a.info("Nothing was restored", wrap(err.Error(), 66), mocha.Red)
				return
			}
		}
		a.async("Restoring backup "+id, func(p engine.Progress) func(*App) {
			res, err := engine.RestoreFiles(context.Background(), a.bk, id, only, a.reg.All, p)
			return func(a *App) {
				a.Refresh()
				a.reg.Hyprland.Refresh()
				s.reload(a)
				if err != nil {
					a.info("Restore failed", wrap(err.Error(), 66), mocha.Red)
					return
				}
				body := []string{fmt.Sprintf("Backup %s restored.", id), fmt.Sprintf("The state before this restore was saved as %s.", res.SnapshotID)}
				for _, w := range res.Warnings {
					body = append(body, "! "+w)
				}
				a.info("Restored", body, mocha.Green)
			}
		})
	})
}

func (s *backupScreen) newBackup(a *App) {
	a.prompt("New backup", []string{"Name (kept forever, never pruned); empty = \"manual backup\":"}, func(a *App, name string) {
		s.makeBackup(a, strings.TrimSpace(name))
	})
}

func (s *backupScreen) makeBackup(a *App, name string) {
	paths := a.reg.Paths()
	if len(paths) == 0 {
		a.info("Cannot back up", []string{"No config location could be determined (HOME / XDG_CONFIG_HOME unset)."}, mocha.Red)
		return
	}
	label := "manual backup"
	if name != "" {
		label = "keep: " + name
	}
	engine.WireRoot(a.bk)
	snap, err := a.bk.Snapshot(label, paths)
	if err != nil {
		a.info("Backup failed", wrap(err.Error(), 66), mocha.Red)
		return
	}
	s.reload(a)
	s.sel, s.off = 0, 0
	a.info("Backup created", []string{fmt.Sprintf("%s (%d files checked)", snap.ID, len(snap.Entries))}, mocha.Green)
}

func (s *backupScreen) restoreDefaults(a *App) {
	plans, err := engine.RemovePlans(a.reg.All)
	if err != nil {
		a.info("Error", wrap(err.Error(), 66), mocha.Red)
		return
	}
	if len(plans) == 0 {
		a.info("Nothing to remove", []string{"arch-uwu has not changed anything on this system."}, mocha.Blue)
		return
	}
	body := []string{"Remove everything arch-uwu added. Your own settings are untouched:", ""}
	body = append(body, a.planLines(plans)...)
	body = append(body, "", "A backup is made first, so this can be undone.")
	a.confirm("Restore Defaults", body, "Restore defaults", func(a *App) {
		a.runPlanSet("Restoring defaults", "restore defaults", false, plans, nil)
	})
}

func (s *backupScreen) View(a *App) []string {
	acc := a.preset
	out := []string{
		" " + paintB(acc.Accent, gradient("Backup & Restore", acc.Accent, acc.Secondary)) +
			paint(mocha.Overlay1, " - a backup is made automatically before every change"),
		"",
	}

	var rows []string
	switch {
	case s.err != nil:
		rows = []string{" " + paint(mocha.Red, "cannot read backups: "+s.err.Error())}
	case len(s.snaps) == 0:
		rows = []string{" " + paint(mocha.Overlay1, "No backups yet."), " " + paint(mocha.Overlay1, "The first one appears when you apply something.")}
	}
	end := s.off + backupRows
	if end > len(s.snaps) {
		end = len(s.snaps)
	}
	for i := s.off; i < end; i++ {
		i := i
		sn := s.snaps[i]
		line := "  " + pad(sn.ID, 16) + " " + sn.Label
		if i == s.sel {
			rows = append(rows, paintB(acc.Accent, "▸ "+pad(sn.ID, 16)+" "+sn.Label))
		} else {
			rows = append(rows, paint(mocha.Text, line))
		}
		a.hit(1, 3+(i-s.off), 42, 1, func(a *App, ev MouseEvent) {
			if ev.Wheel != 0 {
				s.move(ev.Wheel)
				return
			}
			s.sel = i
		})
	}
	left := box(fmt.Sprintf("Backups (%d)", len(s.snaps)), padLines(rows, backupRows), 44, acc.Secondary)

	const rw = canvasW - 44 - 1
	var det []string
	if len(s.snaps) > 0 {
		sn := s.snaps[s.sel]
		det = append(det,
			" "+paint(mocha.Subtext1, sn.Created.Format("2006-01-02 15:04:05")),
			" "+paint(mocha.Text, truncate(sn.Label, rw-4)), "")
		head := len(det)
		first := 0
		if room := backupRows - head; s.fileMode && s.fsel >= room {
			first = s.fsel - room + 1
		}
		for i, e := range sn.Entries {
			if i < first {
				continue
			}
			mark := paint(mocha.Green, "↺ ")
			if !e.Existed {
				mark = paint(mocha.Yellow, "✕ ")
			}
			line := " " + mark + paint(mocha.Text, truncate(shortPath(e.Path, a.home), rw-6))
			if s.fileMode && i == s.fsel {
				line = paintB(acc.Accent, " ▸ "+truncate(shortPath(e.Path, a.home), rw-6))
			}
			det = append(det, line)
		}
		if len(det) > backupRows {
			det = append(det[:backupRows-1], " "+paint(mocha.Overlay1, "..."))
		}
	}
	right := box("Files in backup", padLines(det, backupRows), rw, mocha.Surface2)
	out = append(out, joinCols(left, right, 44, 1)...)

	// Buttons.
	type btn struct {
		label string
		do    func(a *App)
	}
	btns := []btn{
		{"[Enter] Restore", s.restore},
		{"[n] New backup", s.newBackup},
		{"[f] One file", func(a *App) {
			if len(s.snaps) > 0 {
				s.fileMode, s.fsel = true, 0
			}
		}},
		{"[d] Defaults", s.restoreDefaults},
	}
	row, x := " ", 1
	by := len(out)
	for _, b := range btns {
		b := b
		row += paint(acc.Accent, b.label) + "   "
		a.hit(x, by, visibleWidth(b.label), 1, func(a *App, ev MouseEvent) {
			if ev.Wheel == 0 {
				b.do(a)
			}
		})
		x += visibleWidth(b.label) + 3
	}
	out = append(out, row)
	hint := "↑/↓ select · Esc back"
	if s.fileMode {
		hint = "↑/↓ pick a file · Enter restores only it · Esc cancel"
	}
	out = append(out, a.mascotFooter(hint, canvasW))
	return out
}
