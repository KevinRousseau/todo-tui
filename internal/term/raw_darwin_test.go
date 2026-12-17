package term

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMakeRawDisablesCanonicalModeEchoAndSignals(t *testing.T) {
	orig := syscall.Termios{
		Iflag: syscall.ICRNL | syscall.IXON | syscall.BRKINT,
		Oflag: syscall.OPOST,
		Lflag: syscall.ICANON | syscall.ECHO | syscall.ISIG | syscall.IEXTEN,
		Cflag: syscall.PARENB,
	}

	raw := makeRaw(orig)

	if raw.Lflag&(syscall.ICANON|syscall.ECHO|syscall.ISIG|syscall.IEXTEN) != 0 {
		t.Errorf("Lflag = %#x, want ICANON, ECHO, ISIG and IEXTEN cleared", raw.Lflag)
	}
	if raw.Iflag&(syscall.ICRNL|syscall.IXON|syscall.BRKINT) != 0 {
		t.Errorf("Iflag = %#x, want ICRNL, IXON and BRKINT cleared", raw.Iflag)
	}
	if raw.Oflag&syscall.OPOST != 0 {
		t.Errorf("Oflag = %#x, want OPOST cleared", raw.Oflag)
	}
	if raw.Cflag&syscall.CS8 != syscall.CS8 || raw.Cflag&syscall.PARENB != 0 {
		t.Errorf("Cflag = %#x, want CS8 set and PARENB cleared", raw.Cflag)
	}
	if raw.Cc[syscall.VMIN] != 1 || raw.Cc[syscall.VTIME] != 0 {
		t.Errorf("VMIN, VTIME = %d, %d, want 1, 0", raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME])
	}
}

func TestOpenFailsForRegularFile(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "not-a-tty"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if IsTerminal(f) {
		t.Error("IsTerminal(regular file) = true, want false")
	}
	if _, err := Open(f, f); err == nil {
		t.Error("Open(regular file) succeeded, want error")
	}
}
