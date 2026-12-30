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
		t(mocha.Text, fmt.Sprintf("arch-uwu %s - Catppuccin Mocha rice engine for an existing Arch Linux", Version)),
		"",
		t(mocha.Green, "What it does"),
		t(mocha.Subtext1, "  TUI, presets, backup & restore with automatic rollback, Femboyness,"),
		t(mocha.Subtext1, "  Hyprland (Lua + conf), Kitty, Fish, Fastfetch, Waybar, Rofi, 11 app themes,"),
		t(mocha.Subtext1, "  GTK 3/4, Qt + Kvantum, Hyprlock, SwayNC, wlogout, dock, Swappy,"),
		t(mocha.Subtext1, "  screenshot binds, Hypridle / Hyprsunset, wallpapers, cursors, sounds,"),
		t(mocha.Subtext1, "  animations, SDDM login theme (the only step that asks for sudo)."),
		t(mocha.Overlay0, "  Tested on Arch Linux with Hyprland."),
		"",
		t(mocha.Yellow, "Not implemented yet"),
		t(mocha.Subtext1, "  nwg-look, system font, folder icons (left out on purpose)."),
		"",
		t(mocha.Text, "Rules it follows"),
		t(mocha.Subtext1, "  Installs nothing, removes nothing, never runs as root (sudo only for SDDM)."),
		t(mocha.Subtext1, "  Never overwrites your config without a backup. No fake buttons."),
		"",
		t(mocha.Overlay1, "I use Arch btw."),
	}
	out := []string{"", ""}
	out = append(out, box("About", body, canvasW, acc.Accent)...)
	out = append(out, a.mascotFooter("Esc back", canvasW))
	return out
}
