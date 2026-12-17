package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

var t0 = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

func TestLoneEscapeBecomesEscOnlyAfterTimeout(t *testing.T) {
	var r keyReader

	if keys := r.feed([]byte("\x1b"), t0); len(keys) != 0 {
		t.Fatalf("feed(ESC) = %v, want nothing yet", keys)
	}
	if keys := r.tick(t0.Add(escTimeout - time.Millisecond)); len(keys) != 0 {
		t.Errorf("tick before timeout = %v, want nothing", keys)
	}
	if got, want := r.tick(t0.Add(escTimeout)), []term.Key{{Kind: term.KeyEsc}}; !reflect.DeepEqual(got, want) {
		t.Errorf("tick at timeout = %v, want %v", got, want)
	}
}

func TestEscapeSequenceArrivingBeforeTimeoutIsOneKey(t *testing.T) {
	var r keyReader

	r.feed([]byte("\x1b"), t0)
	got := r.feed([]byte("[Z"), t0.Add(5*time.Millisecond))

	if want := []term.Key{{Kind: term.KeyBacktab}}; !reflect.DeepEqual(got, want) {
		t.Errorf("feed = %v, want %v", got, want)
	}
	if keys := r.tick(t0.Add(time.Second)); len(keys) != 0 {
		t.Errorf("tick after completed sequence = %v, want nothing", keys)
	}
}

func TestWaitReportsTimeUntilEscTimeout(t *testing.T) {
	var r keyReader

	if _, ok := r.wait(t0); ok {
		t.Error("wait without pending bytes reports a deadline")
	}
	r.feed([]byte("\x1b"), t0)
	if d, ok := r.wait(t0.Add(10 * time.Millisecond)); !ok || d != escTimeout-10*time.Millisecond {
		t.Errorf("wait = %v, %v; want %v, true", d, ok, escTimeout-10*time.Millisecond)
	}
}
