package ui

import "testing"

func TestLineEdit(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		pos     int
		op      func(e *lineEdit)
		want    string
		wantPos int
	}{
		{"insert in the middle", "ac", 1, func(e *lineEdit) { e.insert("b") }, "abc", 2},
		{"insert accented text", "", 0, func(e *lineEdit) { e.insert("café") }, "café", 4},
		{"left", "abc", 2, (*lineEdit).left, "abc", 1},
		{"left at start stays", "abc", 0, (*lineEdit).left, "abc", 0},
		{"right", "abc", 1, (*lineEdit).right, "abc", 2},
		{"right at end stays", "abc", 3, (*lineEdit).right, "abc", 3},
		{"backspace removes rune before cursor", "café", 4, (*lineEdit).backspace, "caf", 3},
		{"backspace at start does nothing", "abc", 0, (*lineEdit).backspace, "abc", 0},
		{"delete word removes last word", "ask Jan", 7, (*lineEdit).deleteWord, "ask ", 4},
		{"delete word skips spaces first", "ask Jan  ", 9, (*lineEdit).deleteWord, "ask ", 4},
		{"delete word in the middle", "café bar baz", 8, (*lineEdit).deleteWord, "café  baz", 5},
		{"delete word at start does nothing", "abc", 0, (*lineEdit).deleteWord, "abc", 0},
		{"home", "abc", 2, (*lineEdit).home, "abc", 0},
		{"end", "abc", 1, (*lineEdit).end, "abc", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := lineEdit{text: []rune(tt.text), pos: tt.pos}

			tt.op(&e)

			if e.String() != tt.want || e.pos != tt.wantPos {
				t.Errorf("got %q at %d, want %q at %d", e.String(), e.pos, tt.want, tt.wantPos)
			}
		})
	}
}
