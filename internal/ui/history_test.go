package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

var (
	undo = term.Rune('u')
	redo = term.Ctrl('r')
)

func TestUndoAndRedoOverMixedActions(t *testing.T) {
	s := newState("- [ ] a\n- [ ] b\n", 40, 10)
	steps := [][]term.Key{
		typed(" "),              // toggle a
		append(typed("j"), tab), // indent b under a
		typed("dd"),             // cut b
		append(typed("ox"), enter, term.Rune('y'), esc), // insert session with two items
	}
	states := []string{outline.Format(s.Outline)}
	for _, keys := range steps {
		s, _ = press(s, keys...)
		states = append(states, outline.Format(s.Outline))
	}

	for i := len(states) - 2; i >= 0; i-- {
		var eff []Effect
		s, eff = press(s, undo)
		checkOutline(t, s, states[i])
		if !hasEffect(eff, Write) {
			t.Errorf("undo to step %d gave no Write", i)
		}
	}
	for i := 1; i < len(states); i++ {
		s, _ = press(s, redo)
		checkOutline(t, s, states[i])
	}
}

func TestUndoRestoresCursor(t *testing.T) {
	s, _ := press(newState("- [ ] a\n- [ ] b\n- [ ] c\n", 40, 10), typed("jddu")...)

	checkCursor(t, s, outline.Path{1})
}

func TestUndoKeepsOnlyLast100Steps(t *testing.T) {
	s := newState("- [ ] a\n", 40, 10)
	for range 101 {
		s, _ = press(s, term.Rune(' '))
	}
	for range 101 {
		s, _ = press(s, undo)
	}

	checkOutline(t, s, "- [x] a\n") // the first toggle can no longer be undone
}

func TestNewActionClearsRedo(t *testing.T) {
	s, _ := press(newState("- [ ] a\n- [ ] b\n", 40, 10), term.Rune(' '), undo, term.Rune('j'), term.Rune(' '))

	s, eff := press(s, redo)

	checkOutline(t, s, "- [ ] a\n- [x] b\n")
	if hasEffect(eff, Write) {
		t.Error("redo after a new action gave a Write")
	}
}

func TestNothingToUndo(t *testing.T) {
	tests := []struct {
		name string
		keys []term.Key
	}{
		{"fresh state", nil},
		{"only navigation", typed("jk")},
		{"cancelled new item", []term.Key{term.Rune('o'), esc}},
		{"unchanged insert", []term.Key{term.Rune('i'), esc}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState("- [ ] a\n- [ ] b\n", 40, 10), tt.keys...)

			s, eff := press(s, undo)

			checkOutline(t, s, "- [ ] a\n- [ ] b\n")
			if hasEffect(eff, Write) {
				t.Error("undo without history gave a Write")
			}
		})
	}
}

func TestReloadClearsHistory(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), term.Rune(' '))
	s = s.Reload(outline.Parse("- [x] a\n- [ ] extern\n"))

	s, _ = press(s, undo)

	checkOutline(t, s, "- [x] a\n- [ ] extern\n")
}

func TestUndoAfterConflictInInsertSessionKeepsExternalChange(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), append(typed("A!"), enter)...)
	s, _ = s.ResolveConflict(outline.Parse("- [ ] a\n- [ ] extern\n"))
	s, _ = press(s, append(typed("b"), esc)...)

	s, _ = press(s, undo)

	checkOutline(t, s, "- [ ] a!\n- [ ] extern\n")
}
