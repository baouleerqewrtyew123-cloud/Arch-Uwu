//go:build linux

package tui

import "fmt"

type aboutScreen struct{}

func newAbout() *aboutScreen { return &aboutScreen{} }

func (s *aboutScreen) Update(a *App, ev Event) {
	if e, ok := ev.(KeyEvent); ok {
		switch e.Key {
		case KeyEsc, KeyBackspace, KeyEnter:
			a.pop()
		case KeyRune:
			if e.Rune == 'q' {
				a.pop()
			}
		}
	}
}

func (s *aboutScreen) View(a *App) []string {
	acc := a.preset
	t := func(c RGB, s string) string { return " " + paint(c, s) }
	body := []string{
		t(pink.Text, fmt.Sprintf("arch-uwu %s - PinkDark config applier for Arch Linux", Version)),
		"",
		t(pink.Green, "What it does"),
		t(pink.Subtext1, "  Applies exactly the user's PinkDark configs:"),
		t(pink.Subtext1, "  Hyprland, Kitty, Fish, Fastfetch, Waybar, Wofi,"),
		t(pink.Subtext1, "  Neovim, Firefox, GTK, KDE/Qt and Kvantum."),
		t(pink.Subtext1, "  Backups, verification and automatic rollback."),
		"",
		t(pink.Text, "Rules it follows"),
		t(pink.Subtext1, "  Installs nothing, removes nothing, never runs as root."),
		t(pink.Subtext1, "  Every file is backed up before it is written."),
		t(pink.Subtext1, "  Old arch-uwu leftovers (cats, includes) are removed."),
		"",
		t(pink.Overlay1, "I use Arch btw."),
	}
	out := []string{"", ""}
	out = append(out, box("About", body, canvasW, acc.Accent)...)
	out = append(out, a.mascotFooter("Esc back", canvasW))
	return out
}
