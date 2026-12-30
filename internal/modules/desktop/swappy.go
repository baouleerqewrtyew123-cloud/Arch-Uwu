package desktop

import (
	"fmt"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Swappy has no include, so ~/.config/swappy/config is merged (Takeover with
// Merge): your other keys stay, only custom_color changes, the original is
// kept and restored on Remove.
func Swappy() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "swappy", Name: "Swappy", Bin: "swappy", Dir: "swappy", Cat: module.CatApps, Cmt: hash,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.conf", Body: "[Default]\ncustom_color=" + swappyColor(p) + "\n"}}
		},
		Takeover: &themed.Takeover{
			Label: "swappy config uses the accent color", Candidates: []string{"config"}, Create: "config",
			Enabled: func(themed.Opts) bool { return true },
			Merge: func(p palette.Preset, _ themed.Opts, base []byte) ([]byte, error) {
				head := "# " + themed.Header + " (swappy) - your original is kept as config" + themed.OrigSuffix + "\n"
				return []byte(head + setIniKey(string(base), "Default", "custom_color", swappyColor(p))), nil
			},
		},
	})
}

func swappyColor(p palette.Preset) string {
	return fmt.Sprintf("rgba(%d,%d,%d,1)", p.Accent.R, p.Accent.G, p.Accent.B)
}

// setIniKey sets key in [group], adding the key or the group if missing.
func setIniKey(src, group, key, val string) string {
	lines := strings.Split(strings.TrimRight(src, "\n"), "\n")
	if strings.TrimSpace(src) == "" {
		lines = nil
	}
	// drop a stale header of ours so re-running does not stack comments
	var clean []string
	for _, l := range lines {
		if strings.Contains(l, themed.Header) {
			continue
		}
		clean = append(clean, l)
	}
	lines = clean
	in, gi := false, -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			in = t == "["+group+"]"
			if in && gi < 0 {
				gi = i
			}
			continue
		}
		if k, _, ok := strings.Cut(t, "="); in && ok && strings.TrimSpace(k) == key {
			lines[i] = key + "=" + val
			return strings.Join(lines, "\n") + "\n"
		}
	}
	if gi >= 0 {
		out := append([]string{}, lines[:gi+1]...)
		out = append(out, key+"="+val)
		return strings.Join(append(out, lines[gi+1:]...), "\n") + "\n"
	}
	lines = append(lines, "["+group+"]", key+"="+val)
	return strings.Join(lines, "\n") + "\n"
}
