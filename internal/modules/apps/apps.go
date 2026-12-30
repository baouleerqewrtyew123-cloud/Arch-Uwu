// Package apps holds the application themes, one file per program.
// Each is a themed.Spec: our own theme file plus, where the program needs it,
// one reversible edit of the user's config. None of them imports another.
//
// The formats were checked against the programs' sources/man pages, but none
// of these has been run against the real program except where tests say so.
package apps

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// All returns a fresh instance of every module in this package.
func All() []*themed.Module {
	return []*themed.Module{
		Nvim(), Firefox(), Btop(), Yazi(), Cava(), Eza(), Bat(), Tmux(), Pipes(), Cbonsai(), Hyfetch(),
	}
}

var (
	mocha = palette.Mocha
	hx    = themed.Hex
)

func hash(s string) string { return "# " + s }

func in(name string) func(string) string {
	return func(dir string) string { return filepath.Join(dir, name) }
}

// output runs a command with a timeout and returns stdout+stderr.
func output(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	out, err := themed.Output(ctx, name, args...)
	return string(out), err
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

var onOff = []themed.OptValue{{ID: "off", Label: "off"}, {ID: "on", Label: "on"}}
