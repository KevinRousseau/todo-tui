package ui

import (
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

var ctrlG = term.Ctrl('g')

// statusText renders s and returns the text of the status line.
func statusText(s State) string {
	rows, _ := Render(s)
	var b strings.Builder
	for _, sp := range rows[len(rows)-1] {
		b.WriteString(sp.Text)
	}
	return b.String()
}

func withFile(s State, file string) State {
	s.File = file
	return s
}

func TestCtrlGShowsTheFileBeforeTheHelpHint(t *testing.T) {
	s, eff := press(withFile(newState(sample, 40, 5), "~/todo.md"), ctrlG)

	rows, _ := Render(s)

	if want := "NORMAL" + strings.Repeat(" ", 17) + "{dim:~/todo.md  ? help}|\n"; dump(rows[len(rows)-1:]) != want {
		t.Errorf("status line = %q, want %q", dump(rows[len(rows)-1:]), want)
	}
	if len(eff) != 0 {
		t.Errorf("effects = %v, want none", eff)
	}
}

func TestCtrlGAgainHidesTheFile(t *testing.T) {
	s, _ := press(withFile(newState(sample, 40, 5), "~/todo.md"), ctrlG, ctrlG)

	if got, want := statusText(s), "NORMAL"+strings.Repeat(" ", 28)+"? help"; got != want {
		t.Errorf("status line = %q, want %q", got, want)
	}
}

func TestShownFileStaysInInsertModeAndNextToMessages(t *testing.T) {
	s, _ := press(withFile(newState(sample, 60, 5), "~/todo.md"), ctrlG, term.Rune('A'))

	if got := statusText(s); !strings.HasPrefix(got, "INSERT") || !strings.HasSuffix(got, "~/todo.md  ? help") {
		t.Errorf("status line in insert mode = %q", got)
	}

	s, _ = press(s, esc)
	s.Message = ConflictMessage
	if got := statusText(s); !strings.HasPrefix(got, ConflictMessage) || !strings.HasSuffix(got, "~/todo.md  ? help") {
		t.Errorf("status line with a message = %q", got)
	}
}

func TestHelpStatusLineDoesNotShowTheFile(t *testing.T) {
	s, _ := press(withFile(newState(sample, 40, 12), "~/todo.md"), ctrlG, term.Rune('?'))

	if got := statusText(s); strings.Contains(got, "todo.md") {
		t.Errorf("status line in help = %q, want no file", got)
	}
}

func TestCtrlGWithoutAFileChangesNothing(t *testing.T) {
	s, _ := press(newState(sample, 40, 5), ctrlG)

	if got, want := statusText(s), "NORMAL"+strings.Repeat(" ", 28)+"? help"; got != want {
		t.Errorf("status line = %q, want %q", got, want)
	}
}

func TestNarrowStatusLineDropsTheHelpHintBeforeShorteningTheFile(t *testing.T) {
	tests := []struct {
		name  string
		width int
		file  string
		want  string
	}{
		{"help hint dropped", 20, "~/todo.md", "NORMAL     ~/todo.md"},
		{"file shortened", 30, "~/Documents/lists/todo.md", "NORMAL ~/Documents…sts/todo.md"},
		{"no room left", 6, "~/todo.md", "NORMAL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(withFile(newState(sample, tt.width, 5), tt.file), ctrlG)

			if got := statusText(s); got != tt.want {
				t.Errorf("status line = %q, want %q", got, tt.want)
			}
		})
	}
}
