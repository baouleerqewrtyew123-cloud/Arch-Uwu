package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

const bindsID = "screenshots"

type bind struct{ mods, key, cmd string }

const (
	shotDir  = "~/Pictures/Screenshots"
	shotName = "$(date +%Y%m%d-%H%M%S).png"
)

// binds are the screenshot keys for a scheme. The editor bind exists only if
// swappy is installed. Syntax of both Hyprland flavours verified against the
// official wiki (hl.bind + hl.dsp.exec_cmd / `bind = MODS, KEY, exec, cmd`).
func binds(o themed.Opts) []bind {
	full := "mkdir -p " + shotDir + " && grim " + shotDir + "/" + shotName
	region := "mkdir -p " + shotDir + ` && grim -g "$(slurp)" ` + shotDir + "/" + shotName
	edit := `grim -g "$(slurp)" - | swappy -f -`
	var b []bind
	if o["keys"] == "super" {
		b = []bind{{"SUPER", "Print", full}, {"SUPER SHIFT", "S", region}, {"SUPER CTRL", "S", edit}}
	} else {
		b = []bind{{"", "Print", full}, {"SHIFT", "Print", region}, {"CTRL", "Print", edit}}
	}
	if _, err := themed.LookPath("swappy"); err != nil {
		b = b[:2]
	}
	return b
}

func (b bind) label() string {
	if b.mods == "" {
		return b.key
	}
	return strings.ReplaceAll(b.mods, " ", "+") + "+" + b.key
}

func bindsFile(dir string) string {
	if isLua(dir) {
		return "arch-uwu-binds.lua"
	}
	return "arch-uwu-binds.conf"
}

func bindsBody(dir string, bs []bind) string {
	var sb strings.Builder
	for _, b := range bs {
		if isLua(dir) {
			keys := b.key
			if b.mods != "" {
				keys = strings.ReplaceAll(b.mods, " ", " + ") + " + " + b.key
			}
			fmt.Fprintf(&sb, "hl.bind(%q, hl.dsp.exec_cmd('%s'))\n", keys, b.cmd)
		} else {
			fmt.Fprintf(&sb, "bind = %s, %s, exec, %s\n", b.mods, b.key, b.cmd)
		}
	}
	return sb.String()
}

// ---- conflicts -------------------------------------------------------------

var modAlias = map[string]string{"WIN": "SUPER", "MOD4": "SUPER", "CONTROL": "CTRL", "MOD1": "ALT", "MOD3": "MOD3", "MOD5": "MOD5"}

// normBind turns "SUPER_SHIFT" / "$mod SHIFT" / "SUPER + SHIFT" + a key into
// one comparable string.
func normBind(mods, key string) string {
	f := strings.FieldsFunc(strings.ToUpper(mods), func(r rune) bool { return r == ' ' || r == '+' || r == '_' || r == '\t' })
	for i, m := range f {
		if a, ok := modAlias[m]; ok {
			f[i] = a
		}
	}
	sort.Strings(f)
	return strings.Join(f, "+") + "|" + strings.ToUpper(strings.TrimSpace(key))
}

var (
	confBindRe = regexp.MustCompile(`^\s*bind[a-z]*\s*=\s*([^,]*),\s*([^,]+),`)
	confVarRe  = regexp.MustCompile(`^\s*(\$\w+)\s*=\s*(.+?)\s*$`)
	luaBindRe  = regexp.MustCompile(`hl\.bind\(\s*(?:(\w+)\s*\.\.\s*)?["']([^"']*)["']`)
	luaVarRe   = regexp.MustCompile(`^\s*(?:local\s+)?(\w+)\s*=\s*["']([^"']*)["']\s*$`)
)

// existingBinds maps normalized binds to "file:line" for everything bound in
// the user's own Hyprland files. Variables ($mod / local mod) are resolved
// when they are plain string assignments in the same file.
func existingBinds(dir string) map[string]string {
	out := map[string]string{}
	for _, f := range userHyprFiles(dir) {
		src := userSource(f)
		vars := map[string]string{}
		for _, l := range strings.Split(src, "\n") {
			if m := confVarRe.FindStringSubmatch(l); m != nil {
				vars[m[1]] = m[2]
			}
			if m := luaVarRe.FindStringSubmatch(l); m != nil {
				vars[m[1]] = m[2]
			}
		}
		for n, l := range strings.Split(src, "\n") {
			at := fmt.Sprintf("%s:%d", filepath.Base(f), n+1)
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "#") || strings.HasPrefix(t, "--") {
				continue
			}
			if strings.HasSuffix(f, ".lua") {
				if m := luaBindRe.FindStringSubmatch(l); m != nil {
					all := vars[m[1]] + m[2]
					if i := strings.LastIndexAny(all, "+ "); i >= 0 {
						out[normBind(all[:i], all[i+1:])] = at
					} else {
						out[normBind("", all)] = at
					}
				}
			} else if m := confBindRe.FindStringSubmatch(l); m != nil {
				mods := m[1]
				for k, v := range vars {
					mods = strings.ReplaceAll(mods, k, v)
				}
				out[normBind(mods, m[2])] = at
			}
		}
	}
	return out
}

// freeBinds splits the wanted binds into those that can be added and the
// conflicts with the user's existing binds (never overridden, never guessed).
func freeBinds(dir string, o themed.Opts) (free []bind, taken []string) {
	have := existingBinds(dir)
	for _, b := range binds(o) {
		if at, ok := have[normBind(b.mods, b.key)]; ok {
			taken = append(taken, fmt.Sprintf("%s (already bound in %s)", b.label(), at))
			continue
		}
		free = append(free, b)
	}
	return free, taken
}

// Screenshots adds grim/slurp keybinds: our own binds file plus ONE managed
// block (`require` or `source`) in the main Hyprland config. Keys the user
// already bound are left out and reported, never overridden.
func Screenshots() *themed.Module {
	cmt := func(s string) string { return hyprCmt(hyprDir()) + " " + s }
	return themed.New(&themed.Spec{
		ID: bindsID, Name: "Screenshot binds", Bin: "grim", Needs: []string{"slurp"}, Dir: "hypr",
		Cat: module.CatApps, Cmt: cmt,
		Options: []themed.Option{{Key: "keys", Label: "Keys", Default: "print", Values: []themed.OptValue{
			{ID: "print", Label: "Print / Shift+Print"}, {ID: "super", Label: "Super+Print / Super+Shift+S"}, {ID: "off", Label: "off (remove)"}}}},
		Off:   offIf("keys"),
		Ready: hyprReady,
		Files: func(dir string, _ palette.Preset, o themed.Opts) []themed.File {
			free, _ := freeBinds(dir, o)
			return []themed.File{{Name: bindsFile(dir), Body: bindsBody(dir, free)}}
		},
		Notes: func(dir string, o themed.Opts) string {
			if _, taken := freeBinds(dir, o); len(taken) > 0 {
				return "SKIPPED, already yours: " + strings.Join(taken, ", ")
			}
			return ""
		},
		Requires: func(dir string, o themed.Opts) error {
			if free, _ := freeBinds(dir, o); len(free) == 0 {
				return errors.New("every screenshot key is already bound in your Hyprland config - choose the other key set")
			}
			main := hyprMain(dir)
			if b, err := os.ReadFile(main); err == nil && isLua(dir) && !fsx.HasBlock(string(b), "--", bindsID) &&
				fsx.LuaEndsWithReturn(string(b)) {
				return errors.New(main + ` ends with "return", Lua allows nothing after it - add require("arch-uwu-binds") above it yourself`)
			}
			return nil
		},
		Edits: []themed.Edit{{
			Label: "Hyprland config loads the screenshot binds",
			Path:  func(string) string { return hyprMain(hyprDir()) },
			Apply: func(src, dir string, _ palette.Preset, o themed.Opts) (string, error) {
				line := "source = " + tilde(filepath.Join(hyprDir(), bindsFile(hyprDir())))
				if isLua(hyprDir()) {
					line = `require("arch-uwu-binds")`
				}
				return fsx.UpsertBlock(src, hyprCmt(hyprDir()), bindsID, line)
			},
			Revert: func(src string) (string, error) {
				for _, c := range []string{"#", "--"} {
					var err error
					if src, err = fsx.RemoveBlock(src, c, bindsID); err != nil {
						return "", err
					}
				}
				return src, nil
			},
		}},
		ExtraChecks: func(dir string, _ palette.Preset, o themed.Opts) []module.Check {
			_, taken := freeBinds(dir, o)
			d := "every key is free"
			if len(taken) > 0 {
				d = "left out: " + strings.Join(taken, ", ")
			}
			return []module.Check{{Name: "no screenshot key clashes with your binds", OK: len(taken) == 0, Detail: d}}
		},
	})
}

func tilde(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
