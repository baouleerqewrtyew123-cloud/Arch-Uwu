// Package kitty themes the Kitty terminal via ~/.config/kitty/arch-uwu.conf
// and one managed `include` line in kitty.conf (created if missing).
package kitty

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// fonts are the Nerd Font families offered in the UI. "keep" leaves Kitty's
// own font settings alone. arch-uwu never installs fonts: Plan refuses a
// family that fontconfig does not know.
var fonts = []themed.OptValue{
	{ID: "keep", Label: "keep mine"},
	{ID: "JetBrainsMono Nerd Font", Label: "JetBrainsMono NF"},
	{ID: "FiraCode Nerd Font", Label: "FiraCode NF"},
	{ID: "Hack Nerd Font", Label: "Hack NF"},
	{ID: "CaskaydiaCove Nerd Font", Label: "CaskaydiaCove NF"},
	{ID: "Iosevka Nerd Font", Label: "Iosevka NF"},
}

var sizes = []themed.OptValue{
	{ID: "keep", Label: "keep mine"}, {ID: "11", Label: "11 pt"}, {ID: "12", Label: "12 pt"},
	{ID: "13", Label: "13 pt"}, {ID: "14", Label: "14 pt"},
}

var opacities = []themed.OptValue{
	{ID: "preset", Label: "by preset"}, {ID: "0.80", Label: "0.80"}, {ID: "0.90", Label: "0.90"},
	{ID: "0.95", Label: "0.95"}, {ID: "1.00", Label: "opaque"},
}

func New() *themed.Module {
	return themed.New(&themed.Spec{
		Options: []themed.Option{
			{Key: "font", Label: "Font", Values: fonts, Default: "keep"},
			{Key: "size", Label: "Font size", Values: sizes, Default: "keep"},
			{Key: "opacity", Label: "Opacity", Values: opacities, Default: "preset"},
		},
		Prepare:  prepare,
		Validate: validate,
		ID:       "kitty", Name: "Kitty", Bin: "kitty", Dir: "kitty", Cat: module.CatTerminal,
		Cmt: func(s string) string { return "# " + s },
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.conf", Body: body(p, o)}}
		},
		Main: "kitty.conf", MainCmt: "#",
		Include:   func(string) string { return "include arch-uwu.conf" },
		ReloadCmd: []string{"pkill", "-USR1", "-x", "kitty"}, // kitty reloads its config on SIGUSR1
	})
}

// installedFamilies asks fontconfig which families exist. Overridable in tests.
var installedFamilies = func(ctx context.Context) ([]string, error) {
	out, err := themed.Output(ctx, "fc-list", ":", "family")
	if err != nil {
		return nil, err
	}
	var fam []string
	for _, line := range strings.Split(string(out), "\n") {
		for _, f := range strings.Split(line, ",") {
			if f = strings.TrimSpace(f); f != "" {
				fam = append(fam, f)
			}
		}
	}
	return fam, nil
}

func prepare(o themed.Opts) error {
	f := o["font"]
	if f == "" || f == "keep" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fam, err := installedFamilies(ctx)
	if err != nil {
		return fmt.Errorf("cannot check whether the font %q is installed (fc-list failed: %v); choose \"keep mine\" or fix fontconfig", f, err)
	}
	for _, x := range fam {
		if strings.EqualFold(x, f) {
			return nil
		}
	}
	return fmt.Errorf("font %q is not installed (arch-uwu never installs fonts) - pick another font or \"keep mine\"", f)
}

// validate lets Kitty parse ONLY our file (--config) and print what it
// understood. Kitty logs rejected lines as "Ignoring invalid ..."; only that
// recognised message fails the apply. If kitty cannot run here (no display,
// old version) nothing is claimed.
func validate(ctx context.Context, path string, _ []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, _ := themed.Output(ctx, "kitty", "--config", path, "--debug-config")
	for _, line := range strings.Split(string(out), "\n") {
		l := strings.ToLower(line)
		if strings.Contains(l, "ignoring invalid") || strings.Contains(l, "invalid config") {
			return fmt.Errorf("kitty rejected %s: %s", path, strings.TrimSpace(line))
		}
	}
	return nil
}

func body(p palette.Preset, o themed.Opts) string {
	m, h := palette.Mocha, themed.Hex
	opacity := "0.90"
	if p.Calm {
		opacity = "0.97"
	}
	if v := o["opacity"]; v != "" && v != "preset" {
		opacity = v
	}
	s := fmt.Sprintf(`foreground %s
background %s
selection_foreground %s
selection_background %s
cursor %s
cursor_text_color %s
cursor_shape beam
cursor_beam_thickness 1.8
url_color %s
background_opacity %s
window_padding_width 10
active_border_color %s
inactive_border_color %s
tab_bar_style powerline
tab_powerline_style round
tab_bar_background %s
active_tab_foreground %s
active_tab_background %s
inactive_tab_foreground %s
inactive_tab_background %s
`, h(m.Text), h(m.Base), h(m.Base), h(p.Accent), h(p.Accent), h(m.Base), h(p.Accent), opacity,
		h(p.Accent), h(m.Surface1), h(m.Mantle), h(m.Base), h(p.Accent), h(m.Text), h(m.Surface0))
	if f := o["font"]; f != "" && f != "keep" {
		s += "font_family " + f + "\nbold_font auto\nitalic_font auto\nbold_italic_font auto\n"
	}
	if z := o["size"]; z != "" && z != "keep" {
		s += "font_size " + z + ".0\n"
	}
	ansi := [16]palette.RGB{m.Surface1, m.Red, m.Green, m.Yellow, m.Blue, m.Pink, m.Teal, m.Subtext1,
		m.Surface2, m.Red, m.Green, m.Yellow, m.Blue, m.Pink, m.Teal, m.Subtext0}
	for i, c := range ansi {
		s += fmt.Sprintf("color%d %s\n", i, h(c))
	}
	return s
}
