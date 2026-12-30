package desktop_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/engine"
	"github.com/arch-uwu/arch-uwu/internal/module"
	"github.com/arch-uwu/arch-uwu/internal/modules/desktop"
	"github.com/arch-uwu/arch-uwu/internal/palette"
	"github.com/arch-uwu/arch-uwu/internal/privileged"
)

type sddmEnv struct {
	home, etc, conf, main string
	sudoCalls             *int
	failSudo              *bool
	bk                    *backup.Manager
}

// sddmSandbox: /etc and /usr/share/sddm/themes live in the sandbox; sudo is a
// fake that runs the script with the real sh (no root involved).
func sddmSandbox(t *testing.T, themes ...string) *sddmEnv {
	t.Helper()
	home, _ := sandbox(t)
	e := &sddmEnv{home: home, etc: filepath.Join(home, "etc")}
	e.conf = filepath.Join(e.etc, "sddm.conf.d")
	e.main = filepath.Join(e.etc, "sddm.conf")
	themeDir := filepath.Join(home, "usr", "share", "sddm", "themes")
	for _, n := range themes {
		write(t, filepath.Join(themeDir, n, "metadata.desktop"), "[SddmGreeterTheme]\n")
	}
	os.MkdirAll(themeDir, 0o755)
	t.Cleanup(desktop.SetSDDMPaths(e.conf, e.main, []string{themeDir}))

	calls, fail := 0, false
	e.sudoCalls, e.failSudo = &calls, &fail
	oldRun, oldLook := privileged.RunScript, privileged.LookPath
	t.Cleanup(func() { privileged.RunScript, privileged.LookPath = oldRun, oldLook })
	privileged.LookPath = func(string) (string, error) { return "/fake/sudo", nil }
	privileged.RunScript = func(ctx context.Context, script string) error {
		calls++
		if fail {
			return errors.New("sudo: a password is required")
		}
		cmd := exec.CommandContext(ctx, "sh", "-s")
		cmd.Stdin = strings.NewReader(script)
		if out, err := cmd.CombinedOutput(); err != nil {
			return errors.New(string(out))
		}
		return nil
	}
	e.bk = &backup.Manager{Root: filepath.Join(home, "backups")}
	return e
}

var allThemes = []string{"catppuccin-mocha-lavender", "catppuccin-mocha-mauve", "catppuccin-mocha-pink", "catppuccin-latte-lavender", "breeze"}

func (e *sddmEnv) dropin() string { return filepath.Join(e.conf, "zz-arch-uwu.conf") }

func TestSDDMApplyUsesOneSudoCallAndEveryPreset(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	want := map[string]string{
		"mocha-lavender": "catppuccin-mocha-lavender", "mocha-mauve": "catppuccin-mocha-mauve",
		"mocha-pink": "catppuccin-mocha-pink", "mocha-minimal": "catppuccin-mocha-lavender",
	}
	m := desktop.NewSDDM()
	for _, p := range palette.Presets {
		m.SetPreset(p.ID)
		plan, err := m.Plan()
		if err != nil {
			t.Fatal(p.ID, err)
		}
		if len(plan) != 1 || !plan[0].Root || plan[0].Path != e.dropin() {
			t.Fatalf("%s: plan %+v", p.ID, plan)
		}
		*e.sudoCalls = 0
		res, err := engine.Run(context.Background(), e.bk, "sddm", []engine.Plan{{Module: m, Changes: plan}}, nil)
		if err != nil || res.NoOp {
			t.Fatal(p.ID, res, err)
		}
		if *e.sudoCalls != 1 {
			t.Fatalf("%s: %d sudo calls, want exactly 1", p.ID, *e.sudoCalls)
		}
		if got := read(e.dropin()); !strings.Contains(got, "Current="+want[p.ID]+"\n") {
			t.Fatalf("%s: drop-in %q", p.ID, got)
		}
		for _, c := range m.Check() {
			if !c.OK {
				t.Errorf("%s: check %q failed (%s)", p.ID, c.Name, c.Detail)
			}
		}
		if got := m.Preset(); got != p.ID {
			t.Errorf("Preset() = %q, want %q", got, p.ID)
		}
		if again, err := m.Plan(); err != nil || len(again) != 0 {
			t.Fatalf("%s: not idempotent: %v %v", p.ID, again, err)
		}
	}
}

func TestSDDMLatteIsNeverPicked(t *testing.T) {
	e := sddmSandbox(t, "catppuccin-latte-lavender", "breeze")
	_, err := desktop.NewSDDM().Plan()
	var nu *module.NotUsableError
	if !errors.As(err, &nu) || !strings.Contains(nu.Reason, "does not download") {
		t.Fatalf("got %v", err)
	}
	if desktop.NewSDDM().Detect().Usable() {
		t.Fatal("must not be usable without a Mocha theme (and so must not count against the score)")
	}
	if exists := read(e.dropin()); exists != "<missing>" {
		t.Fatal("wrote something")
	}
}

func TestSDDMWithoutSudoIsNotUsable(t *testing.T) {
	sddmSandbox(t, allThemes...)
	privileged.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	_, err := desktop.NewSDDM().Plan()
	var nu *module.NotUsableError
	if !errors.As(err, &nu) || !strings.Contains(nu.Reason, "sudo") {
		t.Fatalf("got %v", err)
	}
}

func TestSDDMMainConfOverrideIsRespected(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	write(t, e.main, "[Theme]\nCurrent=breeze\n")
	_, err := desktop.NewSDDM().Plan()
	var nu *module.NotUsableError
	if !errors.As(err, &nu) || !strings.Contains(nu.Reason, "sddm.conf") {
		t.Fatalf("got %v", err)
	}
	if read(e.main) != "[Theme]\nCurrent=breeze\n" {
		t.Fatal("the user's /etc/sddm.conf was touched")
	}
}

func TestSDDMLaterDropInBreaksTheCheck(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	m := desktop.NewSDDM()
	plan, _ := m.Plan()
	if _, err := engine.Run(context.Background(), e.bk, "x", []engine.Plan{{Module: m, Changes: plan}}, nil); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(e.conf, "zzz-other.conf"), "[Theme]\nCurrent=breeze\n")
	failed := false
	for _, c := range m.Check() {
		if !c.OK {
			failed = true
		}
	}
	if !failed {
		t.Fatal("an overriding drop-in must fail a check")
	}
}

func TestSDDMNeverReplacesForeignFile(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	write(t, e.dropin(), "[Theme]\nCurrent=mine\n")
	if _, err := desktop.NewSDDM().Plan(); err == nil {
		t.Fatal("must refuse to replace a file without our header")
	}
	if rm, err := desktop.NewSDDM().Remove(); err != nil || len(rm) != 0 {
		t.Fatalf("Remove touched a foreign file: %v %v", rm, err)
	}
}

func TestSDDMRemoveRestoresBytesAndUndoRestoresDropIn(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	write(t, filepath.Join(e.conf, "10-distro.conf"), "[General]\nNumlock=on\n")
	m := desktop.NewSDDM()
	plan, _ := m.Plan()
	if _, err := engine.Run(context.Background(), e.bk, "apply", []engine.Plan{{Module: m, Changes: plan}}, nil); err != nil {
		t.Fatal(err)
	}
	applied := read(e.dropin())
	rm, err := m.Remove()
	if err != nil || len(rm) != 1 || !rm[0].Delete || !rm[0].Root {
		t.Fatalf("remove plan %v %v", rm, err)
	}
	*e.sudoCalls = 0
	res, err := engine.Run(context.Background(), e.bk, "defaults", []engine.Plan{{Module: m, Changes: rm}}, nil)
	if err != nil || *e.sudoCalls != 1 {
		t.Fatalf("%v, sudo calls %d", err, *e.sudoCalls)
	}
	if read(e.dropin()) != "<missing>" || read(filepath.Join(e.conf, "10-distro.conf")) != "[General]\nNumlock=on\n" {
		t.Fatal("Restore Defaults must remove only our drop-in")
	}
	// undo the removal from its own snapshot: the drop-in comes back byte for byte
	snap, err := e.bk.Get(res.SnapshotID)
	if err != nil || !engine.SnapshotNeedsRoot(snap) {
		t.Fatalf("snapshot should be marked as needing root: %v %v", snap, err)
	}
	if _, err := engine.Restore(context.Background(), e.bk, res.SnapshotID, nil, nil); err != nil {
		t.Fatal(err)
	}
	if read(e.dropin()) != applied {
		t.Fatal("restore did not bring the drop-in back")
	}
}

func TestSDDMSudoFailureRollsBackUserFilesAndLeavesSystemUntouched(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	m := desktop.NewSDDM()
	plan, _ := m.Plan()
	userFile := filepath.Join(e.home, "user-file.conf")
	write(t, userFile, "original\n")
	plan = append(plan, module.Change{Path: userFile, Content: []byte("changed\n"), Mode: 0o644, Desc: "user file"})
	*e.failSudo = true
	_, err := engine.Run(context.Background(), e.bk, "x", []engine.Plan{{Module: m, Changes: plan}}, nil)
	var rb *engine.RollbackError
	if !errors.As(err, &rb) || rb.RestoreErr != nil {
		t.Fatalf("want a clean rollback, got %v", err)
	}
	if read(userFile) != "original\n" {
		t.Fatal("user file not restored")
	}
	if read(e.dropin()) != "<missing>" {
		t.Fatal("system file written although sudo failed")
	}
	if *e.sudoCalls != 1 {
		t.Fatalf("rollback must not call sudo again (calls: %d)", *e.sudoCalls)
	}
}

func TestSDDMHandEditedThemeIsNotOurs(t *testing.T) {
	e := sddmSandbox(t, allThemes...)
	m := desktop.NewSDDM()
	plan, _ := m.Plan()
	if _, err := engine.Run(context.Background(), e.bk, "x", []engine.Plan{{Module: m, Changes: plan}}, nil); err != nil {
		t.Fatal(err)
	}
	b := strings.Replace(read(e.dropin()), "Current=catppuccin-mocha-lavender", "Current=breeze", 1)
	os.WriteFile(e.dropin(), []byte(b), 0o644)
	if m.Preset() != "" {
		t.Fatal("a hand-edited theme must not count as a preset")
	}
}
