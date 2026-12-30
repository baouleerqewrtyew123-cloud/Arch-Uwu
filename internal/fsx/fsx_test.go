package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpsertBlockKeepsUserContent(t *testing.T) {
	src := "monitor=,preferred,auto,1\n$mod = SUPER\n"
	out, err := UpsertBlock(src, "#", "x", "source = a")
	if err != nil {
		t.Fatal(err)
	}
	want := "monitor=,preferred,auto,1\n$mod = SUPER\n\n# >>> arch-uwu:x >>>\nsource = a\n# <<< arch-uwu:x <<<\n"
	if out != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out, want)
	}
	// Idempotent.
	again, _ := UpsertBlock(out, "#", "x", "source = a")
	if again != out {
		t.Fatal("second upsert changed the file")
	}
	// Replacing the body keeps everything around it.
	repl, _ := UpsertBlock(out+"tail\n", "#", "x", "source = b")
	if repl != "monitor=,preferred,auto,1\n$mod = SUPER\n\n# >>> arch-uwu:x >>>\nsource = b\n# <<< arch-uwu:x <<<\ntail\n" {
		t.Fatalf("bad replace: %q", repl)
	}
}

func TestRemoveBlockRestoresOriginal(t *testing.T) {
	src := "a\nb\n"
	with, _ := UpsertBlock(src, "#", "x", "z")
	got, err := RemoveBlock(with, "#", "x")
	if err != nil || got != src {
		t.Fatalf("got %q err %v, want %q", got, err, src)
	}
}

func TestMalformedBlockIsRefused(t *testing.T) {
	src := "a\n# >>> arch-uwu:x >>>\nhalf\n"
	if _, err := UpsertBlock(src, "#", "x", "z"); !errors.Is(err, ErrMalformedBlock) {
		t.Fatalf("want ErrMalformedBlock, got %v", err)
	}
	if _, err := RemoveBlock(src, "#", "x"); !errors.Is(err, ErrMalformedBlock) {
		t.Fatalf("want ErrMalformedBlock, got %v", err)
	}
}

func TestWriteAtomicPreservesSymlinkAndMode(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles", "hyprland.conf")
	link := filepath.Join(dir, "config", "hyprland.conf")
	os.MkdirAll(filepath.Dir(real), 0o755)
	os.MkdirAll(filepath.Dir(link), 0o755)
	os.WriteFile(real, []byte("old"), 0o600)
	os.Symlink(real, link)

	if err := WriteAtomic(link, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink was replaced by a regular file")
	}
	if b, _ := os.ReadFile(real); string(b) != "new" {
		t.Fatalf("target not updated: %q", b)
	}
	if fi, _ := os.Stat(real); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode changed to %v", fi.Mode().Perm())
	}
}

func TestTopBlockRoundTrip(t *testing.T) {
	src := "window { color: red; }\n"
	with, _ := UpsertBlockAt(src, "/*|*/", "w", `@import "x.css";`, true)
	if want := "/* >>> arch-uwu:w >>> */\n@import \"x.css\";\n/* <<< arch-uwu:w <<< */\n\nwindow { color: red; }\n"; with != want {
		t.Fatalf("got %q", with)
	}
	if got, _ := RemoveBlock(with, "/*|*/", "w"); got != src {
		t.Fatalf("not restored: %q", got)
	}
}
