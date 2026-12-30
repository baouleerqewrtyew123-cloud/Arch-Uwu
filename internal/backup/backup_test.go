package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotRestoreIsExact(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{Root: filepath.Join(dir, "bk")}
	existing := filepath.Join(dir, "existing.conf")
	created := filepath.Join(dir, "sub", "created.conf")
	os.WriteFile(existing, []byte("original"), 0o600)

	snap, err := m.Snapshot("test", []string{existing, created, existing})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Entries) != 2 {
		t.Fatalf("duplicates not removed: %d entries", len(snap.Entries))
	}

	// Simulate an apply: modify one file, create the other.
	os.WriteFile(existing, []byte("modified"), 0o600)
	os.MkdirAll(filepath.Dir(created), 0o755)
	os.WriteFile(created, []byte("new"), 0o644)

	if err := m.Restore(snap.ID); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(existing); string(b) != "original" {
		t.Fatalf("existing not restored: %q", b)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatal("file that did not exist before was not removed")
	}
}

func TestRestoreSingleFile(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{Root: filepath.Join(dir, "bk")}
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	os.WriteFile(a, []byte("a0"), 0o644)
	os.WriteFile(b, []byte("b0"), 0o644)
	snap, _ := m.Snapshot("t", []string{a, b})
	os.WriteFile(a, []byte("a1"), 0o644)
	os.WriteFile(b, []byte("b1"), 0o644)

	if err := m.Restore(snap.ID, a); err != nil {
		t.Fatal(err)
	}
	if x, _ := os.ReadFile(a); string(x) != "a0" {
		t.Fatal("a not restored")
	}
	if x, _ := os.ReadFile(b); string(x) != "b1" {
		t.Fatal("b should have been left alone")
	}
}

func TestCorruptedBackupNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{Root: filepath.Join(dir, "bk")}
	f := filepath.Join(dir, "f")
	os.WriteFile(f, []byte("good"), 0o644)
	snap, _ := m.Snapshot("t", []string{f})
	os.WriteFile(f, []byte("current"), 0o644)
	os.WriteFile(filepath.Join(m.Root, snap.ID, snap.Entries[0].Stored), []byte("tampered"), 0o600)

	if err := m.Restore(snap.ID); err == nil {
		t.Fatal("expected checksum error")
	}
	if x, _ := os.ReadFile(f); string(x) != "current" {
		t.Fatalf("file was overwritten by a corrupted backup: %q", x)
	}
}

func TestListNewestFirst(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{Root: filepath.Join(dir, "bk")}
	f := filepath.Join(dir, "f")
	os.WriteFile(f, []byte("x"), 0o644)
	a, _ := m.Snapshot("first", []string{f})
	b, _ := m.Snapshot("second", []string{f})
	list, err := m.List()
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	if list[0].ID != b.ID || list[1].ID != a.ID {
		t.Fatal("not sorted newest first")
	}
}

func TestPruneKeepsNewestAndNamedBackups(t *testing.T) {
	m := &Manager{Root: t.TempDir()}
	f := filepath.Join(t.TempDir(), "f")
	os.WriteFile(f, []byte("x"), 0o644)
	for i := 0; i < 5; i++ {
		label := fmt.Sprintf("auto %d", i)
		if i == 0 {
			label = "keep: my own"
		}
		if _, err := m.Snapshot(label, []string{f}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := m.Prune(2)
	if err != nil || n != 2 {
		t.Fatalf("removed %d err %v, want 2", n, err)
	}
	left, _ := m.List()
	if len(left) != 3 {
		t.Fatalf("%d snapshots left, want 3 (2 newest + the named one)", len(left))
	}
	named := false
	for _, s := range left {
		if s.Label == "keep: my own" {
			named = true
		}
	}
	if !named {
		t.Fatal("named backup was pruned")
	}
}

func TestRootEntriesNeedAPrivilegedWriter(t *testing.T) {
	m := &Manager{Root: t.TempDir()}
	dir := t.TempDir()
	f := filepath.Join(dir, "sys.conf")
	os.WriteFile(f, []byte("old"), 0o644)
	snap, err := m.SnapshotWith("x", []string{f}, map[string]bool{f: true})
	if err != nil || !snap.Entries[0].Root {
		t.Fatalf("%v %v", snap, err)
	}
	os.WriteFile(f, []byte("new"), 0o644)
	if err := m.Restore(snap.ID); err == nil {
		t.Fatal("restoring a root entry without a writer must fail")
	}
	if b, _ := os.ReadFile(f); string(b) != "new" {
		t.Fatal("nothing may be changed when the restore is refused")
	}
	var got []RootOp
	m.ApplyRoot = func(ops []RootOp) error { got = ops; return os.WriteFile(ops[0].Path, ops[0].Data, 0o644) }
	if err := m.Restore(snap.ID); err != nil || len(got) != 1 {
		t.Fatalf("%v %v", err, got)
	}
	if b, _ := os.ReadFile(f); string(b) != "old" {
		t.Fatalf("got %q", b)
	}
}
