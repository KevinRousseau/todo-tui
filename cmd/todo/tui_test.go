package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/store"
	"github.com/KevinRousseau/todo-tui/internal/term"
	"github.com/KevinRousseau/todo-tui/internal/ui"
)

// newTestApp returns an app without a terminal on a temporary file.
func newTestApp(t *testing.T, content string) (*app, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	st := store.New(path)
	o, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	return &app{store: st, state: ui.New(o, 40, 10)}, path
}

func (a *app) pressKey(k term.Key) bool {
	var eff []ui.Effect
	a.state, eff = ui.Update(a.state, k)
	return a.apply(eff)
}

func fileContent(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestActionIsWrittenToFile(t *testing.T) {
	a, path := newTestApp(t, "- [ ] a\n")

	a.pressKey(term.Rune(' '))

	if got := fileContent(t, path); got != "- [x] a\n" {
		t.Errorf("file = %q, want %q", got, "- [x] a\n")
	}
}

func TestConflictCancelsActionReloadsAndShowsMessage(t *testing.T) {
	a, path := newTestApp(t, "- [ ] a\n")
	external := "- [ ] a\n- [ ] external\n"
	if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
		t.Fatal(err)
	}

	a.pressKey(term.Rune(' '))

	if got := fileContent(t, path); got != external {
		t.Errorf("file = %q, want external content %q", got, external)
	}
	if got := outline.Format(a.state.Outline); got != external {
		t.Errorf("state = %q, want reloaded %q", got, external)
	}
	if !strings.Contains(a.state.Message, "changed externally") {
		t.Errorf("message = %q, want conflict message", a.state.Message)
	}
}

func TestQuitEffectStopsApp(t *testing.T) {
	a, _ := newTestApp(t, "- [ ] a\n")

	if !a.pressKey(term.Rune('q')) {
		t.Error("q did not stop the app")
	}
}

func TestExternalChangeWhileTypingIsLoadedAfterEsc(t *testing.T) {
	a, path := newTestApp(t, "- [ ] a\n")
	a.pressKey(term.Rune('A'))
	a.pressKey(term.Rune('!'))
	if err := os.WriteFile(path, []byte("- [ ] a\n- [ ] external\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a.fileChanged()
	if got := outline.Format(a.state.Outline); got != "- [ ] a\n" || a.state.Mode != ui.Insert {
		t.Fatalf("typing was interrupted: mode %v, outline %q", a.state.Mode, got)
	}
	a.pressKey(term.Key{Kind: term.KeyEsc})

	if got := fileContent(t, path); got != "- [ ] a!\n- [ ] external\n" {
		t.Errorf("file = %q, want both changes", got)
	}
}

func TestExternalChangeWhileSearchingIsLoadedAfterThePrompt(t *testing.T) {
	a, path := newTestApp(t, "- [ ] a\n- [ ] b\n")
	a.pressKey(term.Rune('/'))
	a.pressKey(term.Rune('b'))
	external := "- [ ] a\n- [ ] b\n- [ ] external\n"
	if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
		t.Fatal(err)
	}

	a.fileChanged()
	if got := outline.Format(a.state.Outline); got != "- [ ] a\n- [ ] b\n" || a.state.Mode != ui.Search {
		t.Fatalf("search was interrupted: mode %v, outline %q", a.state.Mode, got)
	}
	a.pressKey(term.Key{Kind: term.KeyEnter})

	if got := outline.Format(a.state.Outline); got != external {
		t.Errorf("state = %q, want reloaded %q", got, external)
	}
	if got := a.state.Outline.At(a.state.Cursor).Text; got != "b" {
		t.Errorf("cursor on %q, want the match b", got)
	}
}

func TestTypedTextIsNeverLostOnConflict(t *testing.T) {
	a, path := newTestApp(t, "- [ ] a\n")
	a.pressKey(term.Rune('A'))
	a.pressKey(term.Rune('!'))
	if err := os.WriteFile(path, []byte("- [ ] A\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a.pressKey(term.Key{Kind: term.KeyEsc})

	if got := fileContent(t, path); got != "- [ ] A\n- [ ] a!\n" {
		t.Errorf("file = %q, want external change plus typed text at the bottom", got)
	}
}

func TestDisplayPathShortensTheHomeDirectory(t *testing.T) {
	t.Setenv("HOME", "/Users/someone")
	tests := []struct{ path, want string }{
		{"/Users/someone/todo.md", "~/todo.md"},
		{"/Users/someone/Documents/todo.md", "~/Documents/todo.md"},
		{"/Users/someoneelse/todo.md", "/Users/someoneelse/todo.md"},
		{"/tmp/todo.md", "/tmp/todo.md"},
	}
	for _, tt := range tests {
		if got := displayPath(tt.path); got != tt.want {
			t.Errorf("displayPath(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}
