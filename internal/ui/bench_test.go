package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

func bigState() State {
	var b strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&b, "%s- [ ] item %d with some text\n", strings.Repeat("  ", i%3), i)
	}
	s := New(outline.Parse(b.String()), 120, 50)
	for range 500 { // cursor halfway
		s, _ = Update(s, term.Rune('j'))
	}
	return s
}

func BenchmarkRender1000(b *testing.B) {
	s := bigState()
	for b.Loop() {
		Render(s)
	}
}

func BenchmarkUpdate1000Navigate(b *testing.B) {
	s := bigState()
	for b.Loop() {
		s, _ = Update(s, term.Rune('j'))
		s, _ = Update(s, term.Rune('k'))
	}
}

// Toggling also records an undo snapshot (a copy of the whole list).
func BenchmarkUpdate1000Toggle(b *testing.B) {
	s := bigState()
	for b.Loop() {
		s, _ = Update(s, term.Rune(' '))
	}
}

// One keystroke in the search prompt: type a character and delete it again.
func BenchmarkUpdate1000SearchKey(b *testing.B) {
	s := bigState()
	for _, k := range typed("/item 99") {
		s, _ = Update(s, k)
	}
	for b.Loop() {
		s, _ = Update(s, term.Rune('9'))
		s, _ = Update(s, term.Key{Kind: term.KeyBackspace})
	}
}

func BenchmarkRender1000Search(b *testing.B) {
	s := bigState()
	for _, k := range typed("/item") {
		s, _ = Update(s, k)
	}
	for b.Loop() {
		Render(s)
	}
}

func BenchmarkUpdate1000SearchNext(b *testing.B) {
	s := bigState()
	for _, k := range append(typed("/item 9"), term.Key{Kind: term.KeyEnter}) {
		s, _ = Update(s, k)
	}
	for b.Loop() {
		s, _ = Update(s, term.Rune('n'))
	}
}
