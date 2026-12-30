package desktop

// Helpers for modules that must cooperate with the user's Hyprland config
// without importing the hyprland module. A system is "Lua" when
// ~/.config/hypr/hyprland.lua exists (Hyprland >= 0.55); that file is then THE
// config and hyprland.conf is ignored, exactly like the hyprland module treats it.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Seams for tests.
var (
	// etcEnvironment is the system-wide environment file read for env checks.
	etcEnvironment = "/etc/environment"
	// systemdUserDirs hold *.wants/ directories with enabled user units.
	systemdUserDirs = func() []string {
		d, _ := os.UserConfigDir()
		return []string{filepath.Join(d, "systemd", "user"), "/etc/systemd/user"}
	}
)

func hyprDir() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		return ""
	}
	return filepath.Join(d, "hypr")
}

func isLua(dir string) bool { return exists(filepath.Join(dir, "hyprland.lua")) }

// hyprMain is the file Hyprland really loads.
func hyprMain(dir string) string {
	if isLua(dir) {
		return filepath.Join(dir, "hyprland.lua")
	}
	return filepath.Join(dir, "hyprland.conf")
}

func hyprCmt(dir string) string {
	if isLua(dir) {
		return "--"
	}
	return "#"
}

var versionRe = regexp.MustCompile(`(?m)^Hyprland v?(\d+)\.(\d+)`)

// confIgnored reports whether the installed Hyprland is known to ignore
// hyprland.conf (0.57+). An unreadable version claims nothing.
func confIgnored() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, bin := range []string{"Hyprland", "hyprland"} {
		if _, err := themed.LookPath(bin); err != nil {
			continue
		}
		out, err := themed.Output(ctx, bin, "--version")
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

// hyprReady is the Ready hook of modules that write into the Hyprland config.
func hyprReady(dir string) error {
	h := hyprDir()
	switch {
	case h == "":
		return errors.New("cannot determine the config directory")
	case !exists(filepath.Join(h, "hyprland.lua")) && !exists(filepath.Join(h, "hyprland.conf")):
		return errors.New("no hyprland.lua or hyprland.conf found - start Hyprland once, then run arch-uwu again")
	case !isLua(h) && confIgnored():
		return errors.New("this Hyprland (0.57+) ignores hyprland.conf and there is no hyprland.lua - migrate first")
	}
	return nil
}

func firstLines(s string, n int) string {
	parts := strings.SplitN(s, "\n", n+1)
	if len(parts) > n {
		parts = parts[:n]
	}
	return strings.Join(parts, "\n")
}

// userHyprFiles lists the user's own Hyprland config files: *.conf and *.lua
// in the hypr directory and one level below, minus files arch-uwu generated
// and configs of other programs. It does not follow `source`/`require`, which
// is why callers describe their results as "found in", never as exhaustive.
func userHyprFiles(dir string) []string {
	skip := map[string]bool{"hypridle.conf": true, "hyprlock.conf": true, "hyprsunset.conf": true, "hyprpaper.conf": true}
	var out []string
	for _, pat := range []string{"*.conf", "*.lua", "*/*.conf", "*/*.lua"} {
		m, _ := filepath.Glob(filepath.Join(dir, pat))
		sort.Strings(m)
		for _, f := range m {
			if skip[filepath.Base(f)] || strings.HasSuffix(f, themed.OrigSuffix) {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil || strings.Contains(firstLines(string(b), 2), themed.Header) {
				continue
			}
			out = append(out, f)
		}
	}
	return out
}

// userSource returns a file's text without our own managed blocks, so what
// we wrote earlier never counts as the user's setting.
func userSource(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	s := string(b)
	for _, id := range []string{"screenshots", "hyprland"} {
		for _, c := range []string{"#", "--"} {
			if t, err := fsx.RemoveBlock(s, c, id); err == nil {
				s = t
			}
		}
	}
	return s
}

// ---- environment variables -------------------------------------------------

// envValue looks for an environment variable the session will get: Hyprland
// config (both syntaxes), environment.d, /etc/environment, and finally this
// process. It returns the value and where it was found.
func envValue(name string) (val, where string) {
	conf := regexp.MustCompile(`(?m)^\s*env\s*=\s*` + regexp.QuoteMeta(name) + `\s*,\s*([^\s#]+)`)
	lua := regexp.MustCompile(`(?m)^\s*hl\.env\(\s*["']` + regexp.QuoteMeta(name) + `["']\s*,\s*["']([^"']*)["']`)
	for _, f := range userHyprFiles(hyprDir()) {
		src := userSource(f)
		re := conf
		if strings.HasSuffix(f, ".lua") {
			re = lua
		}
		if m := re.FindStringSubmatch(src); m != nil {
			return m[1], f
		}
	}
	line := regexp.MustCompile(`(?m)^\s*(?:export\s+)?` + regexp.QuoteMeta(name) + `=["']?([^"'\s#]+)`)
	cfg, _ := os.UserConfigDir()
	files, _ := filepath.Glob(filepath.Join(cfg, "environment.d", "*.conf"))
	files = append(files, etcEnvironment)
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil {
			if m := line.FindStringSubmatch(string(b)); m != nil {
				return m[1], f
			}
		}
	}
	if v := os.Getenv(name); v != "" {
		return v, "the environment of this process"
	}
	return "", ""
}

func envHint(name, val string) string {
	if isLua(hyprDir()) {
		return fmt.Sprintf(`hl.env("%s", "%s") in hyprland.lua`, name, val)
	}
	return fmt.Sprintf("env = %s,%s in hyprland.conf", name, val)
}

// qtPlatformCheck verifies that Qt apps will really load the qt?ct platform
// theme: without QT_QPA_PLATFORMTHEME the colors we write are never read.
// If both qt5ct and qt6ct are installed only one value can be set, so the
// other one's name is accepted for both rather than making 100% impossible.
func qtPlatformCheck(bin, other string) func(string, palette.Preset, themed.Opts) []module.Check {
	return func(string, palette.Preset, themed.Opts) []module.Check {
		v, src := envValue("QT_QPA_PLATFORMTHEME")
		_, otherErr := themed.LookPath(other)
		ok := v == bin || (v == other && otherErr == nil)
		detail := fmt.Sprintf("%s (from %s)", v, src)
		switch {
		case v == "":
			detail = "not set - add " + envHint("QT_QPA_PLATFORMTHEME", bin)
		case !ok:
			detail = fmt.Sprintf("%s (from %s), but %s only reads %s", v, src, bin, bin)
		}
		return []module.Check{{Name: "Qt apps load " + bin + " (QT_QPA_PLATFORMTHEME)", OK: ok, Detail: detail}}
	}
}

// ---- autostart -------------------------------------------------------------

// autostartCheck verifies that a daemon is started with the session: an
// exec line in the Hyprland config (either syntax) or an enabled user unit.
func autostartCheck(bin string) func(string, palette.Preset, themed.Opts) []module.Check {
	word := regexp.MustCompile(`(^|[^\w-])` + regexp.QuoteMeta(bin) + `([^\w-]|$)`)
	return func(string, palette.Preset, themed.Opts) []module.Check {
		src := ""
		for _, f := range userHyprFiles(hyprDir()) {
			for _, l := range strings.Split(userSource(f), "\n") {
				t := strings.TrimSpace(l)
				if strings.HasPrefix(t, "#") || strings.HasPrefix(t, "--") {
					continue
				}
				if strings.Contains(t, "exec") && word.MatchString(t) {
					src = f
				}
			}
		}
		if src == "" {
			for _, d := range systemdUserDirs() {
				if m, _ := filepath.Glob(filepath.Join(d, "*.wants", bin+".service")); len(m) > 0 {
					src = m[0]
				}
			}
		}
		d := "not started anywhere - add it to your autostart (exec-once / hl.exec_cmd) or enable the user unit"
		if src != "" {
			d = "started by " + src
		}
		return []module.Check{{Name: bin + " is started with your session", OK: src != "", Detail: d}}
	}
}
