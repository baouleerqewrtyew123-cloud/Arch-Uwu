package apps

import (
	"errors"
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Yazi ships the theme as a flavor and selects it in theme.toml.
func Yazi() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "yazi", Name: "Yazi", Bin: "yazi", Dir: "yazi", Cat: module.CatApps, Cmt: hash,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "flavors/arch-uwu.yazi/flavor.toml", Body: yaziFlavor(p)}}
		},
		Edits: []themed.Edit{themed.ShadowEdit("theme.toml selects the flavor", in("theme.toml"), "yazi", flavorTable,
			func(string, palette.Preset, themed.Opts) string {
				return "[flavor]\ndark = \"arch-uwu\"\nlight = \"arch-uwu\""
			})},
	})
}

// flavorTable marks an existing [flavor] table: TOML forbids defining it twice.
func flavorTable(lines []string) ([]bool, error) {
	hit := make([]bool, len(lines))
	inside, top := false, true
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			top = false
			header, _, _ := strings.Cut(t, "#")
			inside = strings.TrimSpace(header) == "[flavor]"
		}
		if top && (strings.HasPrefix(t, "flavor.") || strings.HasPrefix(t, "flavor ") || strings.HasPrefix(t, "flavor=")) {
			return nil, errors.New("flavor is set with inline/dotted keys; turn it into a [flavor] table first")
		}
		hit[i] = inside && t != "" && !strings.HasPrefix(t, "#")
	}
	return hit, nil
}

func yaziFlavor(p palette.Preset) string {
	m := mocha
	r := strings.NewReplacer("{a}", hx(p.Accent), "{b}", hx(p.Secondary), "{base}", hx(m.Base),
		"{s0}", hx(m.Surface0), "{s1}", hx(m.Surface1), "{text}", hx(m.Text), "{dim}", hx(m.Overlay1),
		"{green}", hx(m.Green), "{red}", hx(m.Red), "{yellow}", hx(m.Yellow), "{teal}", hx(m.Teal),
		"{blue}", hx(m.Blue), "{pink}", hx(m.Pink))
	return fmt.Sprintf("%s", r.Replace(`
[mgr]
cwd = { fg = "{a}" }
find_keyword = { fg = "{yellow}", bold = true }
find_position = { fg = "{pink}", bold = true }
marker_copied = { fg = "{green}", bg = "{green}" }
marker_cut = { fg = "{red}", bg = "{red}" }
marker_marked = { fg = "{teal}", bg = "{teal}" }
marker_selected = { fg = "{a}", bg = "{a}" }
border_style = { fg = "{s1}" }

[tabs]
active = { fg = "{base}", bg = "{a}", bold = true }
inactive = { fg = "{a}", bg = "{s0}" }

[mode]
normal_main = { fg = "{base}", bg = "{a}", bold = true }
normal_alt = { fg = "{a}", bg = "{s0}" }
select_main = { fg = "{base}", bg = "{green}", bold = true }
select_alt = { fg = "{green}", bg = "{s0}" }
unset_main = { fg = "{base}", bg = "{pink}", bold = true }
unset_alt = { fg = "{pink}", bg = "{s0}" }

[status]
perm_type = { fg = "{a}" }
perm_read = { fg = "{yellow}" }
perm_write = { fg = "{red}" }
perm_exec = { fg = "{green}" }
perm_sep = { fg = "{dim}" }

[which]
mask = { bg = "{s0}" }
cand = { fg = "{a}" }
desc = { fg = "{b}" }

[input]
border = { fg = "{a}" }

[pick]
border = { fg = "{a}" }
active = { fg = "{b}", bold = true }

[confirm]
border = { fg = "{a}" }
title = { fg = "{a}" }

[cmp]
border = { fg = "{a}" }

[tasks]
border = { fg = "{a}" }
hovered = { fg = "{b}", bold = true }

[help]
border = { fg = "{a}" }
chord = { fg = "{b}" }

[filetype]
rules = [
  { mime = "**/image/*", fg = "{teal}" },
  { mime = "**/{audio,video}/*", fg = "{pink}" },
  { mime = "**/application/{zip,rar,7z*,tar,gzip,xz,zstd,bzip*}", fg = "{red}" },
  { url = "*", is = "orphan", bg = "{red}" },
  { url = "*", is = "exec", fg = "{green}" },
  { url = "*/", fg = "{a}" },
  { url = "*", fg = "{text}" },
]

[icon]
prepend_conds = [
  { if = "dir & hovered", text = "\uf07c", fg = "{b}" },
  { if = "dir", text = "\uf07b", fg = "{a}" },
]
`))
}
