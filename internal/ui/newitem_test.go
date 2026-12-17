package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestTypingAListWithEnterStopsOnDoubleEnter(t *testing.T) {
	keys := append(typed("oa"), enter)
	keys = append(keys, typed("b")...)
	keys = append(keys, enter, enter)

	s, eff := press(newState("- [ ] x\n", 40, 10), keys...)

	checkOutline(t, s, "- [ ] x\n- [ ] a\n- [ ] b\n")
	checkCursor(t, s, outline.Path{2})
	if s.Mode != Normal || !hasEffect(eff, Write) {
		t.Errorf("mode %v, effects %v; want Normal and Write", s.Mode, eff)
	}
}

func TestNewItemPlacement(t *testing.T) {
	tests := []struct {
		name, in string
		keys     []term.Key
		want     string
	}{
		{"o on item with children makes first child", "- [ ] a\n  - [ ] b\n", append(typed("on"), esc), "- [ ] a\n  - [ ] n\n  - [ ] b\n"},
		{"O makes previous sibling", "- [ ] a\n", append(typed("On"), esc), "- [ ] n\n- [ ] a\n"},
		{"o in empty list makes first item", "", append(typed("on"), esc), "- [ ] n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(tt.in, 40, 10), tt.keys...)
			checkOutline(t, s, tt.want)
		})
	}
}

func TestEscOnEmptyNewItemRemovesItAndReturnsToAnchor(t *testing.T) {
	tests := []struct {
		name    string
		keys    []term.Key
		wantCur outline.Path
	}{
		{"o then Esc", []term.Key{term.Rune('o'), esc}, outline.Path{0}},
		{"O on second item then Esc", []term.Key{term.Rune('j'), term.Rune('O'), esc}, outline.Path{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, eff := press(newState("- [ ] a\n- [ ] b\n", 40, 10), tt.keys...)

			checkOutline(t, s, "- [ ] a\n- [ ] b\n")
			checkCursor(t, s, tt.wantCur)
			if hasEffect(eff, Write) {
				t.Error("Write for an item that was never filled in")
			}
		})
	}
}

func TestNewItemUnderDoneParentLeavesParentDoneWhenCancelled(t *testing.T) {
	s, _ := press(newState("- [x] a\n  - [x] b\n", 40, 10), term.Rune('o'), esc)

	checkOutline(t, s, "- [x] a\n  - [x] b\n")
}

func TestPersistedLeavesOutItemStillBeingTyped(t *testing.T) {
	s, eff := press(newState("- [ ] a\n", 40, 10), term.Rune('A'), term.Rune('b'), enter)

	if !hasEffect(eff, Write) {
		t.Fatal("Enter after a change gave no Write")
	}
	if got := outline.Format(s.Persisted()); got != "- [ ] ab\n" {
		t.Errorf("Persisted = %q, want %q", got, "- [ ] ab\n")
	}
	if got := outline.Format(s.Outline); got != "- [ ] ab\n- [ ] \n" {
		t.Errorf("Outline = %q, want the new item on screen", got)
	}
}

func TestPasteInInsertModeReplacesLineBreaksAndTabs(t *testing.T) {
	paste := term.Key{Kind: term.KeyPaste, Text: "line1\nline2\r\n\tx"}

	s, _ := press(newState("- [ ] \n", 40, 10), term.Rune('A'), paste, esc)

	checkOutline(t, s, "- [ ] line1 line2  x\n")
}

func TestLongLineScrollsHorizontallyInInsertMode(t *testing.T) {
	s, _ := press(newState("- [ ] abcdefghijklmnop\n", 12, 3), term.Rune('A'))

	rows, cur := Render(s)

	checkGolden(t, "insert_scrolled", rows)
	if cur.Col != 11 {
		t.Errorf("cursor col = %d, want 11 (last column)", cur.Col)
	}

	s, _ = press(s, term.Ctrl('a'))
	rows, cur = Render(s)
	checkGolden(t, "insert_scrolled_home", rows)
	if cur.Col != 4 {
		t.Errorf("cursor col after ^A = %d, want 4", cur.Col)
	}
}
