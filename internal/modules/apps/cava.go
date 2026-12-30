package apps

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Cava gets a lavender gradient through one managed [color] block. It is the
// last definition in the file, so it wins over earlier keys.
func Cava() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "cava", Name: "cava", Bin: "cava", Dir: "cava", Cat: module.CatApps, Cmt: hash,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.txt", Body: cavaColors(p) + "\n"}}
		},
		Edits: []themed.Edit{themed.BlockEdit("config carries the gradient", in("config"), "#", "cava", false,
			func(_ string, p palette.Preset, _ themed.Opts) string { return cavaColors(p) })},
		ReloadCmd: []string{"pkill", "-USR2", "-x", "cava"}, // reload colors only
	})
}

func cavaColors(p palette.Preset) string {
	var b strings.Builder
	b.WriteString("[color]\ntheme = 'none'\ngradient = 1\n")
	stops := []palette.RGB{mocha.Blue, p.Accent, p.Accent, p.Secondary, p.Secondary, mocha.Pink}
	if p.Calm {
		stops = []palette.RGB{mocha.Surface2, p.Accent}
	}
	for i, c := range stops {
		fmt.Fprintf(&b, "gradient_color_%d = '%s'\n", i+1, hx(c))
	}
	return strings.TrimRight(b.String(), "\n")
}
