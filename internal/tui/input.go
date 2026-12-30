//go:build linux

package tui

import (
	"os"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Key identifies a non-printable key.
type Key int

const (
	KeyRune Key = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
	KeyEsc
	KeyTab
	KeyBackspace
	KeyHome
	KeyEnd
	KeyPgUp
	KeyPgDn
	KeyCtrlC
)

// Event is anything the main loop reacts to.
type Event interface{}

// KeyEvent is a key press.
type KeyEvent struct {
	Key  Key
	Rune rune // set when Key == KeyRune
}

// MouseEvent is a left click or a wheel step. X and Y are 0-based.
type MouseEvent struct {
	X, Y  int
	Wheel int // -1 up, +1 down, 0 for a click
}

type (
	resizeEvent   struct{}
	tickEvent     struct{}
	progressEvent struct {
		frac float64
		msg  string
	}
	doneEvent struct{ fn func(*App) }
)

// readInput pumps parsed events from f into out until f fails.
// inputPaused stops readInput from consuming the terminal while a child
// process (sudo asking for the password) owns it.
var inputPaused atomic.Bool

// readInput turns terminal bytes into events. It waits with select(2) in
// 50 ms slices instead of a blocking read, so it can be paused and never
// steals keystrokes from sudo's password prompt.
func readInput(f *os.File, out chan<- Event) {
	fd := int(f.Fd())
	const bits = 8 * int(unsafe.Sizeof(syscall.FdSet{}.Bits[0]))
	buf := make([]byte, 256)
	for {
		if inputPaused.Load() {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		var set syscall.FdSet
		set.Bits[fd/bits] |= 1 << (uint(fd) % uint(bits))
		tv := syscall.Timeval{Usec: 50000}
		n, err := syscall.Select(fd+1, &set, nil, nil, &tv)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return
		}
		if n == 0 || inputPaused.Load() {
			continue
		}
		m, err := f.Read(buf)
		if err != nil {
			return
		}
		for _, ev := range parseInput(buf[:m]) {
			out <- ev
		}
	}
}

// parseInput turns raw terminal bytes into events.
func parseInput(b []byte) []Event {
	var evs []Event
	for len(b) > 0 {
		c := b[0]
		switch {
		case c == 0x1b:
			if len(b) == 1 {
				evs = append(evs, KeyEvent{Key: KeyEsc})
				b = b[1:]
				continue
			}
			if b[1] != '[' && b[1] != 'O' {
				evs = append(evs, KeyEvent{Key: KeyEsc})
				b = b[1:]
				continue
			}
			// CSI / SS3: find the final byte.
			i := 2
			for i < len(b) && !(b[i] >= 0x40 && b[i] <= 0x7e) {
				i++
			}
			if i >= len(b) {
				return evs // incomplete sequence, drop it
			}
			if ev := parseCSI(b[1], b[2:i], b[i]); ev != nil {
				evs = append(evs, ev)
			}
			b = b[i+1:]
		case c == 3:
			evs = append(evs, KeyEvent{Key: KeyCtrlC})
			b = b[1:]
		case c == '\r' || c == '\n':
			evs = append(evs, KeyEvent{Key: KeyEnter})
			b = b[1:]
		case c == '\t':
			evs = append(evs, KeyEvent{Key: KeyTab})
			b = b[1:]
		case c == 0x7f || c == 0x08:
			evs = append(evs, KeyEvent{Key: KeyBackspace})
			b = b[1:]
		case c < 0x20:
			b = b[1:]
		default:
			r, size := decodeRune(b)
			evs = append(evs, KeyEvent{Key: KeyRune, Rune: r})
			b = b[size:]
		}
	}
	return evs
}

func decodeRune(b []byte) (rune, int) {
	for _, r := range string(b) {
		n := len(string(r))
		if r == 0xFFFD && n == 3 {
			return rune(b[0]), 1 // invalid byte
		}
		return r, n
	}
	return 0, 1
}

func parseCSI(intro byte, params []byte, final byte) Event {
	if intro == '[' && len(params) > 0 && params[0] == '<' && (final == 'M' || final == 'm') {
		return parseMouse(params[1:], final)
	}
	switch final {
	case 'A':
		return KeyEvent{Key: KeyUp}
	case 'B':
		return KeyEvent{Key: KeyDown}
	case 'C':
		return KeyEvent{Key: KeyRight}
	case 'D':
		return KeyEvent{Key: KeyLeft}
	case 'H':
		return KeyEvent{Key: KeyHome}
	case 'F':
		return KeyEvent{Key: KeyEnd}
	case '~':
		switch string(params) {
		case "1", "7":
			return KeyEvent{Key: KeyHome}
		case "4", "8":
			return KeyEvent{Key: KeyEnd}
		case "5":
			return KeyEvent{Key: KeyPgUp}
		case "6":
			return KeyEvent{Key: KeyPgDn}
		}
	}
	return nil
}

// parseMouse decodes an SGR mouse report: "btn;x;y" + 'M' (press) / 'm' (release).
func parseMouse(p []byte, final byte) Event {
	var nums [3]int
	idx := 0
	for _, c := range p {
		switch {
		case c >= '0' && c <= '9':
			nums[idx] = nums[idx]*10 + int(c-'0')
		case c == ';':
			if idx++; idx > 2 {
				return nil
			}
		default:
			return nil
		}
	}
	btn, x, y := nums[0], nums[1]-1, nums[2]-1
	switch {
	case btn&64 != 0 && final == 'M': // wheel
		if btn&3 == 0 {
			return MouseEvent{X: x, Y: y, Wheel: -1}
		}
		if btn&3 == 1 {
			return MouseEvent{X: x, Y: y, Wheel: 1}
		}
	case btn&3 == 0 && btn&32 == 0 && final == 'M': // left press, not motion
		return MouseEvent{X: x, Y: y}
	}
	return nil
}
