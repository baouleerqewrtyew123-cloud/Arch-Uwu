package desktop

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Qt5ct/Qt6ct write colors/arch-uwu.conf and one managed [Appearance] block
// at the end of qt?ct.conf (QSettings lets the later key win). The apps only
// read it when QT_QPA_PLATFORMTHEME=qt5ct|qt6ct is set in the session; the
// "Qt apps load qt?ct" check reads that from the Hyprland config (both
// syntaxes), environment.d, /etc/environment or the process environment.
func Qt5ct() *themed.Module { return qt("qt5ct", "Qt5 (qt5ct)", "qt6ct", false) }
func Qt6ct() *themed.Module { return qt("qt6ct", "Qt6 (qt6ct)", "qt5ct", true) }

func qt(bin, name, other string, qt6 bool) *themed.Module {
	return themed.New(&themed.Spec{
		ID: bin, Name: name, Bin: bin, Dir: bin, Cat: module.CatGTKQt, Cmt: semi,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "colors/arch-uwu.conf", Body: qtColors(p, qt6)}}
		},
		ExtraChecks: qtPlatformCheck(bin, other),
		Edits: []themed.Edit{themed.BlockEdit(bin+".conf loads the color scheme",
			func(d string) string { return filepath.Join(d, bin+".conf") }, ";", bin, false,
			func(dir string, _ palette.Preset, _ themed.Opts) string {
				return fmt.Sprintf("[Appearance]\ncolor_scheme_path=%s\ncustom_palette=true",
					filepath.Join(dir, "colors", "arch-uwu.conf"))
			})},
	})
}

// qtColors lists the QPalette roles in qt?ct order, as #aarrggbb.
func qtColors(p palette.Preset, qt6 bool) string {
	m := mocha
	c := func(x palette.RGB) string { return "#ff" + x.Hex() }
	active := []palette.RGB{m.Text, m.Surface0, m.Surface2, m.Surface1, m.Crust, m.Mantle, // WindowText Button Light Midlight Dark Mid
		m.Text, m.Text, m.Text, m.Base, m.Base, m.Crust, // Text BrightText ButtonText Base Window Shadow
		p.Accent, m.Base, m.Blue, m.Mauve, m.Surface0, m.Base, // Highlight HighlightedText Link LinkVisited AlternateBase NoRole
		m.Surface0, m.Text, m.Overlay1} // ToolTipBase ToolTipText PlaceholderText
	if qt6 {
		active = append(active, p.Accent) // Accent role (Qt 6.6+)
	}
	disabled := append([]palette.RGB{}, active...)
	for _, i := range []int{0, 6, 8} { // WindowText, Text, ButtonText
		disabled[i] = m.Overlay0
	}
	disabled[12] = m.Surface2
	list := func(cs []palette.RGB) string {
		out := make([]string, len(cs))
		for i, x := range cs {
			out[i] = c(x)
		}
		return strings.Join(out, ", ")
	}
	return "[ColorScheme]\nactive_colors=" + list(active) + "\ndisabled_colors=" + list(disabled) +
		"\ninactive_colors=" + list(active) + "\n"
}
