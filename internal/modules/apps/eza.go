package apps

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Eza replaces eza/theme.yml (eza has no include; the original is kept) and
// can add ls aliases with icons for Fish.
func Eza() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "eza", Name: "eza", Bin: "eza", Dir: "eza", Cat: module.CatApps, Cmt: hash,
		Options: []themed.Option{{Key: "aliases", Label: "Fish aliases", Values: onOff, Default: "off"}},
		Ready: func(dir string) error {
			if v := os.Getenv("EZA_CONFIG_DIR"); v != "" && v != dir {
				return errors.New("EZA_CONFIG_DIR points elsewhere (" + v + ") - skipped")
			}
			return nil
		},
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{
				{Name: "arch-uwu.txt", Body: "# accent " + hx(p.Accent) + "\n"},
				{Name: "../fish/conf.d/arch-uwu-eza.fish", Absent: o["aliases"] != "on", Body: ezaAliases},
			}
		},
		Takeover: &themed.Takeover{
			Label: "theme.yml is the arch-uwu theme", Cmt: hash,
			Candidates: []string{"theme.yml"}, Create: "theme.yml",
			Enabled: func(themed.Opts) bool { return true },
			Body:    func(p palette.Preset, _ themed.Opts) string { return ezaTheme(p) },
		},
	})
}

const ezaAliases = `alias ls 'eza --icons=auto --group-directories-first'
alias ll 'eza -l --icons=auto --group-directories-first --git'
alias la 'eza -la --icons=auto --group-directories-first --git'
`

func ezaTheme(p palette.Preset) string {
	m := mocha
	var b strings.Builder
	section := func(name string, kv ...any) {
		b.WriteString(name + ":\n")
		for i := 0; i < len(kv); i += 2 {
			fmt.Fprintf(&b, "  %s: {foreground: \"%s\"}\n", kv[i], hx(kv[i+1].(palette.RGB)))
		}
	}
	section("filekinds", "normal", m.Text, "directory", p.Accent, "symlink", m.Teal, "pipe", m.Overlay1,
		"block_device", m.Peach, "char_device", m.Peach, "socket", m.Pink, "special", p.Secondary,
		"executable", m.Green, "mount_point", p.Secondary)
	section("perms", "user_read", m.Yellow, "user_write", m.Red, "user_execute_file", m.Green,
		"user_execute_other", m.Green, "group_read", m.Yellow, "group_write", m.Red, "group_execute", m.Green,
		"other_read", m.Yellow, "other_write", m.Red, "other_execute", m.Green)
	section("size", "number_byte", m.Subtext1, "number_kilo", p.Accent, "number_mega", p.Secondary,
		"number_giga", m.Pink, "number_huge", m.Red, "unit_byte", m.Overlay1, "unit_kilo", m.Overlay1,
		"unit_mega", m.Overlay1, "unit_giga", m.Overlay1, "unit_huge", m.Overlay1)
	section("users", "user_you", p.Accent, "user_other", m.Subtext0, "group_yours", p.Secondary, "group_other", m.Overlay1)
	section("git", "new", m.Green, "modified", m.Yellow, "deleted", m.Red, "renamed", m.Teal, "ignored", m.Overlay0, "conflicted", m.Maroon)
	for _, kv := range []struct {
		k string
		c palette.RGB
	}{{"punctuation", m.Overlay1}, {"date", p.Secondary}, {"header", p.Accent}, {"symlink_path", m.Teal}, {"broken_symlink", m.Red}} {
		fmt.Fprintf(&b, "%s: {foreground: \"%s\"}\n", kv.k, hx(kv.c))
	}
	return b.String()
}
