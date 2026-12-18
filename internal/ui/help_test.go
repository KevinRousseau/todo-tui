package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestEveryBindingHasHelp(t *testing.T) {
	groups := []string{groupNav, groupEdit, groupTree, groupInsert, groupOther}
	for _, km := range [][]binding{normalMode, insertMode} {
		for _, b := range km {
			if b.label == "" || b.help == "" || !slices.Contains(groups, b.group) {
				t.Errorf("binding %+v lacks a label, help text or known group", b.keys)
			}
		}
	}
}

func TestHelpWindow(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		file          string
		keys          []term.Key
	}{
		{"help_large", 60, 40, "~/todo.md", typed("?")},
		{"help_small", 40, 12, "~/todo.md", typed("?")},
		{"help_small_scrolled", 40, 12, "~/todo.md", typed("?jjj")},
		{"help_long_path", 40, 12, "~/Library/Mobile Documents/com~apple~CloudDocs/lists/todo.md", typed("?")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newState(sample, tt.width, tt.height)
			s.File = tt.file
			s, _ = press(s, tt.keys...)

			rows, cur := Render(s)

			if len(rows) != tt.height {
				t.Errorf("Render gave %d rows, want %d", len(rows), tt.height)
			}
			if cur.Visible {
				t.Error("terminal cursor visible in help")
			}
			checkGolden(t, tt.name, rows)
		})
	}
}

func TestHelpWithoutFileHasNoFileSection(t *testing.T) {
	s, _ := press(newState(sample, 60, 40), typed("?")...)

	rows, _ := Render(s)

	if got := dump(rows); strings.Contains(got, "File") {
		t.Errorf("help shows a File section without a file:\n%s", got)
	}
}

func TestFitMiddle(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"~/todo.md", 9, "~/todo.md"},
		{"~/todo.md", 20, "~/todo.md"},
		{"~/lists/todo.md", 10, "~/li…do.md"},
		{"~/lists/todo.md", 1, "…"},
		{"~/lists/todo.md", 0, ""},
		{"~/één/todo.md", 8, "~/é…o.md"},
	}
	for _, tt := range tests {
		if got := fitMiddle(tt.text, tt.width); got != tt.want {
			t.Errorf("fitMiddle(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
		}
	}
}

func TestAnyKeyClosesHelpWithoutAction(t *testing.T) {
	s, eff := press(newState(sample, 60, 40), typed("?d")...)

	if s.help {
		t.Error("help still open after d")
	}
	if len(eff) != 0 {
		t.Errorf("effects = %v, want none", eff)
	}
	s, _ = press(s, term.Rune('d'))
	checkOutline(t, s, sample) // the d that closed the window does not count as the first d of dd
}

func TestQuestionMarkInInsertModeIsText(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), append(typed("A?"), esc)...)

	checkOutline(t, s, "- [ ] a?\n")
}
