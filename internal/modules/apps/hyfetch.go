package apps

import (
	"encoding/json"
	"fmt"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Hyfetch changes only the color preset in ~/.config/hyfetch.json. The user's
// other settings are carried over and the original file is kept for restore.
func Hyfetch() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "hyfetch", Name: "hyfetch", Bin: "hyfetch", Dir: "arch-uwu", Cat: module.CatApps, Cmt: hash,
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "hyfetch.txt", Body: fmt.Sprintf("# colors %v\n", hyColors(p))}}
		},
		Takeover: &themed.Takeover{
			Label:      "hyfetch.json uses the arch-uwu colors",
			Candidates: []string{"../hyfetch.json"}, Create: "../hyfetch.json",
			Enabled: func(themed.Opts) bool { return true },
			Merge:   hyMerge,
		},
	})
}

func hyColors(p palette.Preset) []string {
	out := []string{hx(mocha.Blue), hx(p.Accent), hx(p.Secondary), hx(mocha.Pink)}
	if p.Calm {
		out = []string{hx(p.Accent), hx(mocha.Text)}
	}
	return out
}

func hyMerge(p palette.Preset, _ themed.Opts, base []byte) ([]byte, error) {
	cfg := map[string]any{}
	if base != nil {
		if err := json.Unmarshal(base, &cfg); err != nil || cfg == nil {
			return nil, fmt.Errorf("your hyfetch.json is not valid JSON (%v); fix it first", err)
		}
	} else {
		backend := "neofetch"
		if _, err := themed.LookPath("fastfetch"); err == nil {
			backend = "fastfetch"
		}
		cfg = map[string]any{"backend": backend, "color_align": map[string]any{"mode": "horizontal"},
			"pride_month_disable": true, "lightness": 0.83}
	}
	custom, _ := cfg["custom_presets"].(map[string]any)
	if custom == nil {
		custom = map[string]any{}
	}
	custom["arch-uwu"] = hyColors(p)
	cfg["custom_presets"] = custom
	cfg["preset"] = "arch-uwu"
	cfg["mode"] = "rgb"
	// Sorts before every lowercase key, so it lands on line 2 where
	// arch-uwu looks for its marker. hyfetch ignores unknown keys.
	cfg["_comment"] = themed.Header + " (hyfetch) - your original is kept as hyfetch.json" + themed.OrigSuffix
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
