// Package privileged is the ONLY place arch-uwu asks for administrator
// rights. It uses sudo, once per apply:
//
//  1. Auth runs "sudo -v" on the user's terminal. The password is typed into
//     sudo itself; arch-uwu never reads, stores or passes it on.
//  2. Apply sends ONE shell script to "sudo -n sh -s" (stdin) that performs all
//     root-owned writes of the run. -n means sudo can never prompt a second
//     time: if the credentials are gone it fails and the engine rolls back.
//
// The program itself never runs as root.
package privileged

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Op is one root-owned file operation.
type Op struct {
	Path   string
	Data   []byte
	Mode   fs.FileMode
	Remove bool
}

// Test seams.
var (
	// LookPath finds sudo.
	LookPath = exec.LookPath
	// RunScript executes a script as root (default: sudo -n sh -s).
	RunScript = func(ctx context.Context, script string) error {
		cmd := exec.CommandContext(ctx, "sudo", "-n", "sh", "-s")
		cmd.Stdin = strings.NewReader(script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			return fmt.Errorf("sudo failed: %s", msg)
		}
		return nil
	}
	// RunAuth asks sudo for the password on the terminal (default: sudo -v).
	RunAuth = func(in io.Reader, out, errw io.Writer) error {
		cmd := exec.Command("sudo", "-v")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errw
		return cmd.Run()
	}
	// RunCat reads a file as root (default: sudo -n cat).
	RunCat = func(ctx context.Context, path string) ([]byte, error) {
		return exec.CommandContext(ctx, "sudo", "-n", "cat", "--", path).Output()
	}
)

// Available reports whether elevation is possible on this system.
func Available() error {
	if _, err := LookPath("sudo"); err != nil {
		return errors.New("sudo is not installed, so system files cannot be changed")
	}
	return nil
}

// Auth makes sudo ask for the password (or confirm a cached one).
func Auth(in io.Reader, out, errw io.Writer) error {
	if err := Available(); err != nil {
		return err
	}
	if err := RunAuth(in, out, errw); err != nil {
		return fmt.Errorf("sudo authentication failed: %w", err)
	}
	return nil
}

// ReadFile reads path, falling back to "sudo -n cat" when the file is not
// readable for the user. It never prompts.
func ReadFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err == nil || !errors.Is(err, fs.ErrPermission) {
		return b, err
	}
	if Available() != nil {
		return nil, err
	}
	return RunCat(context.Background(), path)
}

func q(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Script renders ops as one POSIX sh script. File contents travel inside the
// script (base64), so no temp files on disk that another process could swap.
// It works in two phases: everything is written to temp files first (a failure
// there changes nothing, and an EXIT trap removes them), then moved into place.
func Script(ops []Op) string {
	var pending, commit strings.Builder
	var tmps []string
	for i, o := range ops {
		if o.Remove {
			fmt.Fprintf(&commit, "rm -f -- %s\n", q(o.Path))
			continue
		}
		mode := o.Mode.Perm()
		if mode == 0 {
			mode = 0o644
		}
		tmp := q(o.Path + fmt.Sprintf(".uwu-new%d", i))
		tmps = append(tmps, tmp)
		fmt.Fprintf(&pending, "mkdir -p -- %s\n", q(filepath.Dir(o.Path)))
		fmt.Fprintf(&pending, "printf '%%s' %s | base64 -d > %s\n", q(base64.StdEncoding.EncodeToString(o.Data)), tmp)
		fmt.Fprintf(&pending, "chmod %04o %s\n", uint32(mode), tmp)
		fmt.Fprintf(&commit, "mv -f -- %s %s\n", tmp, q(o.Path))
	}
	var b strings.Builder
	b.WriteString("set -eu\numask 022\n")
	if len(tmps) > 0 {
		fmt.Fprintf(&b, "trap 'rm -f -- %s' EXIT\n", strings.ReplaceAll(strings.Join(tmps, " "), "'", `'\''`))
	}
	b.WriteString(pending.String())
	b.WriteString(commit.String())
	return b.String()
}

// Apply performs all ops with ONE sudo call.
func Apply(ctx context.Context, ops []Op) error {
	if len(ops) == 0 {
		return nil
	}
	if err := Available(); err != nil {
		return err
	}
	return RunScript(ctx, Script(ops))
}
