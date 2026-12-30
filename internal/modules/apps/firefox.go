package apps

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Firefox themes the browser chrome of the default profile. Firefox reads
// userChrome.css only at start-up, so a restart is needed.
func Firefox() *themed.Module {
	chrome := func(dir string) string { return filepath.Join(dir, "chrome", "userChrome.css") }
	return themed.New(&themed.Spec{
		ID: "firefox", Name: "Firefox", Bin: "firefox", Cat: module.CatApps,
		Cmt:  func(s string) string { return "/* " + s + " */" },
		Root: firefoxProfile,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "chrome/arch-uwu.css", Body: firefoxCSS(p)}}
		},
		Edits: []themed.Edit{
			themed.BlockEdit("userChrome.css imports the theme", chrome, "/*|*/", "firefox", true,
				func(string, palette.Preset, themed.Opts) string { return `@import "arch-uwu.css";` }),
			themed.BlockEdit("user.js enables custom stylesheets", in("user.js"), "//", "firefox", false,
				func(string, palette.Preset, themed.Opts) string {
					return `user_pref("toolkit.legacyUserProfileCustomizations.stylesheets", true);`
				}),
		},
	})
}

type iniSection struct {
	name string
	kv   map[string]string
}

func readINI(path string) ([]iniSection, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []iniSection
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]"):
			out = append(out, iniSection{l[1 : len(l)-1], map[string]string{}})
		case len(out) > 0:
			if k, v, ok := strings.Cut(l, "="); ok {
				out[len(out)-1].kv[k] = v
			}
		}
	}
	return out, sc.Err()
}

// firefoxProfile finds the profile Firefox starts by default. It looks in the
// classic ~/.mozilla/firefox first, then in the XDG location used by new
// installs since Firefox 147.
func firefoxProfile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	bases := []string{filepath.Join(home, ".mozilla", "firefox")}
	if cfg, err := os.UserConfigDir(); err == nil {
		bases = append(bases, filepath.Join(cfg, "mozilla", "firefox"))
	}
	for _, base := range bases {
		sections, err := readINI(filepath.Join(base, "profiles.ini"))
		if err != nil {
			continue
		}
		rel, err := defaultProfile(sections)
		if err != nil {
			return "", fmt.Errorf("%s: %w - skipped", filepath.Join(base, "profiles.ini"), err)
		}
		dir := rel
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(base, rel)
		}
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return "", fmt.Errorf("Firefox profile %s does not exist - skipped", dir)
		}
		return dir, nil
	}
	return "", errors.New("no Firefox profile yet (start Firefox once) - skipped")
}

func defaultProfile(sections []iniSection) (string, error) {
	// [Install<hash>] Default=<path> is what current Firefox actually opens.
	installs := map[string]bool{}
	var profiles []map[string]string
	for _, s := range sections {
		if strings.HasPrefix(s.name, "Install") && s.kv["Default"] != "" {
			installs[s.kv["Default"]] = true
		}
		if strings.HasPrefix(s.name, "Profile") && s.kv["Path"] != "" {
			profiles = append(profiles, s.kv)
		}
	}
	if len(installs) == 1 {
		for p := range installs {
			return p, nil
		}
	}
	if len(installs) > 1 {
		return "", errors.New("several Firefox installs use different default profiles, arch-uwu will not guess")
	}
	for _, p := range profiles {
		if p["Default"] == "1" {
			return p["Path"], nil
		}
	}
	if len(profiles) == 1 {
		return profiles[0]["Path"], nil
	}
	return "", errors.New("cannot tell which profile is the default")
}

func firefoxCSS(p palette.Preset) string {
	rad := "10px"
	if p.Calm {
		rad = "6px"
	}
	sel := hx(palette.Lerp(mocha.Base, p.Accent, 0.35))
	return fmt.Sprintf(`:root {
  --lwt-accent-color: %[1]s !important;
  --lwt-text-color: %[3]s !important;
  --toolbar-bgcolor: %[2]s !important;
  --toolbar-color: %[3]s !important;
  --toolbar-field-background-color: %[4]s !important;
  --toolbar-field-color: %[3]s !important;
  --toolbar-field-focus-border-color: %[5]s !important;
  --tab-selected-bgcolor: %[4]s !important;
  --tab-selected-textcolor: %[5]s !important;
  --arrowpanel-background: %[2]s !important;
  --arrowpanel-color: %[3]s !important;
  --arrowpanel-border-color: %[5]s !important;
}
#navigator-toolbox { background-color: %[1]s !important; }
#nav-bar, #PersonalToolbar { background-color: %[2]s !important; }
.tab-background { border-radius: %[6]s !important; }
.tab-background[selected] { outline: 1px solid %[5]s !important; outline-offset: -1px; }
#urlbar-background, #searchbar { border-radius: %[6]s !important; }
#urlbar-input::selection { background-color: %[7]s !important; color: %[3]s !important; }
`, hx(mocha.Mantle), hx(mocha.Base), hx(mocha.Text), hx(mocha.Surface0), hx(p.Accent), rad, sel)
}
