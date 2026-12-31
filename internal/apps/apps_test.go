package apps

import (
	"errors"
	"testing"
)

func TestCommand(t *testing.T) {
	cases := []struct {
		e    Entry
		want string
	}{
		{Entry{Pkg: "discord"}, "sudo -n pacman -S --needed --noconfirm discord"},
		{Entry{Pkg: "zen-browser-bin", AUR: true}, "yay -S --needed --noconfirm zen-browser-bin"},
		{Entry{Pkg: "vim", Kind: KindRemove}, "sudo -n pacman -Rns --noconfirm vim"},
		{Entry{Pkg: "sddm-silent-theme", AUR: true, ExtraPkgs: []string{"sddm"}},
			"sh -c sudo -n pacman -S --needed --noconfirm sddm && yay -S --needed --noconfirm sddm-silent-theme"},
		{Entry{Pkg: "yay", Cmd: []string{"sh", "-c", "bootstrap"}}, "sh -c bootstrap"},
	}
	for _, c := range cases {
		if got := c.e.CommandString(); got != c.want {
			t.Errorf("CommandString() = %q, want %q", got, c.want)
		}
	}
}

func TestInstalledChecksNeedPkgs(t *testing.T) {
	old := Run
	t.Cleanup(func() { Run = old })
	installed := map[string]bool{"sddm-silent-theme": true}
	Run = func(name string, args ...string) (string, error) {
		if name != "pacman" || len(args) != 2 || args[0] != "-Q" {
			t.Errorf("unexpected command: %s %v", name, args)
		}
		if installed[args[1]] {
			return "x 1.0-1\n", nil
		}
		return "", errors.New("package not found")
	}
	e := Entry{Pkg: "sddm-silent-theme", NeedPkgs: []string{"sddm"}}
	if e.Installed() {
		t.Error("SDDM Theme must be not installed while sddm itself is missing")
	}
	installed["sddm"] = true
	if !e.Installed() {
		t.Error("SDDM Theme must be installed when both packages exist")
	}
}

func TestInstalledUsesPacmanQuery(t *testing.T) {
	old := Run
	t.Cleanup(func() { Run = old })
	Run = func(name string, args ...string) (string, error) {
		if name != "pacman" || len(args) != 2 || args[0] != "-Q" {
			t.Errorf("unexpected command: %s %v", name, args)
		}
		if args[1] == "installed" {
			return "installed 1.0-1\n", nil
		}
		return "", errors.New("package not found")
	}
	if !(&Entry{Pkg: "installed"}).Installed() {
		t.Error("installed package reported as missing")
	}
	if (&Entry{Pkg: "missing"}).Installed() {
		t.Error("missing package reported as installed")
	}
	if (&Entry{}).Installed() {
		t.Error("entry without a package must not be installed")
	}
}
