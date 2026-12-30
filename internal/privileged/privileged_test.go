package privileged

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSudo runs the script with the real sh, without sudo, and counts calls.
func fakeSudo(t *testing.T) *int {
	t.Helper()
	calls := 0
	oldRun, oldLook := RunScript, LookPath
	RunScript = func(ctx context.Context, script string) error {
		calls++
		cmd := exec.CommandContext(ctx, "sh", "-s")
		cmd.Stdin = strings.NewReader(script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("script output: %s", out)
		}
		return err
	}
	LookPath = func(string) (string, error) { return "/fake/sudo", nil }
	t.Cleanup(func() { RunScript, LookPath = oldRun, oldLook })
	return &calls
}

func TestApplyWritesAndRemovesInOneCall(t *testing.T) {
	calls := fakeSudo(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "etc", "sddm.conf.d", "it's a file.conf") // quote + space + new dir
	b := filepath.Join(dir, "old.conf")
	if err := os.WriteFile(b, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	data := []byte("[Theme]\nCurrent=catppuccin\n\x00binary\n")
	err := Apply(context.Background(), []Op{{Path: a, Data: data, Mode: 0o644}, {Path: b, Remove: true}})
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 1 {
		t.Fatalf("sudo called %d times, want 1", *calls)
	}
	got, err := os.ReadFile(a)
	if err != nil || string(got) != string(data) {
		t.Fatalf("content %q err %v", got, err)
	}
	if fi, _ := os.Stat(a); fi.Mode().Perm() != fs.FileMode(0o644) {
		t.Fatalf("mode %v", fi.Mode())
	}
	if _, err := os.Stat(b); err == nil {
		t.Fatal("file not removed")
	}
	if ents, _ := os.ReadDir(filepath.Dir(a)); len(ents) != 1 {
		t.Fatalf("temp file left behind: %v", ents)
	}
}

func TestScriptFailureIsReported(t *testing.T) {
	fakeSudo(t)
	// the parent is a regular file, so mkdir -p must fail and set -e stops
	dir := t.TempDir()
	f := filepath.Join(dir, "f")
	os.WriteFile(f, nil, 0o644)
	if err := Apply(context.Background(), []Op{{Path: filepath.Join(f, "x", "y"), Data: []byte("a")}}); err == nil {
		t.Fatal("expected error")
	}
}

func TestNoSudoIsAClearError(t *testing.T) {
	old := LookPath
	LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	defer func() { LookPath = old }()
	if err := Available(); err == nil || !strings.Contains(err.Error(), "sudo") {
		t.Fatalf("got %v", err)
	}
	if err := Apply(context.Background(), []Op{{Path: "/x", Data: nil}}); err == nil {
		t.Fatal("Apply must fail without sudo")
	}
}

func TestScriptNeverContainsPlainContent(t *testing.T) {
	s := Script([]Op{{Path: "/etc/a", Data: []byte("SECRET-VALUE")}})
	if strings.Contains(s, "SECRET-VALUE") {
		t.Fatal("content must be base64 in the script")
	}
	if !strings.HasPrefix(s, "set -eu") {
		t.Fatal("script must stop on the first error")
	}
}

func TestReadFileFallsBackToSudoCat(t *testing.T) {
	old := RunCat
	RunCat = func(context.Context, string) ([]byte, error) { return []byte("root data"), nil }
	defer func() { RunCat = old }()
	oldL := LookPath
	LookPath = func(string) (string, error) { return "/fake/sudo", nil }
	defer func() { LookPath = oldL }()
	if os.Getuid() == 0 {
		t.Skip("root can read everything")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "secret")
	os.WriteFile(p, []byte("x"), 0o000)
	got, err := ReadFile(p)
	if err != nil || string(got) != "root data" {
		t.Fatalf("%q %v", got, err)
	}
}
