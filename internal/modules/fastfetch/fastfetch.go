// Package fastfetch generates ~/.config/fastfetch/arch-uwu.jsonc and a cat
// logo. The user's own config.jsonc is not touched; the Fish module starts
// Fastfetch with `-c arch-uwu.jsonc`. Running plain `fastfetch` by hand still
// uses the user's config (use `fastfetch -c ~/.config/fastfetch/arch-uwu.jsonc`).
package fastfetch

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// cats are the selectable logos. Each line starts with $1 so Fastfetch paints
// it with the preset accent (logo.color."1").
var cats = []struct{ id, label, art string }{
	{"classic", "Classic", "   /\\_/\\\n  ( o.o )\n   > ^ <\n  uwu"},
	{"sitting", "Sitting", "  /\\_/\\\n ( o.o )\n  > ^ <\n /|   |\\\n(_|___|_)"},
	{"sleepy", "Sleepy", "   |\\_/|  z\n   (-.-) z\n  c(\")(\")"},
	{"kawaii", "Kawaii", "  /\\_/\\\n ( ^.^ )\n  >(v)<\n (_) (_)"},
	{"loaf", "Loaf", "   /\\_/\\\n  ( -.- )\n (  >_<  )\n  \\_____/"},
}

func logoFor(id string) string {
	art := cats[0].art
	for _, c := range cats {
		if c.id == id {
			art = c.art
		}
	}
	lines := strings.Split(art, "\n")
	for i, l := range lines {
		lines[i] = "$1" + l
	}
	return strings.Join(lines, "\n") + "\n"
}

func catValues() []themed.OptValue {
	var v []themed.OptValue
	for _, c := range cats {
		v = append(v, themed.OptValue{ID: c.id, Label: c.label})
	}
	return v
}

func New() *themed.Module {
	return themed.New(&themed.Spec{
		Options: []themed.Option{{Key: "cat", Label: "Cat logo", Values: catValues(), Default: "classic"}},
		ID:      "fastfetch", Name: "Fastfetch", Bin: "fastfetch", Dir: "fastfetch", Cat: module.CatTerminal,
		Cmt: func(s string) string { return "// " + s },
		Validate: func(ctx context.Context, path string, data []byte) error {
			var lines []string
			for _, l := range strings.Split(string(data), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(l), "//") {
					lines = append(lines, l)
				}
			}
			if !json.Valid([]byte(strings.Join(lines, "\n"))) {
				return fmt.Errorf("%s is not valid JSON", path)
			}
			// Let Fastfetch itself load the config (read-only, prints to a pipe).
			// Only a non-zero exit is an error; the message is Fastfetch's own.
			cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			if out, err := themed.Output(cctx, "fastfetch", "-c", path, "--pipe"); err != nil {
				msg := strings.TrimSpace(string(out))
				if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
					msg = msg[i+1:]
				}
				return fmt.Errorf("fastfetch rejected %s: %v %s", path, err, msg)
			}
			return nil
		},
		Files: func(dir string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{
				{Name: "arch-uwu.jsonc", Body: config(filepath.Join(dir, "arch-uwu-logo.txt"), p)},
				{Name: "arch-uwu-logo.txt", Body: logoFor(o["cat"]), Raw: true},
			}
		},
	})
}

func ansi(c palette.RGB) string { return fmt.Sprintf("38;2;%d;%d;%d", c.R, c.G, c.B) }

func config(logoPath string, p palette.Preset) string {
	m := palette.Mocha
	return fmt.Sprintf(`{
  "logo": { "type": "file", "source": %q, "color": { "1": %q }, "padding": { "top": 1, "right": 3 } },
  "display": { "separator": " ➜  ", "color": { "keys": %q, "title": %q, "separator": %q } },
  "modules": [
    "title",
    { "type": "custom", "format": "nya~ your Arch looks cute today" },
    "separator",
    { "type": "os", "key": "OS" },
    { "type": "kernel", "key": "Kernel" },
    { "type": "uptime", "key": "Uptime" },
    { "type": "wm", "key": "WM" },
    { "type": "shell", "key": "Shell" },
    { "type": "terminal", "key": "Terminal" },
    { "type": "cpu", "key": "CPU" },
    { "type": "gpu", "key": "GPU" },
    { "type": "memory", "key": "RAM" },
    "break",
    { "type": "colors", "symbol": "circle" }
  ]
}
`, logoPath, ansi(p.Accent), ansi(p.Accent), ansi(p.Secondary), ansi(m.Overlay1))
}
