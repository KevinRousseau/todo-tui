package ui

import (
	"slices"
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

func TestTabMovesNewItemInInsertMode(t *testing.T) {
	tests := []struct {
		name, in string
		keys     []term.Key
		want     string
		wantCur  outline.Path
	}{
		{"Tab nests it under the item above", "- [ ] a\n",
			slices.Concat(typed("o"), []term.Key{tab}, typed("n"), []term.Key{esc}), "- [ ] a\n  - [ ] n\n", outline.Path{0, 0}},
		{"Shift-Tab moves it out of the group", "- [ ] a\n  - [ ] b\n",
			slices.Concat(typed("jo"), []term.Key{backtab}, typed("n"), []term.Key{esc}), "- [ ] a\n  - [ ] b\n- [ ] n\n", outline.Path{1}},
		{"typed text and cursor stay", "- [ ] a\n",
			slices.Concat(typed("oac"), []term.Key{left, tab}, typed("b"), []term.Key{esc}), "- [ ] a\n  - [ ] abc\n", outline.Path{0, 0}},
		{"Tab without an item above does nothing", "- [ ] a\n  - [ ] b\n",
			slices.Concat(typed("o"), []term.Key{tab}, typed("n"), []term.Key{esc}), "- [ ] a\n  - [ ] n\n  - [ ] b\n", outline.Path{0, 0}},
		{"Shift-Tab at the top level does nothing", "- [ ] a\n",
			slices.Concat(typed("o"), []term.Key{backtab}, typed("n"), []term.Key{esc}), "- [ ] a\n- [ ] n\n", outline.Path{1}},
		{"Enter continues at the new level", "- [ ] a\n",
			slices.Concat(typed("o"), []term.Key{tab}, typed("x"), []term.Key{enter}, typed("y"), []term.Key{esc}), "- [ ] a\n  - [ ] x\n  - [ ] y\n", outline.Path{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, eff := press(newState(tt.in, 40, 10), tt.keys...)

			checkOutline(t, s, tt.want)
			checkCursor(t, s, tt.wantCur)
			if s.Mode != Normal || !hasEffect(eff, Write) {
				t.Errorf("mode %v, effects %v; want Normal and Write", s.Mode, eff)
			}
		})
	}
}

func TestTabOnNewItemWritesNothingUntilItIsSaved(t *testing.T) {
	s, eff := press(newState("- [ ] a\n", 40, 10), slices.Concat(typed("o"), []term.Key{tab}, typed("n"))...)

	if hasEffect(eff, Write) {
		t.Errorf("effects %v, want no Write while the new item is being typed", eff)
	}
	if got := outline.Format(s.Persisted()); got != "- [ ] a\n" {
		t.Errorf("Persisted = %q, want %q", got, "- [ ] a\n")
	}
}

func TestTabOnExistingItemInInsertModeDoesNothing(t *testing.T) {
	s, eff := press(newState("- [ ] a\n- [ ] b\n", 40, 10), slices.Concat(typed("jA"), []term.Key{tab, esc})...)

	checkOutline(t, s, "- [ ] a\n- [ ] b\n")
	if hasEffect(eff, Write) {
		t.Errorf("effects %v, want no Write", eff)
	}
}

func TestEscOnEmptyNewItemAfterTabRestoresList(t *testing.T) {
	tests := []struct {
		name, in string
		keys     []term.Key
		wantCur  outline.Path
	}{
		{"after Tab", "- [ ] a\n- [ ] b\n", slices.Concat(typed("o"), []term.Key{tab, esc}), outline.Path{0}},
		{"after Shift-Tab", "- [ ] a\n  - [ ] b\n- [ ] c\n", slices.Concat(typed("jo"), []term.Key{backtab, esc}), outline.Path{0, 0}},
		{"after Tab below a blank line", "- [ ] a\n\n- [ ] c\n", slices.Concat(typed("jo"), []term.Key{tab, esc}), outline.Path{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, eff := press(newState(tt.in, 40, 10), tt.keys...)

			checkOutline(t, s, tt.in)
			checkCursor(t, s, tt.wantCur)
			if hasEffect(eff, Write) {
				t.Errorf("effects %v, want no Write", eff)
			}
		})
	}
}

func TestUndoRemovesNewItemMovedWithTabInOneStep(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), slices.Concat(typed("o"), []term.Key{tab}, typed("n"), []term.Key{esc}, typed("u"))...)

	checkOutline(t, s, "- [ ] a\n")
	checkCursor(t, s, outline.Path{0})
}
