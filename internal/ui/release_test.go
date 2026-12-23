package ui

import (
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

func withRelease(s State, release string) State {
	s.Release = release
	return s
}

func TestStatusLineShowsANewerReleaseBeforeTheHelpHint(t *testing.T) {
	s := withRelease(newState(sample, 40, 5), "v0.2.0")

	rows, _ := Render(s)

	if want := "NORMAL" + strings.Repeat(" ", 10) + "{dim:v0.2.0 available  ? help}|\n"; dump(rows[len(rows)-1:]) != want {
		t.Errorf("status line = %q, want %q", dump(rows[len(rows)-1:]), want)
	}
}

func TestShownFileComesBeforeTheNewerRelease(t *testing.T) {
	s, _ := press(withRelease(withFile(newState(sample, 50, 5), "~/todo.md"), "v0.2.0"), ctrlG)

	if got := statusText(s); !strings.HasSuffix(got, "~/todo.md  v0.2.0 available  ? help") {
		t.Errorf("status line = %q", got)
	}
}

func TestNarrowStatusLineDropsTheHelpHintThenTheRelease(t *testing.T) {
	tests := []struct {
		name     string
		width    int
		showFile bool
		want     string
	}{
		{"help hint dropped", 24, false, "NORMAL  v0.2.0 available"},
		{"release dropped", 22, false, "NORMAL"},
		{"file keeps the help hint dropped", 34, true, "NORMAL ~/todo.md  v0.2.0 available"},
		{"file keeps the release dropped", 20, true, "NORMAL     ~/todo.md"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := withRelease(withFile(newState(sample, tt.width, 5), "~/todo.md"), "v0.2.0")
			if tt.showFile {
				s, _ = press(s, ctrlG)
			}

			if got := strings.TrimRight(statusText(s), " "); got != tt.want {
				t.Errorf("status line = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHelpStatusLineDoesNotShowTheRelease(t *testing.T) {
	s, _ := press(withRelease(newState(sample, 40, 12), "v0.2.0"), term.Rune('?'))

	if got := statusText(s); strings.Contains(got, "v0.2.0") {
		t.Errorf("status line in help = %q, want no release", got)
	}
}
