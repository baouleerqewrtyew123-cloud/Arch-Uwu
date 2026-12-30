package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/fsx"
	"github.com/arch-uwu/arch-uwu/internal/modules/themed"
	"github.com/arch-uwu/arch-uwu/internal/palette"
)

// hyprFile returns the name of our generated Hyprland file for id: .lua when
// the user's Hyprland is configured in Lua, else .conf.
func hyprFile(id string) string {
	if isLua(hyprDir()) {
		return "arch-uwu-" + id + ".lua"
	}
	return "arch-uwu-" + id + ".conf"
}

// hyprIncludeEdit keeps ONE managed block in the main Hyprland config that
// loads our file (require / source), in the syntax the user's config uses.
func hyprIncludeEdit(label, id string) themed.Edit {
	return themed.Edit{
		Label: label,
		Path:  func(string) string { return hyprMain(hyprDir()) },
		Apply: func(src, _ string, _ palette.Preset, _ themed.Opts) (string, error) {
			line := "source = " + tilde(filepath.Join(hyprDir(), hyprFile(id)))
			if isLua(hyprDir()) {
				line = `require("arch-uwu-` + id + `")`
			}
			return fsx.UpsertBlock(src, hyprCmt(hyprDir()), id, line)
		},
		Revert: func(src string) (string, error) {
			for _, c := range []string{"#", "--"} {
				var err error
				if src, err = fsx.RemoveBlock(src, c, id); err != nil {
					return "", err
				}
			}
			return src, nil
		},
	}
}

// hyprRequires refuses a Lua main file that ends with `return`: nothing can
// be added after it.
func hyprRequires(id string) func(string, themed.Opts) error {
	return func(string, themed.Opts) error {
		main := hyprMain(hyprDir())
		if b, err := os.ReadFile(main); err == nil && isLua(hyprDir()) && !fsx.HasBlock(string(b), "--", id) &&
			fsx.LuaEndsWithReturn(string(b)) {
			return errors.New(main + ` ends with "return", Lua allows nothing after it - add require("arch-uwu-` + id + `") above it yourself`)
		}
		return nil
	}
}

// execOnce renders commands that run once at Hyprland start, in either syntax.
func execOnce(cmds ...string) string {
	var b strings.Builder
	if isLua(hyprDir()) {
		b.WriteString("hl.on(\"hyprland.start\", function()\n")
		for _, c := range cmds {
			fmt.Fprintf(&b, "    hl.exec_cmd(%q)\n", c)
		}
		b.WriteString("end)\n")
		return b.String()
	}
	for _, c := range cmds {
		fmt.Fprintf(&b, "exec-once = %s\n", c)
	}
	return b.String()
}
