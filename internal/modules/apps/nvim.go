package apps

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// Nvim themes a LazyVim setup through one extra plugin spec file; init.lua is
// never edited. lazy.nvim merges it with the user's own specs.
func Nvim() *themed.Module {
	return themed.New(&themed.Spec{
		ID: "nvim", Name: "Neovim (LazyVim)", Bin: "nvim", Dir: "nvim", Cat: module.CatApps,
		Cmt: func(s string) string { return "-- " + s },
		Options: []themed.Option{
			{Key: "transparent", Label: "Transparent", Values: onOff, Default: "off"},
		},
		Ready: lazyVim,
		Files: func(_ string, p palette.Preset, o themed.Opts) []themed.File {
			return []themed.File{{Name: "lua/plugins/arch-uwu.lua", Body: nvimLua(p, o)}}
		},
		// loadfile only compiles the chunk, nothing is executed.
		Validate: func(ctx context.Context, path string, _ []byte) error {
			ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			lua := fmt.Sprintf("lua local f, e = loadfile([==[%s]==]) if not f then io.stderr:write(e) vim.cmd('cq') end", path)
			if out, err := themed.Output(ctx, "nvim", "--clean", "--headless", "-c", lua, "-c", "qa!"); err != nil {
				return fmt.Errorf("nvim cannot load %s: %v %s", path, err, strings.TrimSpace(string(out)))
			}
			return nil
		},
	})
}

func lazyVim(dir string) error {
	if exists(filepath.Join(dir, "lazyvim.json")) {
		return nil
	}
	if b, err := os.ReadFile(filepath.Join(dir, "lua", "config", "lazy.lua")); err == nil && strings.Contains(string(b), "LazyVim") {
		return nil
	}
	return errors.New("no LazyVim setup found in " + dir + " (arch-uwu themes LazyVim only and does not install it) - skipped")
}

func nvimLua(p palette.Preset, o themed.Opts) string {
	border := "rounded"
	highlights := []struct {
		group string
		fg    palette.RGB
		bold  bool
	}{
		{"SnacksDashboardHeader", p.Accent, true},
		{"SnacksDashboardIcon", p.Accent, false},
		{"SnacksDashboardKey", p.Secondary, true},
		{"FloatBorder", p.Accent, false},
		{"TelescopeBorder", p.Accent, false},
		{"TelescopeTitle", p.Secondary, true},
		{"SnacksPickerBorder", p.Accent, false},
		{"SnacksPickerTitle", p.Secondary, true},
		{"CursorLineNr", p.Accent, true},
		{"WinSeparator", p.Accent, false},
	}
	var hl strings.Builder
	for _, h := range highlights {
		fmt.Fprintf(&hl, "          %s = { fg = %q, bold = %v },\n", h.group, hx(h.fg), h.bold)
	}
	fmt.Fprintf(&hl, "          Visual = { bg = %q },\n", hx(palette.Lerp(mocha.Base, p.Accent, 0.25)))
	fmt.Fprintf(&hl, "          TelescopeSelection = { fg = %q, bg = %q, bold = true },\n", hx(p.Accent), hx(mocha.Surface0))
	return fmt.Sprintf(`return {
  {
    "catppuccin/nvim",
    name = "catppuccin",
    opts = {
      flavour = "mocha",
      transparent_background = %t,
      float = { border = %q },
      custom_highlights = function()
        return {
%s        }
      end,
    },
  },
  { "LazyVim/LazyVim", opts = { colorscheme = "catppuccin-mocha" } },
  {
    "nvim-lualine/lualine.nvim",
    opts = {
      options = {
        section_separators = { left = "\u{e0b4}", right = "\u{e0b6}" },
        component_separators = "",
      },
    },
  },
  {
    "akinsho/bufferline.nvim",
    opts = { options = { separator_style = "slant", indicator = { style = "underline" } } },
  },
  {
    "neovim/nvim-lspconfig",
    opts = { diagnostics = { float = { border = %q }, virtual_text = { prefix = "●" } } },
  },
  {
    "folke/snacks.nvim",
    opts = {
      dashboard = {
        preset = {
          header = [[
 /\_/\
( o.o )   arch-uwu
 > ^ <    I use Neovim btw]],
        },
      },
    },
  },
}
`, o["transparent"] == "on", border, hl.String(), border)
}
