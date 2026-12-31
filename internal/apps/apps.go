// Package apps holds the applications shown on the Applications tab.
//
// Each entry knows its package, how it is installed (pacman or AUR via yay),
// whether the action installs or removes it, and which PinkDark module(s)
// customize it. Nothing in this file runs commands by itself.
package apps

import (
	"os/exec"
	"strings"

	"github.com/arch-uwu/arch-uwu/internal/module"
)

// Kind is the action an entry performs.
type Kind int

const (
	KindInstall Kind = iota
	KindRemove
)

// Entry is one row of the Applications tab.
type Entry struct {
	ID, Name, Desc string
	Pkg            string
	// NeedPkgs are additional packages that must be installed for the entry
	// to count as installed (for example sddm next to sddm-silent-theme).
	NeedPkgs []string
	// ExtraPkgs are official packages installed together with an AUR package.
	ExtraPkgs []string
	AUR       bool
	Kind      Kind
	// Modules are the PinkDark modules that customize this application.
	// They are applied (with a backup) right after an install and whenever
	// the installed row is activated.
	Modules []module.Module
	// Theme says where the PinkDark colors come from for this application:
	// its own config, the Qt/KDE palette or the GTK theme.
	Theme string
	// Cmd, when set, overrides the automatic command (bootstrap of yay).
	Cmd []string
}

// Run is the test seam for checking whether a package is installed.
var Run = func(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

// Installed reports whether the package is installed (via pacman -Q).
func (e *Entry) Installed() bool {
	if e.Pkg == "" {
		return false
	}
	for _, p := range append([]string{e.Pkg}, e.NeedPkgs...) {
		if p == "" {
			continue
		}
		if _, err := Run("pacman", "-Q", p); err != nil {
			return false
		}
	}
	return true
}

// Command returns the argv that installs (or removes) the package.
// The pacman forms use "sudo -n": the TUI authenticates sudo once via
// `sudo -v` before running them, so they can never hang asking for a password.
func (e *Entry) Command() []string {
	if len(e.Cmd) > 0 {
		return e.Cmd
	}
	if e.Kind == KindRemove {
		return []string{"sudo", "-n", "pacman", "-Rns", "--noconfirm", e.Pkg}
	}
	if e.AUR {
		if len(e.ExtraPkgs) > 0 {
			cmd := "sudo -n pacman -S --needed --noconfirm " + strings.Join(e.ExtraPkgs, " ") +
				" && yay -S --needed --noconfirm " + e.Pkg
			return []string{"sh", "-c", cmd}
		}
		return []string{"yay", "-S", "--needed", "--noconfirm", e.Pkg}
	}
	if len(e.ExtraPkgs) > 0 {
		return append([]string{"sudo", "-n", "pacman", "-S", "--needed", "--noconfirm", e.Pkg}, e.ExtraPkgs...)
	}
	return []string{"sudo", "-n", "pacman", "-S", "--needed", "--noconfirm", e.Pkg}
}

// CommandString formats Command for the confirmation dialog.
func (e *Entry) CommandString() string { return strings.Join(e.Command(), " ") }
