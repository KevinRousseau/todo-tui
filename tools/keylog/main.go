// Command keylog prints the raw bytes of each key press, to help when working
// on the key decoder. q stops, p panics to test that the terminal is
// restored.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

func main() {
	t, err := term.Open(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "keylog:", err)
		os.Exit(1)
	}
	defer t.Close()
	defer func() {
		if r := recover(); r != nil {
			t.Close()
			panic(r)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-sig
		t.Close()
		os.Exit(1)
	}()

	fmt.Fprint(t, "\x1b[?2004h")
	defer fmt.Fprint(t, "\x1b[?2004l")
	fmt.Fprint(t, "keylog: press keys, q = stop, p = panic\r\n")

	buf := make([]byte, 256)
	for {
		n, err := t.Read(buf)
		if err != nil {
			return
		}
		fmt.Fprintf(t, "%q  % x\r\n", buf[:n], buf[:n])
		switch string(buf[:n]) {
		case "q":
			return
		case "p":
			panic("keylog: forced panic")
		}
	}
}
