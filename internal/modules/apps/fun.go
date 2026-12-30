package apps

// pipes.sh and cbonsai have no config files, so they are themed with a small
// Fish function that passes palette color indices. Flags typed by the user
// come later on the command line and still win.

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func fishCheck(ctx context.Context, path string, _ []byte) error {
	if err := themed.Run(ctx, "fish", "-n", path); err != nil {
		return fmt.Errorf("fish -n rejected %s: %w", path, err)
	}
	return nil
}

func ix(c palette.RGB) int { return palette.Xterm256(c) }

func Pipes() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "pipes", Name: "pipes.sh", Bin: "pipes.sh", Needs: []string{"fish"}, Dir: "fish/conf.d",
		Cat: module.CatApps, Cmt: hash, Validate: fishCheck,
		Options: []themed.Option{{Key: "pipes", Label: "Pipes", Default: "3", Values: []themed.OptValue{
			{ID: "1", Label: "1"}, {ID: "3", Label: "3"}, {ID: "5", Label: "5"}}}},
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu-pipes.fish", Body: fmt.Sprintf(
				"function pipes.sh\n    command pipes.sh -p %s -c %d -c %d -c %d $argv\nend\n",
				o["pipes"], ix(p.Accent), ix(p.Secondary), ix(mocha.Blue))}}
		},
	})
}

func Cbonsai() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "cbonsai", Name: "cbonsai", Bin: "cbonsai", Needs: []string{"fish"}, Dir: "fish/conf.d",
		Cat: module.CatApps, Cmt: hash, Validate: fishCheck,
		Requires: func(string, themed.Opts) error {
			if out, _ := output("cbonsai", "--help"); !strings.Contains(out, "--color") {
				return errors.New("this cbonsai has no --color option (needs 1.4+) - skipped")
			}
			return nil
		},
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			// order: dark leaves, dark wood, light leaves, light wood
			return []themed.File{{Name: "arch-uwu-cbonsai.fish", Body: fmt.Sprintf(
				"function cbonsai\n    command cbonsai --color=%d,%d,%d,%d $argv\nend\n",
				ix(p.Secondary), ix(mocha.Overlay1), ix(p.Accent), ix(mocha.Flamingo))}}
		},
	})
}
