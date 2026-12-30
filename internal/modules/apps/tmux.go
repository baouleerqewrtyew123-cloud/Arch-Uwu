package apps

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Tmux sources our file from the last config tmux loads.
func Tmux() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "tmux", Name: "tmux", Bin: "tmux", Dir: "tmux", Cat: module.CatApps, Cmt: hash,
		Options: []themed.Option{{Key: "status", Label: "Status bar", Default: "keep", Values: []themed.OptValue{
			{ID: "keep", Label: "keep mine"}, {ID: "top", Label: "top"}, {ID: "bottom", Label: "bottom"}}}},
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: "arch-uwu.conf", Body: tmuxConf(p, o)}}
		},
		Edits: []themed.Edit{themed.BlockEdit("tmux.conf sources the theme", tmuxMain, "#", "tmux", false,
			func(dir string, _ palette.Preset, _ themed.Opts) string {
				return fmt.Sprintf("source-file %q", filepath.Join(dir, "arch-uwu.conf"))
			})},
		ReloadArgs: func(dir string) []string {
			return []string{"tmux", "source-file", filepath.Join(dir, "arch-uwu.conf")}
		},
		// -n parses without executing; a private socket keeps us away from the
		// user's sessions.
		Validate: func(ctx context.Context, path string, _ []byte) error {
			ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			out, err := themed.Output(ctx, "tmux", "-L", "arch-uwu-check", "-f", "/dev/null",
				"start-server", ";", "source-file", "-n", path)
			if msg := strings.TrimSpace(string(out)); err != nil && strings.Contains(msg, filepath.Base(path)) {
				return fmt.Errorf("tmux rejected %s: %s", path, msg)
			}
			return nil
		},
	})
}

// tmuxMain picks the XDG file if present (loaded last), else ~/.tmux.conf.
func tmuxMain(dir string) string {
	xdg := filepath.Join(dir, "tmux.conf")
	if exists(xdg) {
		return xdg
	}
	if home, err := os.UserHomeDir(); err == nil {
		if p := filepath.Join(home, ".tmux.conf"); exists(p) {
			return p
		}
	}
	return xdg
}

func tmuxConf(p palette.Preset, o themed.Opts) string {
	m := mocha
	s := fmt.Sprintf(`set -g status-style "bg=%[1]s,fg=%[2]s"
set -g status-left-length 30
set -g status-left "#[fg=%[4]s,bg=%[3]s,bold] #S #[default] "
set -g status-right "#[fg=%[3]s]%%H:%%M #[fg=%[4]s,bg=%[5]s,bold] #h #[default]"
set -g window-status-format " #I #W "
set -g window-status-current-format "#[fg=%[4]s,bg=%[5]s,bold] #I #W #[default]"
set -g window-status-separator ""
set -g pane-border-style "fg=%[6]s"
set -g pane-active-border-style "fg=%[3]s"
set -g message-style "bg=%[6]s,fg=%[3]s"
set -g message-command-style "bg=%[6]s,fg=%[3]s"
set -g mode-style "bg=%[3]s,fg=%[4]s"
set -g clock-mode-colour "%[3]s"
set -g display-panes-colour "%[6]s"
set -g display-panes-active-colour "%[3]s"
`, hx(m.Mantle), hx(m.Text), hx(p.Accent), hx(m.Base), hx(p.Secondary), hx(m.Surface0))
	if o["status"] != "keep" && o["status"] != "" {
		s += "set -g status-position " + o["status"] + "\n"
	}
	return s
}
