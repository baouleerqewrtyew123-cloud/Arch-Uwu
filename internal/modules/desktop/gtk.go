package desktop

import (
	"errors"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func catOf(c string) module.Category { return module.Category(c) }

// GTK3 and GTK4 share one stylesheet shape: named colors that libadwaita
// (GTK4) and the classic theme_* names (GTK3) both read, loaded through
// gtk.css. settings.ini gets one managed block (dark preference, icon theme).
func GTK3() *themed.Module { return gtk("gtk3", "GTK 3", "gtk-update-icon-cache", "gtk-3.0", true) }
func GTK4() *themed.Module { return gtk("gtk4", "GTK 4", "gtk4-update-icon-cache", "gtk-4.0", false) }

func gtk(id, name, bin, dir string, legacy bool) *themed.Module {
	s := importCSS(id, name, bin, dir, "gtk.css", string(module.CatGTKQt),
		func(p palette.Preset) string { return gtkCSS(p, legacy) })
	s.Options = []themed.Option{{Key: "icons", Label: "Icon theme", Default: "keep", Values: []themed.OptValue{
		{ID: "keep", Label: "keep mine"}, {ID: "Papirus-Dark", Label: "Papirus-Dark"}}}}
	s.Prepare = func(o themed.Opts) error {
		if v := o["icons"]; v != "" && v != "keep" && !iconThemeInstalled(v) {
			return errors.New(v + " is not installed (arch-uwu never installs themes)")
		}
		return nil
	}
	s.Edits = []themed.Edit{themed.BlockEdit("settings.ini prefers dark", func(d string) string { return d + "/settings.ini" },
		"#", id, false, func(_ string, _ palette.Preset, o themed.Opts) string {
			b := "[Settings]\ngtk-application-prefer-dark-theme=1"
			if v := o["icons"]; v != "" && v != "keep" {
				b += "\ngtk-icon-theme-name=" + v
			}
			return b
		})}
	return themed.New(s)
}

func gtkCSS(p palette.Preset, legacy bool) string {
	m := mocha
	r := strings.NewReplacer("{a}", hx(p.Accent), "{b}", hx(p.Secondary), "{base}", hx(m.Base), "{mantle}", hx(m.Mantle),
		"{crust}", hx(m.Crust), "{s0}", hx(m.Surface0), "{s1}", hx(m.Surface1), "{text}", hx(m.Text),
		"{red}", hx(m.Red), "{green}", hx(m.Green), "{yellow}", hx(m.Yellow), "{blue}", hx(m.Blue))
	s := r.Replace(`@define-color accent_color {a};
@define-color accent_bg_color {a};
@define-color accent_fg_color {base};
@define-color window_bg_color {base};
@define-color window_fg_color {text};
@define-color view_bg_color {base};
@define-color view_fg_color {text};
@define-color headerbar_bg_color {mantle};
@define-color headerbar_fg_color {text};
@define-color headerbar_border_color {s0};
@define-color card_bg_color {s0};
@define-color card_fg_color {text};
@define-color popover_bg_color {s0};
@define-color popover_fg_color {text};
@define-color dialog_bg_color {base};
@define-color dialog_fg_color {text};
@define-color sidebar_bg_color {mantle};
@define-color sidebar_fg_color {text};
@define-color destructive_bg_color {red};
@define-color destructive_color {red};
@define-color success_color {green};
@define-color warning_color {yellow};
@define-color error_color {red};
`)
	if legacy {
		s += r.Replace(`@define-color theme_bg_color {base};
@define-color theme_fg_color {text};
@define-color theme_base_color {base};
@define-color theme_text_color {text};
@define-color theme_selected_bg_color {a};
@define-color theme_selected_fg_color {base};
@define-color theme_unfocused_bg_color {base};
@define-color theme_unfocused_fg_color {text};
@define-color borders {s1};
@define-color link_color {blue};
`)
	}
	return s
}
