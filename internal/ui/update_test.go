package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestStructureKeys(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		keys      []term.Key
		want      string
		wantCur   outline.Path
		wantWrite bool
	}{
		{"space toggles item with children", "- [ ] a\n  - [ ] b\n", typed(" "), "- [x] a\n  - [x] b\n", outline.Path{0}, true},
		{"tab indents", "- [ ] a\n- [ ] b\n", append(typed("j"), tab), "- [ ] a\n  - [ ] b\n", outline.Path{0, 0}, true},
		{"> indents", "- [ ] a\n- [ ] b\n", typed("j>"), "- [ ] a\n  - [ ] b\n", outline.Path{0, 0}, true},
		{"tab on first item does nothing", "- [ ] a\n", []term.Key{tab}, "- [ ] a\n", outline.Path{0}, false},
		{"shift-tab outdents", "- [ ] a\n  - [ ] b\n", append(typed("j"), backtab), "- [ ] a\n- [ ] b\n", outline.Path{1}, true},
		{"< outdents", "- [ ] a\n  - [ ] b\n", typed("j<"), "- [ ] a\n- [ ] b\n", outline.Path{1}, true},
		{"J moves down", "- [ ] a\n- [ ] b\n", typed("J"), "- [ ] b\n- [ ] a\n", outline.Path{1}, true},
		{"K moves up", "- [ ] a\n- [ ] b\n", typed("jK"), "- [ ] b\n- [ ] a\n", outline.Path{0}, true},
		{"K on first item does nothing", "- [ ] a\n- [ ] b\n", typed("K"), "- [ ] a\n- [ ] b\n", outline.Path{0}, false},
		{"dd cuts item with children", "- [ ] a\n  - [ ] b\n- [ ] c\n", typed("dd"), "- [ ] c\n", outline.Path{0}, true},
		{"d then another key does nothing", "- [ ] a\n- [ ] b\n", typed("dj"), "- [ ] a\n- [ ] b\n", outline.Path{0}, false},
		{"dd then p pastes below", "- [ ] a\n- [ ] b\n", typed("ddp"), "- [ ] b\n- [ ] a\n", outline.Path{1}, true},
		{"p twice pastes two copies", "- [ ] a\n- [ ] b\n", typed("ddpp"), "- [ ] b\n- [ ] a\n- [ ] a\n", outline.Path{2}, true},
		{"P pastes above", "- [ ] a\n- [ ] b\n", typed("jddP"), "- [ ] b\n- [ ] a\n", outline.Path{0}, true},
		{"p with empty register does nothing", "- [ ] a\n", typed("p"), "- [ ] a\n", outline.Path{0}, false},
		{"space in empty list does nothing", "", typed(" "), "", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, eff := press(newState(tt.in, 40, 10), tt.keys...)

			checkOutline(t, s, tt.want)
			checkCursor(t, s, tt.wantCur)
			if got := hasEffect(eff, Write); got != tt.wantWrite {
				t.Errorf("Write effect = %v, want %v", got, tt.wantWrite)
			}
		})
	}
}
