//go:build linux

package tui

import "testing"

func TestBoxLinesAreAllTheSameWidth(t *testing.T) {
	for _, title := range []string{"", "Menu", "A very long title that must be truncated to fit the box width ok"} {
		lines := box(title, []string{"x", paint(mocha.Red, "colored"), "界界"}, 30, mocha.Lavender)
		for i, l := range lines {
			if w := visibleWidth(l); w != 30 {
				t.Errorf("title %q line %d has width %d, want 30", title, i, w)
			}
		}
	}
}

func TestPadAndTruncateIgnoreANSI(t *testing.T) {
	s := paint(mocha.Red, "hello")
	if visibleWidth(s) != 5 {
		t.Fatalf("visibleWidth = %d", visibleWidth(s))
	}
	if got := visibleWidth(pad(s, 9)); got != 9 {
		t.Fatalf("pad -> %d", got)
	}
	if got := visibleWidth(truncate(s, 3)); got != 3 {
		t.Fatalf("truncate -> %d", got)
	}
}

func TestParseInput(t *testing.T) {
	evs := parseInput([]byte("\x1b[A\x1b[<0;12;5M\x1b[<64;3;4Mq\r\x1b"))
	want := []Event{
		KeyEvent{Key: KeyUp},
		MouseEvent{X: 11, Y: 4},
		MouseEvent{X: 2, Y: 3, Wheel: -1},
		KeyEvent{Key: KeyRune, Rune: 'q'},
		KeyEvent{Key: KeyEnter},
		KeyEvent{Key: KeyEsc},
	}
	if len(evs) != len(want) {
		t.Fatalf("got %d events %v", len(evs), evs)
	}
	for i := range want {
		if evs[i] != want[i] {
			t.Errorf("event %d = %#v, want %#v", i, evs[i], want[i])
		}
	}
	// Mouse release and motion must not produce clicks.
	if evs := parseInput([]byte("\x1b[<0;1;1m\x1b[<32;1;1M")); len(evs) != 0 {
		t.Fatalf("release/motion produced events: %v", evs)
	}
}
