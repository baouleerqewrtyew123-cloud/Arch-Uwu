// Package fsx contains the file primitives that make arch-uwu safe to run
// on top of a user's existing, hand-written configs.
package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// WriteAtomic replaces path with data in a crash-safe way (temp file + rename).
//
// If path is a symlink (dotfile managers such as stow or chezmoi do this) the
// link is preserved and its target is rewritten. An existing file keeps its
// permission bits; mode is used only for new files.
func WriteAtomic(path string, data []byte, mode fs.FileMode) error {
	target, err := resolve(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if fi, err := os.Stat(target); err == nil {
		mode = fi.Mode().Perm()
	} else if mode == 0 {
		mode = 0o644
	}
	tmp, err := os.CreateTemp(dir, ".arch-uwu-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, target)
}

// Remove deletes path. A missing file is not an error.
func Remove(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func resolve(path string) (string, error) {
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	if fi.Mode()&fs.ModeSymlink != 0 {
		return filepath.EvalSymlinks(path)
	}
	return path, nil
}

// ErrMalformedBlock means a begin marker has no matching end marker.
// Callers must stop instead of guessing, to avoid damaging user content.
var ErrMalformedBlock = errors.New("fsx: managed block has a begin marker but no end marker")

// markers builds the begin/end lines. comment is a line-comment prefix such
// as "#" or "//", or "open|close" for block-comment-only formats ("/*|*/").
func markers(comment, id string) (begin, end string) {
	pre, post, _ := strings.Cut(comment, "|")
	f := func(arrow string) string {
		return strings.TrimSpace(fmt.Sprintf("%s %s arch-uwu:%s %s %s", pre, arrow, id, arrow, post))
	}
	return f(">>>"), f("<<<")
}

func splitLines(src string) []string {
	if src == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(src, "\n"), "\n")
}

func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func findBlock(lines []string, begin, end string) (b, e int, err error) {
	b, e = -1, -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if b < 0 && t == begin {
			b = i
		} else if b >= 0 && t == end {
			e = i
			break
		}
	}
	if b >= 0 && e < 0 {
		return 0, 0, ErrMalformedBlock
	}
	return b, e, nil
}

// HasBlock reports whether src contains the managed block id.
func HasBlock(src, comment, id string) bool {
	begin, end := markers(comment, id)
	b, e, err := findBlock(splitLines(src), begin, end)
	return err == nil && b >= 0 && e >= 0
}

// UpsertBlock inserts or replaces a managed block. Everything outside the
// markers is left byte-for-byte intact. A new block is appended at the end,
// so it takes precedence over earlier user settings in "last one wins" formats.
func UpsertBlock(src, comment, id, body string) (string, error) {
	return UpsertBlockAt(src, comment, id, body, false)
}

// UpsertBlockAt is UpsertBlock with a choice of position for a NEW block:
// top=true prepends it (needed for CSS @import, which must come first).
func UpsertBlockAt(src, comment, id, body string, top bool) (string, error) {
	begin, end := markers(comment, id)
	lines := splitLines(src)
	b, e, err := findBlock(lines, begin, end)
	if err != nil {
		return "", err
	}
	block := append([]string{begin}, splitLines(body)...)
	block = append(block, end)
	if b >= 0 {
		out := append([]string{}, lines[:b]...)
		out = append(out, block...)
		out = append(out, lines[e+1:]...)
		return joinLines(out), nil
	}
	if top {
		out := append([]string{}, block...)
		if len(lines) > 0 {
			out = append(out, "")
		}
		return joinLines(append(out, lines...)), nil
	}
	out := append([]string{}, lines...)
	if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
		out = append(out, "")
	}
	out = append(out, block...)
	return joinLines(out), nil
}

// RemoveBlock deletes a managed block (and one blank line before it).
// It returns src unchanged if the block is absent.
func RemoveBlock(src, comment, id string) (string, error) {
	begin, end := markers(comment, id)
	lines := splitLines(src)
	b, e, err := findBlock(lines, begin, end)
	if err != nil {
		return "", err
	}
	if b < 0 {
		return src, nil
	}
	rest := lines[e+1:]
	if b > 0 && strings.TrimSpace(lines[b-1]) == "" {
		b-- // block was appended: drop the blank line before it
	} else if b == 0 && len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
		rest = rest[1:] // block was prepended: drop the blank line after it
	}
	out := append([]string{}, lines[:b]...)
	out = append(out, rest...)
	return joinLines(out), nil
}

// LuaEndsWithReturn reports whether the last top-level statement of a Lua
// file is a return, after which nothing may follow (so a block appended at
// the end would never run).
func LuaEndsWithReturn(src string) bool {
	lines := strings.Split(src, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimRight(lines[i], " \t")
		if l == "" || strings.HasPrefix(strings.TrimSpace(l), "--") {
			continue
		}
		if l == "}" { // closing a returned table
			for j := i - 1; j >= 0; j-- {
				if lines[j] != "" && lines[j][0] != ' ' && lines[j][0] != '\t' {
					return strings.HasPrefix(lines[j], "return")
				}
			}
			return false
		}
		return l == "return" || strings.HasPrefix(l, "return ")
	}
	return false
}
