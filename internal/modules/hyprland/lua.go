package hyprland

// Hyprland 0.55 made Lua the config language and 0.57 removed hyprland.conf
// support altogether. When ~/.config/hypr/hyprland.lua exists it is THE
// config (a hyprland.conf next to it is ignored by Hyprland), so we follow
// the same rule.

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	luaMain    = "hyprland.lua"
	luaManaged = "arch-uwu.lua"
	// LuaHeader marks the generated Lua file.
	LuaHeader = "-- managed by arch-uwu (hyprland module) - edit through arch-uwu, changes may be overwritten"
)

// IsLua reports whether this system is configured in Lua.
func IsLua() bool {
	d := configDir()
	if d == "" {
		return false
	}
	_, err := os.Stat(d + "/" + luaMain)
	return err == nil
}

var versionRe = regexp.MustCompile(`(?m)^Hyprland v?(\d+)\.(\d+)`)

// ignoresConf reports whether the installed Hyprland is known to no longer
// read hyprland.conf. An unreadable version claims nothing.
func ignoresConf() bool {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	for _, bin := range []string{"Hyprland", "hyprland"} {
		if _, err := lookPath(bin); err != nil {
			continue
		}
		out, err := runCmd(ctx, bin, "--version")
		if err != nil {
			return false
		}
		m := versionRe.FindSubmatch(out)
		if m == nil {
			return false
		}
		major, _ := strconv.Atoi(string(m[1]))
		minor, _ := strconv.Atoi(string(m[2]))
		return major > 0 || minor >= 57
	}
	return false
}

func luaValue(d Directive) string {
	v := d.Value
	if strings.HasPrefix(v, "rgba(") {
		f := strings.Fields(v)
		if len(f) == 1 {
			return strconv.Quote(v)
		}
		angle := strings.TrimSuffix(f[len(f)-1], "deg")
		var colors []string
		for _, c := range f[:len(f)-1] {
			colors = append(colors, strconv.Quote(c))
		}
		return fmt.Sprintf("{ colors = { %s }, angle = %s }", strings.Join(colors, ", "), angle)
	}
	return v // numbers and booleans are valid Lua as they are
}

type luaTable struct {
	keys []string
	vals map[string]string
	subs map[string]*luaTable
}

func newTable() *luaTable {
	return &luaTable{vals: map[string]string{}, subs: map[string]*luaTable{}}
}

func (t *luaTable) set(path []string, v string) {
	k := path[0]
	if _, a := t.vals[k]; !a {
		if _, b := t.subs[k]; !b {
			t.keys = append(t.keys, k)
		}
	}
	if len(path) == 1 {
		t.vals[k] = v
		return
	}
	if t.subs[k] == nil {
		t.subs[k] = newTable()
	}
	t.subs[k].set(path[1:], v)
}

func (t *luaTable) write(b *strings.Builder, indent string) {
	for _, k := range t.keys {
		if s := t.subs[k]; s != nil {
			fmt.Fprintf(b, "%s%s = {\n", indent, k)
			s.write(b, indent+"    ")
			fmt.Fprintf(b, "%s},\n", indent)
			continue
		}
		fmt.Fprintf(b, "%s%s = %s,\n", indent, k, t.vals[k])
	}
}

// luaStatements renders the directives as Lua. It is used both for the file
// and for the live preview (`hyprctl eval`), so the two cannot drift.
func luaStatements(ds []Directive) string {
	root := newTable()
	var calls []string
	for _, d := range ds {
		switch {
		case d.Section == "animations" && d.Key == "bezier":
			f := strings.Split(d.Value, ",")
			for i := range f {
				f[i] = strings.TrimSpace(f[i])
			}
			calls = append(calls, fmt.Sprintf(`hl.curve(%q, { type = "bezier", points = { { %s, %s }, { %s, %s } } })`,
				f[0], f[1], f[2], f[3], f[4]))
		case d.Section == "animations" && d.Key == "animation":
			f := strings.Split(d.Value, ",")
			for i := range f {
				f[i] = strings.TrimSpace(f[i])
			}
			if f[1] != "1" {
				calls = append(calls, fmt.Sprintf(`hl.animation({ leaf = %q, enabled = false })`, f[0]))
				break
			}
			s := fmt.Sprintf(`hl.animation({ leaf = %q, enabled = true, speed = %s, bezier = %q`, f[0], f[2], f[3])
			if len(f) > 4 {
				s += fmt.Sprintf(", style = %q", strings.Join(f[4:], ", "))
			}
			calls = append(calls, s+" })")
		default:
			path := strings.Split(d.Section, ":")
			path = append(path, strings.Split(d.Key, ".")...)
			root.set(path, luaValue(d))
		}
	}
	var b strings.Builder
	b.WriteString("hl.config({\n")
	root.write(&b, "    ")
	b.WriteString("})\n")
	for _, c := range calls {
		b.WriteString(c + "\n")
	}
	return b.String()
}

var luaAnim = regexp.MustCompile(`^hl\.animation\(\{ leaf = "([^"]+)", enabled = (true|false)(?:, speed = ([0-9.]+), bezier = "([^"]+)"(?:, style = "([^"]+)")?)? \}\)$`)

// parseLua reads back the file luaStatements produced into the same shape as
// parseConf. It understands our own layout only, which is all we need.
func parseLua(data string) parsed {
	p := parsed{kv: map[string]string{}, multi: map[string][]string{}}
	var stack []string
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "--"):
		case strings.HasPrefix(line, "hl.animation("):
			if m := luaAnim.FindStringSubmatch(line); m != nil {
				on := "0"
				if m[2] == "true" {
					on = "1"
				}
				f := []string{m[1], on}
				if on == "1" {
					f = append(f, m[3], m[4])
					if m[5] != "" {
						f = append(f, m[5])
					}
				}
				p.multi["animations:animation"] = append(p.multi["animations:animation"], strings.Join(f, ", "))
			}
		case strings.HasPrefix(line, "hl."):
		case strings.HasSuffix(line, "= {"):
			stack = append(stack, strings.TrimSpace(strings.TrimSuffix(line, "= {")))
		case line == "}," || line == "})" || line == "}":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			k, v, ok := strings.Cut(strings.TrimSuffix(line, ","), "=")
			if !ok {
				continue
			}
			key := strings.Join(append(append([]string{}, stack...), strings.TrimSpace(k)), ":")
			key = strings.Replace(key, ":col:", ":col.", 1)
			p.kv[key] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return p
}
