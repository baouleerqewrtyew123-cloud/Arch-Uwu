// Package rofi themes Rofi with ~/.config/rofi/arch-uwu.rasi and one managed
// `@theme` line in config.rasi (created if missing).
package rofi

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

func New() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "rofi", Name: "Rofi", Bin: "rofi", Dir: "rofi", Cat: module.CatApps,
		Cmt: func(s string) string { return "// " + s },
		Files: func(_ string, p palette.Preset, _ themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.rasi", Body: rasi(p)}}
		},
		Validate: validate,
		Main:     "config.rasi", MainCmt: "//",
		Include: func(dir string) string { return fmt.Sprintf("@theme %q", filepath.Join(dir, "arch-uwu.rasi")) },
	})
}

// validate lets Rofi parse ONLY our theme (-no-config ignores the user's
// config) and dump it. A parse problem is reported on stderr; we match known
// parser messages instead of the word "error", because the dumped default
// theme itself contains an `error-message` widget. If rofi cannot run at all
// (no display, old version) nothing is claimed: only a recognised parser
// message makes the apply fail.
func validate(ctx context.Context, path string, _ []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, _ := themed.Output(ctx, "rofi", "-no-config", "-theme", path, "-dump-theme")
	low := strings.ToLower(string(out))
	for _, bad := range []string{"failed to parse", "parse error", "parser error", "syntax error", "unexpected"} {
		if i := strings.Index(low, bad); i >= 0 {
			end := strings.IndexByte(low[i:], '\n')
			if end < 0 {
				end = len(low) - i
			}
			return fmt.Errorf("rofi rejected %s: %s", path, strings.TrimSpace(string(out)[i:i+end]))
		}
	}
	return nil
}

func rasi(p palette.Preset) string {
	m, h := palette.Mocha, themed.Hex
	rad := "14px"
	if p.Calm {
		rad = "8px"
	}
	return fmt.Sprintf(`* {
  bg: %[1]se6; surface: %[2]s; fg: %[3]s; dim: %[4]s; accent: %[5]s; accent2: %[6]s;
  background-color: transparent; text-color: @fg;
}
window { background-color: @bg; border: 2px; border-color: @accent; border-radius: %[7]s; width: 560px; padding: 12px; }
mainbox { spacing: 10px; }
inputbar { background-color: @surface; border-radius: 10px; padding: 8px 12px; spacing: 8px; children: [prompt, entry]; }
prompt { text-color: @accent; }
entry { placeholder: "search..."; placeholder-color: @dim; }
listview { lines: 8; spacing: 4px; scrollbar: false; }
element { padding: 8px 12px; border-radius: 10px; }
element-text { background-color: transparent; text-color: inherit; }
element normal.normal { text-color: @fg; }
element selected.normal { background-color: @accent; text-color: %[1]s; }
`, h(m.Base), h(m.Surface0), h(m.Text), h(m.Overlay1), h(p.Accent), h(p.Secondary), rad)
}
