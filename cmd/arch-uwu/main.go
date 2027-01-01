// SPDX-License-Identifier: GPL-3.0-or-later
// Command arch-uwu applies the user's PinkDark configs to an existing Arch Linux.
//
//	arch-uwu             start the interactive TUI
//	arch-uwu -status     print the Femboyness breakdown and exit (no TUI, no writes)
//	arch-uwu -no-humor   disable all jokes
//	arch-uwu -version
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/femboyness"
	"github.com/arch-uwu/arch-uwu/internal/humor"
	"github.com/arch-uwu/arch-uwu/internal/registry"
	"github.com/arch-uwu/arch-uwu/internal/tui"
)

const version = "0.8.0"

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		status      = flag.Bool("status", false, "print the Femboyness breakdown and exit")
		noHumor     = flag.Bool("no-humor", false, "disable all jokes")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("arch-uwu", version)
		return
	}
	humor.Enabled = !*noHumor
	tui.Version = version

	reg := registry.New()
	if *status {
		printStatus(reg)
		return
	}

	bk, err := backup.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "arch-uwu: cannot locate the backup directory:", err)
		os.Exit(1)
	}
	if err := tui.Run(reg, bk); err != nil {
		fmt.Fprintln(os.Stderr, "arch-uwu:", err)
		os.Exit(1)
	}
}

func printStatus(reg *registry.Registry) {
	rep := femboyness.Compute(reg.All)
	fmt.Printf("FEMBOYNESS: %d/%d (%s)\n\n", rep.Total, femboyness.Max, rep.Level)
	for _, c := range rep.Cats {
		switch {
		case !c.Implemented:
			fmt.Printf("  %-22s  --/%-2d  not implemented\n", c.Def.Name, c.Def.Weight)
		default:
			fmt.Printf("  %-22s %5.1f/%-3d  %d/%d checks\n", c.Def.Name, c.Points, c.Def.Weight, c.Passed, c.Total)
			for _, m := range c.Modules {
				for _, ch := range m.Checks {
					mark := "ok  "
					if !ch.OK {
						mark = "FAIL"
					}
					fmt.Printf("      [%s] %s\n", mark, ch.Name)
				}
			}
		}
	}
	for _, m := range reg.All {
		if d := m.Detect(); !d.Usable() && d.Note != "" {
			fmt.Printf("\n%s: %s\n", m.Name(), d.Note)
		}
	}
}
