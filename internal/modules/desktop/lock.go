package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Hyprlock keeps hyprlang syntax (also on Lua Hyprland). The palette goes to
// arch-uwu-lock.conf; the opt-in "lavender" layout REPLACES hyprlock.conf
// (Takeover: your copy is kept and restored). Wallpaper backgrounds are a
// opt-in: with the "wallpaper" background the lock screen shows the copy of the current wallpaper that the Wallpapers manager keeps.
func Hyprlock() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "hyprlock", Name: "Hyprlock", Bin: "hyprlock", Dir: "hypr", Cat: module.CatLogin, Cmt: hash,
		Options: []themed.Option{{Key: "layout", Label: "Lock screen", Default: "keep", Values: []themed.OptValue{
			{ID: "keep", Label: "keep mine"}, {ID: "lavender", Label: "arch-uwu look"}}},
			{Key: "background", Label: "Lock background", Default: "color", Values: []themed.OptValue{
				{ID: "color", Label: "flat color"}, {ID: "wallpaper", Label: "my wallpaper"}}}},
		Requires: func(_ string, o themed.Opts) error {
			if o["layout"] == "lavender" && o["background"] == "wallpaper" && LockImage() == "" {
				return errors.New("no wallpaper image for the lock screen yet - choose a wallpaper in Wallpapers first")
			}
			return nil
		},
		ExtraChecks: func(_ string, _ palette.Preset, o themed.Opts) []module.Check {
			if o["layout"] != "lavender" || o["background"] != "wallpaper" {
				return nil
			}
			dir, _ := os.UserConfigDir()
			b, _ := os.ReadFile(filepath.Join(dir, "hypr", "hyprlock.conf"))
			m := lockPathRe.FindStringSubmatch(string(b))
			ok := m != nil && fileExists(m[1])
			d := "no image path in hyprlock.conf"
			if m != nil {
				d = m[1]
			}
			return []module.Check{{Name: "lock screen background image exists", OK: ok, Detail: d}}
		},
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu-lock.conf", Body: lockVars(p)}}
		},
		Takeover: &themed.Takeover{
			Label: "hyprlock.conf uses the arch-uwu look", Cmt: hash,
			Candidates: []string{"hyprlock.conf"}, Create: "hyprlock.conf",
			Enabled: func(o themed.Opts) bool { return o["layout"] == "lavender" },
			Body:    lockBody,
		},
	})
}

func rgb(c palette.RGB) string { return "rgb(" + c.Hex() + ")" }

func lockVars(p palette.Preset) string {
	m := mocha
	return fmt.Sprintf("$base = %s\n$mantle = %s\n$surface = %s\n$text = %s\n$accent = %s\n$accent2 = %s\n$red = %s\n",
		rgb(m.Base), rgb(m.Mantle), rgb(m.Surface0), rgb(m.Text), rgb(p.Accent), rgb(p.Secondary), rgb(m.Red))
}

var lockPathRe = regexp.MustCompile(`(?m)^\s*path = (/\S.*)$`)

func lockBody(p palette.Preset, o themed.Opts) string {
	dir, _ := os.UserConfigDir()
	src := filepath.Join(dir, "hypr", "arch-uwu-lock.conf")
	bg := "    color = $base\n"
	if img := LockImage(); o["background"] == "wallpaper" && img != "" {
		bg = "    path = " + img + "\n    color = $base\n    blur_passes = 2\n    blur_size = 4\n    brightness = 0.6\n"
	}
	r := strings.NewReplacer("{src}", src, "{bg}", bg)
	return r.Replace(`
source = {src}

general {
    hide_cursor = true
}

background {
    monitor =
{bg}}

input-field {
    monitor =
    size = 300, 50
    outline_thickness = 3
    dots_size = 0.25
    dots_spacing = 0.2
    dots_center = true
    outer_color = $accent
    inner_color = $surface
    font_color = $text
    check_color = $accent2
    fail_color = $red
    fade_on_empty = true
    placeholder_text = Password...
    rounding = 16
    position = 0, -80
    halign = center
    valign = center
}

label {
    monitor =
    text = $TIME
    color = $text
    font_size = 90
    position = 0, 120
    halign = center
    valign = center
}

label {
    monitor =
    text = Hi, $USER
    color = $accent
    font_size = 20
    position = 0, 40
    halign = center
    valign = center
}
`)
}
