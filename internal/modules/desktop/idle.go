package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Hypridle and Hyprsunset change behaviour, not looks, so they are opt-in
// (option default "off") and refuse to touch a config the user wrote: the
// generated file IS ~/.config/hypr/hypridle.conf / hyprsunset.conf and is only
// created when no file of the user's exists. Formats are from the official
// Hyprland wiki (hypr-ecosystem/user/hypridle.md and hyprsunset.md).

func ownFileGuard(file string) func(string, themed.Opts) error {
	return func(dir string, _ themed.Opts) error {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err == nil && !strings.Contains(firstLines(string(b), 2), themed.Header) {
			return fmt.Errorf("you already have your own %s - arch-uwu never replaces a config that changes behaviour; edit it by hand", file)
		}
		return nil
	}
}

func offIf(key string) func(themed.Opts) bool {
	return func(o themed.Opts) bool { return o[key] == "off" || o[key] == "" }
}

// dpms returns the hyprctl commands that switch the screens off and on, in
// the syntax of the Hyprland generation the user runs (Lua config => new).
func dpms(dir string) (off, on string) {
	if isLua(dir) {
		return `hyprctl dispatch 'hl.dsp.dpms({ action = "disable" })'`, `hyprctl dispatch 'hl.dsp.dpms({ action = "enable" })'`
	}
	return "hyprctl dispatch dpms off", "hyprctl dispatch dpms on"
}

// Hypridle locks the session after N idle minutes and turns the screens off
// 30 s later. Needs hyprlock as the locker.
func Hypridle() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "hypridle", Name: "Hypridle (idle lock)", Bin: "hypridle", Needs: []string{"hyprlock"}, Dir: "hypr",
		Cat: module.CatLogin, Cmt: hash,
		Options: []themed.Option{{Key: "idle", Label: "Lock after", Default: "off", Values: []themed.OptValue{
			{ID: "off", Label: "off (opt-in)"}, {ID: "5", Label: "5 min"}, {ID: "10", Label: "10 min"}, {ID: "15", Label: "15 min"}}}},
		Off: offIf("idle"),
		Files: func(dir string, _ palette.Preset, o themed.Opts) []themed.File {
			mins, _ := strconv.Atoi(o["idle"])
			off, on := dpms(dir)
			return []themed.File{{Name: "hypridle.conf", Body: fmt.Sprintf(`general {
    lock_cmd = pidof hyprlock || hyprlock
    before_sleep_cmd = loginctl lock-session
    after_sleep_cmd = %[3]s
}

listener {
    timeout = %[1]d
    on-timeout = loginctl lock-session
}

listener {
    timeout = %[2]d
    on-timeout = %[4]s
    on-resume = %[3]s
}
`, mins*60, mins*60+30, on, off)}}
		},
		Requires:    ownFileGuard("hypridle.conf"),
		ExtraChecks: autostartCheck("hypridle"),
	})
}

// Hyprsunset applies a night-light profile: neutral from 07:00, warm from 21:00.
func Hyprsunset() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "hyprsunset", Name: "Hyprsunset (night light)", Bin: "hyprsunset", Dir: "hypr",
		Cat: module.CatEffects, Cmt: hash,
		Options: []themed.Option{{Key: "night", Label: "Evening color", Default: "off", Values: []themed.OptValue{
			{ID: "off", Label: "off (opt-in)"}, {ID: "4500", Label: "4500 K (mild)"}, {ID: "4000", Label: "4000 K"}, {ID: "3500", Label: "3500 K (warm)"}}}},
		Off: offIf("night"),
		Files: func(_ string, _ palette.Preset, o themed.Opts) []themed.File {
			t, _ := strconv.Atoi(o["night"])
			return []themed.File{{Name: "hyprsunset.conf", Body: fmt.Sprintf(`profile {
    time = 7:00
    identity = true
}

profile {
    time = 21:00
    temperature = %d
}
`, t)}}
		},
		Requires:    ownFileGuard("hyprsunset.conf"),
		ExtraChecks: autostartCheck("hyprsunset"),
	})
}
