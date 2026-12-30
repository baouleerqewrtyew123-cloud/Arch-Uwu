package desktop

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func repl(p palette.Preset) *strings.Replacer {
	m := mocha
	return strings.NewReplacer("{a}", hx(p.Accent), "{b}", hx(p.Secondary), "{base}", hx(m.Base),
		"{mantle}", hx(m.Mantle), "{crust}", hx(m.Crust), "{s0}", hx(m.Surface0), "{s1}", hx(m.Surface1),
		"{s2}", hx(m.Surface2), "{text}", hx(m.Text), "{dim}", hx(m.Overlay1), "{red}", hx(m.Red),
		"{winbg}", rgba(m.Base, alpha(p)), "{panel}", rgba(m.Mantle, alpha(p)), "{card}", rgba(m.Surface0, alpha(p)))
}

// SwayNC: ~/.config/swaync/style.css replaces the system stylesheet, so the
// file we import styles the whole notification center.
func SwayNC() *themed.Module {
	return themed.New(importCSS("swaync", "SwayNC", "swaync", "swaync", "style.css", string(module.CatApps),
		func(p palette.Preset) string {
			return repl(p).Replace(`* { font-family: sans-serif; font-size: 14px; }
.notification-row { outline: none; }
.notification-row:focus, .notification-row:hover { background: transparent; }
.notification { background: {card}; border: 2px solid {s1}; border-radius: 14px; margin: 6px 12px; padding: 0; }
.notification.critical { border-color: {red}; }
.notification-content { background: transparent; padding: 8px; }
.notification-default-action, .notification-action { background: transparent; color: {text}; border: none; border-radius: 14px; }
.notification-default-action:hover, .notification-action:hover { background: {s1}; }
.summary { color: {a}; font-weight: bold; }
.body, .time { color: {text}; }
.time { color: {dim}; }
.close-button { background: {s1}; color: {text}; border-radius: 100%; margin: 6px; padding: 2px; }
.close-button:hover { background: {a}; color: {base}; }
.control-center { background: {panel}; border: 2px solid {a}; border-radius: 16px; margin: 8px; }
.control-center-list { background: transparent; }
.widget-title { color: {a}; margin: 8px; font-size: 1.4em; }
.widget-title > button { background: {s0}; color: {text}; border: none; border-radius: 10px; }
.widget-title > button:hover { background: {a}; color: {base}; }
.widget-dnd { color: {text}; margin: 8px; }
.widget-dnd > switch { background: {s1}; border-radius: 10px; }
.widget-dnd > switch:checked { background: {a}; }
.widget-dnd > switch slider { background: {text}; border-radius: 10px; }
`)
		}, "swaync-client", "-rs"))
}

// Wlogout: the system style carries the button icons, so ours repeats them
// (url() fallbacks; a missing icon file only leaves the button without icon).
func Wlogout() *themed.Module {
	return themed.New(importCSS("wlogout", "wlogout", "wlogout", "wlogout", "style.css", string(module.CatLogin),
		func(p palette.Preset) string {
			s := repl(p).Replace(`* { background-image: none; font-family: sans-serif; font-size: 16px; }
window { background-color: {winbg}; }
button { color: {text}; background-color: {s0}; border: 2px solid transparent; border-radius: 16px;
    background-repeat: no-repeat; background-position: center; background-size: 25%; margin: 10px; }
button:focus, button:active, button:hover { background-color: {s1}; border-color: {a}; outline-style: none; }
`)
			for _, n := range []string{"lock", "logout", "suspend", "hibernate", "reboot", "shutdown"} {
				s += fmt.Sprintf("#%[1]s { background-image: image(url(\"/usr/share/wlogout/icons/%[1]s.png\"), url(\"/usr/local/share/wlogout/icons/%[1]s.png\")); }\n", n)
			}
			return s
		}))
}

// Dock is nwg-dock-hyprland. The dock has no live reload: restart it.
func Dock() *themed.Module {
	return themed.New(importCSS("nwg-dock", "nwg-dock-hyprland", "nwg-dock-hyprland", "nwg-dock-hyprland", "style.css", string(module.CatApps),
		func(p palette.Preset) string {
			return repl(p).Replace(`window { background: {panel}; border-radius: 16px; border: 1px solid {a}; }
#box { padding: 6px; }
button, image { background: none; border-style: none; box-shadow: none; color: {text}; }
button { padding: 4px; margin: 2px; border-radius: 10px; }
button:hover { background-color: {s1}; }
#active { border-bottom: 2px solid {a}; }
`)
		}))
}
