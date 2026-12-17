// Package term manages the terminal: raw mode, the alternate screen,
// bracketed paste and the window size.
package term

import (
	"os"
	"sync"
)

const (
	// alternate screen on, hide cursor, bracketed paste on
	enterFullscreen = "\x1b[?1049h\x1b[?25l\x1b[?2004h"
	// reverse order: paste off, show cursor, back to the main screen
	exitFullscreen = "\x1b[?2004l\x1b[?25h\x1b[?1049l"
)

// Terminal is a terminal in raw mode. Close restores everything and may be
// called more than once, also from a recover or signal handler.
type Terminal struct {
	in, out    *os.File
	restore    func() error
	fullscreen bool
	closeOnce  sync.Once
	closeErr   error
}

// Open puts in into raw mode. Output goes to out.
func Open(in, out *os.File) (*Terminal, error) {
	restore, err := enableRaw(in)
	if err != nil {
		return nil, err
	}
	return &Terminal{in: in, out: out, restore: restore}, nil
}

// Fullscreen switches to the alternate screen, enables bracketed paste and
// hides the cursor. Close undoes this.
func (t *Terminal) Fullscreen() error {
	t.fullscreen = true
	_, err := t.out.WriteString(enterFullscreen)
	return err
}

// Size returns the width and height of the terminal in columns and rows.
func (t *Terminal) Size() (width, height int, err error) {
	return windowSize(t.out)
}

// Read reads raw bytes from the terminal.
func (t *Terminal) Read(p []byte) (int, error) { return t.in.Read(p) }

// Write writes raw bytes to the terminal.
func (t *Terminal) Write(p []byte) (int, error) { return t.out.Write(p) }

// Close restores the terminal to its state before Open.
func (t *Terminal) Close() error {
	t.closeOnce.Do(func() {
		if t.fullscreen {
			t.out.WriteString(exitFullscreen)
		}
		t.closeErr = t.restore()
	})
	return t.closeErr
}
