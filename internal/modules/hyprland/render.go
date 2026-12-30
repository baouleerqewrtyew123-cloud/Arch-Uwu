package hyprland

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Directive is one Hyprland setting. It is the single source of truth for
// both the generated config file and the live `hyprctl keyword` preview, so
// the preview can never drift from what Apply writes.
type Directive struct {
	Section string // "general", "decoration", "decoration:blur", "animations", ...
	Key     string
	Value   string
}

// Keyword returns the name `hyprctl keyword` expects.
func (d Directive) Keyword() string {
	if d.Section == "animations" && d.Key != "enabled" {
		return d.Key // bezier / animation are top-level keywords
	}
	return d.Section + ":" + d.Key
}

func rgba(c palette.RGB, alpha string) string { return "rgba(" + c.Hex() + alpha + ")" }

func pct(v int) string { return fmt.Sprintf("%.2f", float64(v)/100) }

func onOff(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Directives expands settings into the ordered list of Hyprland directives.
func (s Settings) Directives() []Directive {
	st := s
	st.Clamp()
	p, _ := palette.ByID(st.Preset)

	active := rgba(p.Accent, "ee")
	if p.Secondary != p.Accent {
		active += " " + rgba(p.Secondary, "ee") + " 45deg"
	}
	inactive := rgba(palette.Mocha.Surface1, "aa")

	d := []Directive{
		{"general", "border_size", fmt.Sprint(st.BorderSize)},
		{"general", "gaps_in", fmt.Sprint(st.GapsIn)},
		{"general", "gaps_out", fmt.Sprint(st.GapsOut)},
		{"general", "col.active_border", active},
		{"general", "col.inactive_border", inactive},

		{"decoration", "rounding", fmt.Sprint(st.Rounding)},
		{"decoration", "active_opacity", pct(st.ActiveOpacity)},
		{"decoration", "inactive_opacity", pct(st.InactiveOpacity)},
		{"decoration:blur", "enabled", onOff(st.Blur)},
		{"decoration:blur", "size", fmt.Sprint(st.BlurSize)},
		{"decoration:blur", "passes", fmt.Sprint(st.BlurPasses)},
		{"decoration:shadow", "enabled", onOff(st.ShadowRange > 0)},
		{"decoration:shadow", "range", fmt.Sprint(st.ShadowRange)},
		{"decoration:shadow", "render_power", "3"},
		{"decoration:shadow", "color", rgba(palette.Mocha.Crust, "ee")},

		{"animations", "enabled", onOff(st.Animations)},
	}
	if st.Animations {
		d = append(d, animDirectives(st)...)
	}
	return d
}

// Header marks files this module generated. Remove refuses to delete a file
// without it, so a user's own arch-uwu.conf is never touched.
const Header = "# managed by arch-uwu (hyprland module) - edit through arch-uwu, changes may be overwritten"

// render produces the contents of arch-uwu.conf.
func render(s Settings) []byte {
	st := s
	st.Clamp()
	p, _ := palette.ByID(st.Preset)

	var b strings.Builder
	if IsLua() {
		fmt.Fprintf(&b, "%s\n-- preset: %s\n%s\n%s", LuaHeader, p.Name, strings.TrimRight(animHeader(st, "--"), "\n"), luaStatements(st.Directives()))
		return []byte(b.String())
	}
	b.WriteString(Header + "\n")
	fmt.Fprintf(&b, "# preset: %s\n%s\n", p.Name, strings.TrimRight(animHeader(st, "#"), "\n"))

	// Group by top-level section, keeping first-appearance order.
	var tops []string
	byTop := map[string][]Directive{}
	for _, d := range st.Directives() {
		top, _, _ := strings.Cut(d.Section, ":")
		if _, ok := byTop[top]; !ok {
			tops = append(tops, top)
		}
		byTop[top] = append(byTop[top], d)
	}
	for _, top := range tops {
		fmt.Fprintf(&b, "%s {\n", top)
		var subs []string
		bySub := map[string][]Directive{}
		for _, d := range byTop[top] {
			_, sub, _ := strings.Cut(d.Section, ":")
			if sub == "" {
				writeDirective(&b, "    ", d)
				continue
			}
			if _, ok := bySub[sub]; !ok {
				subs = append(subs, sub)
			}
			bySub[sub] = append(bySub[sub], d)
		}
		for _, sub := range subs {
			fmt.Fprintf(&b, "    %s {\n", sub)
			for _, d := range bySub[sub] {
				writeDirective(&b, "        ", d)
			}
			b.WriteString("    }\n")
		}
		b.WriteString("}\n\n")
	}
	return []byte(strings.TrimRight(b.String(), "\n") + "\n")
}

func writeDirective(b *strings.Builder, indent string, d Directive) {
	fmt.Fprintf(b, "%s%s = %s\n", indent, d.Key, d.Value)
}
