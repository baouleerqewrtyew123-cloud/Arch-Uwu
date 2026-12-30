// Package fish themes Fish through its own ~/.config/fish/conf.d/arch-uwu.fish
// (autoloaded, config.fish is never touched). It also defines the greeting
// (runs Fastfetch once per session tree), a prompt, `sudo uwu`, `www` and
// zoxide init. conf.d runs before config.fish, so a fish_greeting/fish_prompt
// defined by the user later still wins.
package fish

import (
	"context"
	"fmt"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func New() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "fish", Name: "Fish", Bin: "fish", Dir: "fish/conf.d", Cat: module.CatTerminal,
		Cmt: func(s string) string { return "# " + s },
		// `fish -n` only parses the file, it executes nothing.
		Validate: func(ctx context.Context, path string, _ []byte) error {
			if err := themed.Run(ctx, "fish", "-n", path); err != nil {
				return fmt.Errorf("fish -n rejected %s: %w", path, err)
			}
			return nil
		},
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.fish", Body: body(p)}}
		},
	})
}

func body(p palette.Preset) string {
	m := palette.Mocha
	x := func(c palette.RGB) string { return c.Hex() }
	sugg := palette.Lerp(p.Accent, m.Base, 0.55)
	return fmt.Sprintf(`set -g fish_color_normal %[1]s
set -g fish_color_command %[2]s
set -g fish_color_keyword %[3]s
set -g fish_color_param %[4]s
set -g fish_color_quote %[5]s
set -g fish_color_redirection %[6]s
set -g fish_color_end %[7]s
set -g fish_color_error %[8]s
set -g fish_color_operator %[6]s
set -g fish_color_escape %[9]s
set -g fish_color_comment %[10]s
set -g fish_color_selection --background=%[11]s
set -g fish_color_autosuggestion %[12]s
set -g fish_pager_color_prefix %[2]s
set -g fish_pager_color_completion %[1]s
set -g fish_pager_color_description %[10]s
set -g fish_pager_color_progress %[10]s
set -g fish_pager_color_selected_background --background=%[11]s

# Fastfetch once per session tree: the exported flag stops nested shells.
function fish_greeting
    if not set -q ARCH_UWU_FETCHED; and command -sq fastfetch
        set -gx ARCH_UWU_FETCHED 1
        if test -f ~/.config/fastfetch/arch-uwu.jsonc
            fastfetch -c ~/.config/fastfetch/arch-uwu.jsonc
        else
            fastfetch
        end
    end
end

function fish_prompt
    set -l last $status
    set_color %[2]s
    echo -n (prompt_pwd)
    if test $last -ne 0
        set_color %[8]s
    else
        set_color %[3]s
    end
    echo -n ' ❯ '
    set_color normal
end

# sudo uwu is a joke; everything else is passed straight to the real sudo.
function sudo
    if test "$argv[1]" = uwu
        echo "sudo uwu: permission granted, nya~"
    else
        command sudo $argv
    end
end

alias www 'xdg-open https://wiki.archlinux.org'

if status is-interactive; and command -sq zoxide
    zoxide init fish | source
end
`, x(m.Text), x(p.Accent), x(p.Secondary), x(m.Flamingo), x(m.Green), x(m.Pink), x(m.Peach), x(m.Red),
		x(m.Maroon), x(m.Overlay0), x(m.Surface1), x(sugg))
}
