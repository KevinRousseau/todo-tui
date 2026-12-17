package main

import (
	"time"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

// escTimeout is how long we wait for more bytes after an ESC before treating
// it as the Esc key.
const escTimeout = 25 * time.Millisecond

// keyReader turns bytes into keys and decides when a lone ESC is the Esc key.
// The time is passed in, so this can be tested without a clock.
type keyReader struct {
	dec      term.Decoder
	deadline time.Time // after this moment waiting bytes are flushed
}

func (r *keyReader) feed(b []byte, now time.Time) []term.Key {
	keys := r.dec.Feed(b)
	if r.dec.Pending() {
		r.deadline = now.Add(escTimeout)
	}
	return keys
}

func (r *keyReader) tick(now time.Time) []term.Key {
	if !r.dec.Pending() || now.Before(r.deadline) {
		return nil
	}
	return r.dec.Flush()
}

// wait returns the time until the next tick is due; ok is false if nothing
// is waiting.
func (r *keyReader) wait(now time.Time) (d time.Duration, ok bool) {
	if !r.dec.Pending() {
		return 0, false
	}
	return max(r.deadline.Sub(now), 0), true
}
