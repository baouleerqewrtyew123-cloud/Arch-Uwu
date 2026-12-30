//go:build linux

package tui

import (
	"os"
	"syscall"
	"unsafe"
)

// terminal puts the tty into raw mode using only the standard library.
type terminal struct {
	fd   int
	orig syscall.Termios
}

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

func makeRaw(f *os.File) (*terminal, error) {
	t := &terminal{fd: int(f.Fd())}
	if err := ioctl(t.fd, syscall.TCGETS, unsafe.Pointer(&t.orig)); err != nil {
		return nil, err
	}
	raw := t.orig
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(t.fd, syscall.TCSETS, unsafe.Pointer(&raw)); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *terminal) restore() {
	_ = ioctl(t.fd, syscall.TCSETS, unsafe.Pointer(&t.orig))
}

type winsize struct{ Row, Col, X, Y uint16 }

func termSize(f *os.File) (w, h int) {
	var ws winsize
	if err := ioctl(int(f.Fd()), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil || ws.Col == 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}

// isTTY reports whether f is a terminal.
func isTTY(f *os.File) bool {
	var t syscall.Termios
	return ioctl(int(f.Fd()), syscall.TCGETS, unsafe.Pointer(&t)) == nil
}
