// Package hyprland customizes Hyprland.
//
// Strategy: all generated settings go into their own file,
// ~/.config/hypr/arch-uwu.conf, and the user's hyprland.conf only gets one
// managed `source = ...` block appended at the end (so ours win). The user's
// own lines are never edited. Restore Defaults removes both again.
//
// On a Lua setup (hyprland.lua, Hyprland >= 0.55) the same strategy uses
// arch-uwu.lua and one `require("arch-uwu")` block; see lua.go.
// The generated syntax targets Hyprland >= 0.45 (decoration:shadow:* block).
package hyprland

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Seams for tests.
var (
	lookPath = exec.LookPath
	runCmd   = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
)

const (
	blockID    = "hyprland"
	managedRel = "arch-uwu.conf"
	mainRel    = "hyprland.conf"
	cmdTimeout = 3 * time.Second
)

// Module implements module.Module for Hyprland.
// S holds the desired settings; the files on disk are the source of truth
// for what is actually applied (see Check and Load).
type Module struct{ S Settings }

// New returns a module whose settings are loaded from the applied config,
// or defaults if nothing is applied yet.
func New() *Module {
	m := &Module{}
	m.Refresh()
	return m
}

// Refresh reloads S from disk (or defaults).
func (m *Module) Refresh() { m.S = Load() }

func (m *Module) ID() string                { return "hyprland" }
func (m *Module) Name() string              { return "Hyprland" }
func (m *Module) Category() module.Category { return module.CatHyprland }

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "hypr")
}

func managedPath() string {
	if IsLua() {
		return filepath.Join(configDir(), luaManaged)
	}
	return filepath.Join(configDir(), managedRel)
}

func mainPath() string {
	if IsLua() {
		return filepath.Join(configDir(), luaMain)
	}
	return filepath.Join(configDir(), mainRel)
}

func comment() string {
	if IsLua() {
		return "--"
	}
	return "#"
}

// ManagedPath and MainPath are exported for UIs that list affected files.
func ManagedPath() string { return managedPath() }
func MainPath() string    { return mainPath() }

func (m *Module) Paths() []string {
	if configDir() == "" {
		return nil
	}
	d := configDir()
	// Both flavours, so a backup covers a system that migrates in between.
	return []string{filepath.Join(d, managedRel), filepath.Join(d, mainRel),
		filepath.Join(d, luaManaged), filepath.Join(d, luaMain)}
}

func (m *Module) Detect() module.Detection {
	d := module.Detection{ConfigDir: configDir()}
	for _, bin := range []string{"Hyprland", "hyprland"} {
		if _, err := lookPath(bin); err == nil {
			d.Installed = true
			break
		}
	}
	if _, err := lookPath("hyprctl"); err == nil && os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		d.Running = true
	}
	if fi, err := os.Stat(mainPath()); err == nil && fi.Mode().IsRegular() {
		d.ConfigFound = true
	}
	switch {
	case !d.Installed:
		d.Note = "Hyprland is not installed (arch-uwu never installs anything) - skipped"
	case d.ConfigDir == "":
		d.Note = "cannot determine the config directory (HOME / XDG_CONFIG_HOME unset)"
	case !d.ConfigFound:
		d.Note = "no hyprland.lua or hyprland.conf found - start Hyprland once, then run arch-uwu again"
	case !IsLua() && ignoresConf():
		d.ConfigFound = false
		d.Note = "this Hyprland (0.57+) ignores hyprland.conf and there is no hyprland.lua yet - migrate or start Hyprland once"
	}
	return d
}

// loadLine is the line that makes the main config load our file.
func loadLine() string {
	if IsLua() {
		return `require("arch-uwu")`
	}
	return sourceLine()
}

// sourceLine is the line added to hyprland.conf. It uses ~ when possible so
// the user's dotfiles stay portable between machines.
func sourceLine() string {
	p := managedPath()
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+string(filepath.Separator)) {
		p = "~" + strings.TrimPrefix(p, home)
	}
	return "source = " + p
}

func (m *Module) Plan() ([]module.Change, error) {
	d := m.Detect()
	if !d.Usable() {
		return nil, &module.NotUsableError{Module: m.Name(), Reason: d.Note}
	}
	var out []module.Change

	want := render(m.S)
	have, err := os.ReadFile(managedPath())
	switch {
	case errors.Is(err, fs.ErrNotExist):
		out = append(out, module.Change{Path: managedPath(), Content: want, Mode: 0o644, Desc: "create"})
	case err != nil:
		return nil, err
	case !bytes.Equal(have, want):
		out = append(out, module.Change{Path: managedPath(), Content: want, Mode: 0o644, Desc: "update"})
	}

	src, err := os.ReadFile(mainPath())
	if err != nil {
		return nil, err
	}
	if IsLua() && !fsx.HasBlock(string(src), "--", blockID) && endsWithReturn(string(src)) {
		return nil, &module.NotUsableError{Module: m.Name(),
			Reason: mainPath() + " ends with `return`, Lua allows nothing after it - add require(\"arch-uwu\") above it yourself"}
	}
	newSrc, err := fsx.UpsertBlock(string(src), comment(), blockID, loadLine())
	if err != nil {
		return nil, fmt.Errorf("%s: %w (fix the markers by hand, arch-uwu will not guess)", mainPath(), err)
	}
	if newSrc != string(src) {
		out = append(out, module.Change{Path: mainPath(), Content: []byte(newSrc), Mode: 0o644, Desc: "add 1 load line"})
	}
	return out, nil
}

// Remove strips everything this module created.
func (m *Module) Remove() ([]module.Change, error) {
	var out []module.Change
	dir := configDir()
	if dir == "" {
		return nil, nil
	}
	// Both flavours: a .conf-era install may have migrated to Lua since.
	for _, f := range []struct{ managed, header, main, cmt string }{
		{managedRel, Header, mainRel, "#"},
		{luaManaged, LuaHeader, luaMain, "--"},
	} {
		managed, main := filepath.Join(dir, f.managed), filepath.Join(dir, f.main)
		if data, err := os.ReadFile(managed); err == nil {
			if strings.HasPrefix(string(data), f.header) {
				out = append(out, module.Change{Path: managed, Delete: true, Desc: "delete"})
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		src, err := os.ReadFile(main)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		newSrc, err := fsx.RemoveBlock(string(src), f.cmt, blockID)
		if err != nil {
			return nil, err
		}
		if newSrc != string(src) {
			out = append(out, module.Change{Path: main, Content: []byte(newSrc), Mode: 0o644, Desc: "remove load line"})
		}
	}
	return out, nil
}

func endsWithReturn(src string) bool { return fsx.LuaEndsWithReturn(src) }

// --- reading the real state back -------------------------------------------

// parsed is a flattened view of a Hyprland config file.
type parsed struct {
	kv    map[string]string   // "decoration:blur:size" -> "6"
	multi map[string][]string // repeated keys, e.g. "animations:animation"
}

func parseConf(data string) parsed {
	p := parsed{kv: map[string]string{}, multi: map[string][]string{}}
	var stack []string
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		switch {
		case line == "":
		case strings.HasSuffix(line, "{"):
			stack = append(stack, strings.TrimSpace(strings.TrimSuffix(line, "{")))
		case line == "}":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key := strings.Join(append(append([]string{}, stack...), strings.TrimSpace(k)), ":")
			v = strings.TrimSpace(v)
			p.kv[key] = v
			p.multi[key] = append(p.multi[key], v)
		}
	}
	return p
}

var rgbaRe = regexp.MustCompile(`rgba\(([0-9a-fA-F]{6})[0-9a-fA-F]{2}\)`)

// colorsOf extracts the palette colors of a border value. One color is
// reported as (c, c).
func colorsOf(v string) (a, b palette.RGB, ok bool) {
	m := rgbaRe.FindAllStringSubmatch(v, -1)
	if len(m) == 0 || len(m) > 2 {
		return a, b, false
	}
	a, err := palette.ParseHex(m[0][1])
	if err != nil {
		return a, b, false
	}
	b = a
	if len(m) == 2 {
		if b, err = palette.ParseHex(m[1][1]); err != nil {
			return a, b, false
		}
	}
	return a, b, true
}

func readParsed() (parsed, bool) {
	data, err := os.ReadFile(managedPath())
	if err != nil {
		return parsed{}, false
	}
	if IsLua() {
		return parseLua(string(data)), true
	}
	return parseConf(string(data)), true
}

// Preset returns the applied preset ID, or "" if the generated config is
// missing, not sourced, or uses colors that match no preset.
func (m *Module) Preset() string {
	p, ok := readParsed()
	if !ok || !sourced() {
		return ""
	}
	a, b, ok := colorsOf(p.kv["general:col.active_border"])
	if !ok {
		return ""
	}
	if pr, ok := palette.ByColors(a, b); ok {
		return pr.ID
	}
	return ""
}

func sourced() bool {
	src, err := os.ReadFile(mainPath())
	return err == nil && fsx.HasBlock(string(src), comment(), blockID)
}

// Load reads the applied settings back from disk, or returns the defaults.
func Load() Settings {
	s := DefaultsFor(palette.Default().ID)
	p, ok := readParsed()
	if !ok {
		return s
	}
	num := func(key string, dst *int) {
		if v, err := strconv.Atoi(p.kv[key]); err == nil {
			*dst = v
		}
	}
	percent := func(key string, dst *int) {
		if v, err := strconv.ParseFloat(p.kv[key], 64); err == nil {
			*dst = int(v*100 + 0.5)
		}
	}
	if a, b, ok := colorsOf(p.kv["general:col.active_border"]); ok {
		if pr, ok := palette.ByColors(a, b); ok {
			s = DefaultsFor(pr.ID)
		}
	}
	num("general:border_size", &s.BorderSize)
	num("general:gaps_in", &s.GapsIn)
	num("general:gaps_out", &s.GapsOut)
	num("decoration:rounding", &s.Rounding)
	percent("decoration:active_opacity", &s.ActiveOpacity)
	percent("decoration:inactive_opacity", &s.InactiveOpacity)
	num("decoration:blur:size", &s.BlurSize)
	num("decoration:blur:passes", &s.BlurPasses)
	num("decoration:shadow:range", &s.ShadowRange)
	if v, ok := p.kv["decoration:blur:enabled"]; ok {
		s.Blur = v == "true"
	}
	if v, ok := p.kv["animations:enabled"]; ok {
		s.Animations = v == "true"
	}
	if data, err := os.ReadFile(managedPath()); err == nil && !parseAnimHeader(string(data), &s) {
		// A file from before the animation manager: only the speed is known.
		for _, a := range p.multi["animations:animation"] {
			f := strings.Split(a, ",")
			if len(f) >= 3 && (strings.TrimSpace(f[0]) == "windows" || strings.TrimSpace(f[0]) == "windowsIn") {
				if t, err := strconv.ParseFloat(strings.TrimSpace(f[2]), 64); err == nil && t > 0 {
					s.AnimSpeed = int(500/t + 0.5)
				}
			}
		}
	}
	s.Clamp()
	return s
}

// Check verifies the real on-disk state. Every check must only pass if the
// setting would really take effect in Hyprland.
func (m *Module) Check() []module.Check {
	var out []module.Check
	add := func(name string, ok bool, detail string) {
		out = append(out, module.Check{Name: name, OK: ok, Detail: detail})
	}

	p, have := readParsed()
	src := sourced()
	add("generated config present", have, managedPath())
	add(filepath.Base(mainPath())+" loads it", src, mainPath())
	live := have && src // settings only count if Hyprland will actually load them

	get := func(k string) string {
		if !live {
			return ""
		}
		return p.kv[k]
	}
	num := func(k string) int { v, _ := strconv.Atoi(get(k)); return v }
	flt := func(k string) float64 { v, _ := strconv.ParseFloat(get(k), 64); return v }

	a, b, colOK := colorsOf(get("general:col.active_border"))
	_, known := palette.ByColors(a, b)
	add("active border (palette)", colOK && known && num("general:border_size") > 0,
		fmt.Sprintf("size %d, colors %s", num("general:border_size"), get("general:col.active_border")))

	ia, ib, icOK := colorsOf(get("general:col.inactive_border"))
	add("inactive border (palette)", icOK && ia == palette.Mocha.Surface1 && ia == ib, get("general:col.inactive_border"))

	add("window rounding", num("decoration:rounding") > 0, "radius "+get("decoration:rounding"))
	add("gaps", get("general:gaps_in") != "" && get("general:gaps_out") != "" && num("general:gaps_out") > 0,
		fmt.Sprintf("in %s, out %s", get("general:gaps_in"), get("general:gaps_out")))
	add("window opacity", flt("decoration:active_opacity") > 0 && flt("decoration:inactive_opacity") > 0 &&
		(flt("decoration:active_opacity") < 1 || flt("decoration:inactive_opacity") < 1),
		fmt.Sprintf("active %s, inactive %s", get("decoration:active_opacity"), get("decoration:inactive_opacity")))
	add("blur", get("decoration:blur:enabled") == "true" && num("decoration:blur:size") > 0, "size "+get("decoration:blur:size"))
	add("shadows", get("decoration:shadow:enabled") == "true" && num("decoration:shadow:range") > 0, "range "+get("decoration:shadow:range"))
	anims := 0
	if live {
		for _, a := range p.multi["animations:animation"] {
			if !strings.Contains(a, ", 0") || strings.Count(a, ",") > 1 {
				anims++ // enabled rules only
			}
		}
	}
	add("custom animations", get("animations:enabled") == "true" && anims >= 3, fmt.Sprintf("%d enabled animation rules", anims))
	add("animation rules match the saved style", live && animRulesMatch(p), "uwu-anim header vs the real animation lines")

	// A config Hyprland rejects earns nothing. Only checked when we can ask.
	if d := m.Detect(); d.Running && have && src {
		err := m.Validate(context.Background())
		add("accepted by running Hyprland", err == nil, errString(err))
	}
	return out
}

func errString(err error) string {
	if err == nil {
		return "no errors"
	}
	return err.Error()
}

// --- talking to a running Hyprland -----------------------------------------

func hyprctl(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, cmdTimeout)
	defer cancel()
	out, err := runCmd(ctx, "hyprctl", args...)
	return string(out), err
}

func (m *Module) running() bool { return m.Detect().Running }

// Reload implements module.Live.
func (m *Module) Reload(ctx context.Context) error {
	if !m.running() {
		return nil
	}
	out, err := hyprctl(ctx, "reload")
	if err != nil {
		return fmt.Errorf("hyprctl reload: %w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

// Validate implements module.Live. It fails only for errors located in the
// file arch-uwu generated, so mistakes in the user's own config never cause a
// rollback of a correct apply.
func (m *Module) Validate(ctx context.Context) error {
	if !m.running() {
		return nil
	}
	out, err := hyprctl(ctx, "configerrors")
	if err != nil {
		return fmt.Errorf("hyprctl configerrors: %w", err)
	}
	var bad []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, managedRel) || strings.Contains(l, luaManaged) || strings.Contains(l, `"arch-uwu"`) {
			bad = append(bad, strings.TrimSpace(l))
		}
	}
	if len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	return nil
}

// CanPreview reports whether Preview can work right now.
func (m *Module) CanPreview() bool { return m.running() }

// Preview applies the current settings to the RUNNING session only, without
// touching any file. Reload (or just logging out) reverts it.
func (m *Module) Preview(ctx context.Context) error {
	if !m.running() {
		return errors.New("Hyprland is not running in this session")
	}
	if IsLua() {
		out, err := hyprctl(ctx, "eval", luaStatements(m.S.Directives()))
		if err != nil {
			return fmt.Errorf("hyprctl: %w: %s", err, strings.TrimSpace(out))
		}
		if r := strings.TrimSpace(out); r != "" && r != "ok" {
			return fmt.Errorf("hyprctl reported: %s", r)
		}
		return nil
	}
	var parts []string
	for _, d := range m.S.Directives() {
		parts = append(parts, "keyword "+d.Keyword()+" "+d.Value)
	}
	out, err := hyprctl(ctx, "--batch", strings.Join(parts, " ; "))
	if err != nil {
		return fmt.Errorf("hyprctl: %w: %s", err, strings.TrimSpace(out))
	}
	if rest := strings.TrimSpace(strings.ReplaceAll(out, "ok", "")); rest != "" {
		return fmt.Errorf("hyprctl reported: %s", rest)
	}
	return nil
}

// RevertPreview re-reads the config files, discarding a preview.
func (m *Module) RevertPreview(ctx context.Context) error { return m.Reload(ctx) }

// animRulesMatch compares the animation lines really on disk with what the
// recorded settings would generate, so a hand-edited file is reported.
func animRulesMatch(p parsed) bool {
	s := Load()
	if !s.Animations {
		return len(p.multi["animations:animation"]) == 0
	}
	s.Clamp()
	var want []string
	for _, d := range s.Directives() {
		if d.Key == "animation" {
			want = append(want, d.Value)
		}
	}
	got := p.multi["animations:animation"]
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
