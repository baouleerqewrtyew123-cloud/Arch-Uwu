package apps

import (
	"errors"
	"os"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const batThemeName = "Catppuccin Mocha"

// Bat selects the Catppuccin theme that ships with bat (no cache build). The
// syntax colors are the same for every preset.
func Bat() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "bat", Name: "bat", Bin: "bat", Dir: "bat", Cat: module.CatApps, Cmt: hash,
		Ready: func(string) error {
			for _, v := range []string{"BAT_THEME", "BAT_CONFIG_PATH", "BAT_CONFIG_DIR"} {
				if os.Getenv(v) != "" {
					return errors.New(v + " is set and would override the config file - unset it first")
				}
			}
			return nil
		},
		Requires: func(string, themed.Opts) error {
			out, err := output("bat", "--list-themes", "--color=never")
			if err != nil || !strings.Contains(out, batThemeName) {
				return errors.New("this bat has no built-in \"" + batThemeName + "\" theme (update bat) - skipped")
			}
			return nil
		},
		Files: func(string, palette.Preset, themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.txt", Body: "# bat theme: " + batThemeName + "\n"}}
		},
		Edits: []themed.Edit{themed.ShadowEdit("config selects Catppuccin Mocha", in("config"), "bat",
			func(lines []string) ([]bool, error) {
				hit := make([]bool, len(lines))
				for i, l := range lines {
					t := strings.TrimSpace(l)
					hit[i] = strings.HasPrefix(t, "--theme=") || strings.HasPrefix(t, "--theme ")
				}
				return hit, nil
			},
			func(string, palette.Preset, themed.Opts) string { return `--theme="` + batThemeName + `"` })},
	})
}
