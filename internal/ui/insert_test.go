package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestInsertAtStartWithI(t *testing.T) {
	s, eff := press(newState("- [ ] world\n", 40, 10), append(typed("ihello "), esc)...)

	checkOutline(t, s, "- [ ] hello world\n")
	if s.Mode != Normal || !hasEffect(eff, Write) {
		t.Errorf("mode %v, effects %v; want Normal and Write", s.Mode, eff)
	}
}

func TestAppendAtEndWithA(t *testing.T) {
	s, _ := press(newState("- [ ] ask\n", 40, 10), append(typed("A Jan"), esc)...)

	checkOutline(t, s, "- [ ] ask Jan\n")
}

func TestInsertModeShowsInStatusAndCursor(t *testing.T) {
	s, _ := press(newState("- [ ] a\n  - [ ] bc\n", 40, 5), typed("jAx")...)

	rows, cur := Render(s)

	checkGolden(t, "insert_mode", rows)
	want := term.Cursor{Visible: true, Row: 1, Col: 9}
	if cur != want {
		t.Errorf("cursor = %+v, want %+v", cur, want)
	}
}

func TestOutlineUnchangedUntilEsc(t *testing.T) {
	s, eff := press(newState("- [ ] a\n", 40, 10), typed("Abc")...)

	checkOutline(t, s, "- [ ] a\n")
	if hasEffect(eff, Write) {
		t.Error("Write before Esc")
	}
}

func TestEmptiedExistingItemStays(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), typed("A")[0], backspace, esc)

	checkOutline(t, s, "- [ ] \n")
}

func TestUnchangedTextIsNotWritten(t *testing.T) {
	_, eff := press(newState("- [ ] a\n", 40, 10), term.Rune('i'), esc)

	if hasEffect(eff, Write) {
		t.Error("Write without change")
	}
}

func TestEditingKeysInInsertMode(t *testing.T) {
	keys := append(typed("Aask Jan"), term.Key{Kind: term.KeyAltBackspace})
	keys = append(keys, typed("Piet")...)
	keys = append(keys, term.Ctrl('a'), right, right, right, term.Rune('!'), term.Ctrl('e'), left, backspace)
	keys = append(keys, term.Ctrl('w'))
	keys = append(keys, typed("Kees")...)
	keys = append(keys, esc)

	s, _ := press(newState("- [ ] \n", 40, 10), keys...)

	checkOutline(t, s, "- [ ] ask! Keest\n")
}

func TestCtrlCInInsertModeSavesAndQuits(t *testing.T) {
	s, eff := press(newState("- [ ] a\n", 40, 10), term.Rune('A'), term.Rune('b'), term.Ctrl('c'))

	checkOutline(t, s, "- [ ] ab\n")
	if len(eff) != 2 || eff[0] != Write || eff[1] != Quit {
		t.Errorf("effects = %v, want [Write Quit]", eff)
	}
}

func TestInsertInEmptyListDoesNothing(t *testing.T) {
	s, _ := press(newState("", 40, 10), typed("ix")...)

	if s.Mode != Normal {
		t.Errorf("mode = %v, want Normal", s.Mode)
	}
}
