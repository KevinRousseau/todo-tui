package term

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

func ioctl(fd uintptr, req uint, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(req), uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func getTermios(f *os.File) (syscall.Termios, error) {
	var t syscall.Termios
	err := ioctl(f.Fd(), syscall.TIOCGETA, unsafe.Pointer(&t))
	return t, err
}

func setTermios(f *os.File, t *syscall.Termios) error {
	return ioctl(f.Fd(), syscall.TIOCSETA, unsafe.Pointer(t))
}

// makeRaw returns the settings of cfmakeraw(3): no echo, no line buffering,
// no signals from keys and no output processing.
func makeRaw(t syscall.Termios) syscall.Termios {
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB
	t.Cflag |= syscall.CS8
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	return t
}

// IsTerminal reports whether f is a terminal.
func IsTerminal(f *os.File) bool {
	_, err := getTermios(f)
	return err == nil
}

// enableRaw puts f in raw mode and returns a function that restores the old
// settings. If the ioctl fails, it falls back to stty.
func enableRaw(f *os.File) (restore func() error, err error) {
	orig, err := getTermios(f)
	if errors.Is(err, syscall.ENOTTY) {
		return nil, fmt.Errorf("not a terminal: %w", err)
	}
	if err == nil {
		raw := makeRaw(orig)
		if err = setTermios(f, &raw); err == nil {
			return func() error { return setTermios(f, &orig) }, nil
		}
	}
	return enableRawStty(f, err)
}

func enableRawStty(f *os.File, ioctlErr error) (func() error, error) {
	stty := func(args ...string) (string, error) {
		cmd := exec.Command("stty", args...)
		cmd.Stdin = f
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	saved, err := stty("-g")
	if err != nil {
		return nil, fmt.Errorf("raw mode: ioctl: %v; stty: %w", ioctlErr, err)
	}
	if _, err := stty("raw", "-echo"); err != nil {
		return nil, fmt.Errorf("raw mode via stty: %w", err)
	}
	return func() error {
		_, err := stty(saved)
		return err
	}, nil
}

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

func windowSize(f *os.File) (width, height int, err error) {
	var ws winsize
	if err := ioctl(f.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, fmt.Errorf("window size: %w", err)
	}
	return int(ws.Col), int(ws.Row), nil
}
