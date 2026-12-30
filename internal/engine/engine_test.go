package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/arch-uwu/arch-uwu/internal/backup"
	"github.com/arch-uwu/arch-uwu/internal/module"
)

type fakeMod struct {
	path        string
	content     string
	validateErr error
	reloads     int
}

func (f *fakeMod) ID() string                { return "fake" }
func (f *fakeMod) Name() string              { return "Fake" }
func (f *fakeMod) Category() module.Category { return module.CatApps }
func (f *fakeMod) Detect() module.Detection {
	return module.Detection{Installed: true, ConfigFound: true}
}
func (f *fakeMod) Paths() []string       { return []string{f.path} }
func (f *fakeMod) Check() []module.Check { return nil }
func (f *fakeMod) Plan() ([]module.Change, error) {
	return []module.Change{{Path: f.path, Content: []byte(f.content), Mode: 0o644}}, nil
}
func (f *fakeMod) Reload(context.Context) error   { f.reloads++; return nil }
func (f *fakeMod) Validate(context.Context) error { return f.validateErr }

func TestFailedValidationRollsBackAndReloads(t *testing.T) {
	dir := t.TempDir()
	bk := &backup.Manager{Root: filepath.Join(dir, "bk")}
	f := &fakeMod{path: filepath.Join(dir, "conf"), content: "new", validateErr: errors.New("bad line 3")}
	os.WriteFile(f.path, []byte("old"), 0o644)

	plans, _, _ := Plans([]module.Module{f})
	_, err := Run(context.Background(), bk, "t", plans, nil)
	var rb *RollbackError
	if !errors.As(err, &rb) {
		t.Fatalf("want RollbackError, got %v", err)
	}
	if b, _ := os.ReadFile(f.path); string(b) != "old" {
		t.Fatalf("not rolled back: %q", b)
	}
	if f.reloads < 2 { // once after writing, once after rolling back
		t.Fatalf("app reloaded %d times, want >= 2", f.reloads)
	}
}

func TestBackupFailureChangesNothing(t *testing.T) {
	dir := t.TempDir()
	// Backup root is a file, so creating it must fail.
	blocker := filepath.Join(dir, "blocker")
	os.WriteFile(blocker, []byte("x"), 0o644)
	bk := &backup.Manager{Root: filepath.Join(blocker, "bk")}
	f := &fakeMod{path: filepath.Join(dir, "conf"), content: "new"}
	os.WriteFile(f.path, []byte("old"), 0o644)

	plans, _, _ := Plans([]module.Module{f})
	if _, err := Run(context.Background(), bk, "t", plans, nil); err == nil {
		t.Fatal("expected an error")
	}
	if b, _ := os.ReadFile(f.path); string(b) != "old" {
		t.Fatalf("file was modified without a backup: %q", b)
	}
}

func TestRestoreCreatesUndoSnapshot(t *testing.T) {
	dir := t.TempDir()
	bk := &backup.Manager{Root: filepath.Join(dir, "bk")}
	f := &fakeMod{path: filepath.Join(dir, "conf"), content: "new"}
	os.WriteFile(f.path, []byte("old"), 0o644)

	plans, _, _ := Plans([]module.Module{f})
	res, err := Run(context.Background(), bk, "apply", plans, nil)
	if err != nil {
		t.Fatal(err)
	}
	rres, err := Restore(context.Background(), bk, res.SnapshotID, []module.Module{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f.path); string(b) != "old" {
		t.Fatalf("restore failed: %q", b)
	}
	// The pre-restore snapshot lets the user undo the restore.
	if err := bk.Restore(rres.SnapshotID); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f.path); string(b) != "new" {
		t.Fatalf("undo of restore failed: %q", b)
	}
}
