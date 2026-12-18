package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestBlankLineKeys(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		keys    string
		want    string
		wantCur outline.Path
	}{
		{"b adds a blank line below", "- [ ] a\n- [ ] b\n", "b", "- [ ] a\n\n- [ ] b\n", outline.Path{1}},
		{"B adds a blank line above", "- [ ] a\n- [ ] b\n", "jB", "- [ ] a\n\n- [ ] b\n", outline.Path{1}},
		{"b on item with children goes directly below it", "- [ ] a\n  - [ ] b\n", "b", "- [ ] a\n\n  - [ ] b\n", outline.Path{0, 0}},
		{"b in empty list", "", "b", "\n", outline.Path{0}},
		{"several blank lines", "- [ ] a\n", "bb", "- [ ] a\n\n\n", outline.Path{2}},
		{"o on a blank line adds an item below it", "- [ ] a\n", "bon\x1b", "- [ ] a\n\n- [ ] n\n", outline.Path{2}},
		{"dd removes a blank line", "- [ ] a\n\n- [ ] b\n", "jdd", "- [ ] a\n- [ ] b\n", outline.Path{1}},
		{"J moves a blank line", "- [ ] a\n\n- [ ] b\n", "jJ", "- [ ] a\n- [ ] b\n\n", outline.Path{2}},
		{"undo removes it again", "- [ ] a\n", "bu", "- [ ] a\n", outline.Path{0}},
		{"b after a group belongs to the item below", "- [ ] a\n  - [ ] b\n", "jb", "- [ ] a\n  - [ ] b\n\n", outline.Path{1}},
		{"o below a blank line after a group starts at the top level", "- [ ] a\n  - [ ] b\n", "jbon\x1b", "- [ ] a\n  - [ ] b\n\n- [ ] n\n", outline.Path{2}},
		{"o below a blank line inside a group stays in it", "- [ ] a\n  - [ ] b\n  - [ ] c\n", "jbon\x1b", "- [ ] a\n  - [ ] b\n\n  - [ ] n\n  - [ ] c\n", outline.Path{0, 2}},
		{"o below a blank line before a deeper group's end", "- [ ] a\n  - [ ] b\n    - [ ] c\n  - [ ] d\n", "jjbon\x1b", "- [ ] a\n  - [ ] b\n    - [ ] c\n\n  - [ ] n\n  - [ ] d\n", outline.Path{0, 2}},
		{"dd on the last child leaves the blank line at the top level", "- [ ] a\n  - [ ] b\n\n  - [ ] c\n", "jjjddon\x1b", "- [ ] a\n  - [ ] b\n\n- [ ] n\n", outline.Path{2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var keys []term.Key
			for _, r := range tt.keys {
				if r == '\x1b' {
					keys = append(keys, esc)
					continue
				}
				keys = append(keys, term.Rune(r))
			}
			s, eff := press(newState(tt.in, 40, 10), keys...)

			checkOutline(t, s, tt.want)
			checkCursor(t, s, tt.wantCur)
			if !hasEffect(eff, Write) {
				t.Errorf("effects %v, want Write", eff)
			}
		})
	}
}

func TestBlankLineIgnoresTextKeys(t *testing.T) {
	for _, k := range []string{" ", "i", "A", ">"} {
		s, eff := press(newState("- [ ] a\n\n- [ ] b\n", 40, 10), term.Rune('j'), term.Rune([]rune(k)[0]))

		checkOutline(t, s, "- [ ] a\n\n- [ ] b\n")
		if s.Mode != Normal || hasEffect(eff, Write) {
			t.Errorf("key %q: mode %v, effects %v; want Normal and no Write", k, s.Mode, eff)
		}
	}
}

func TestRenderBlankLine(t *testing.T) {
	s := newState("- [ ] a\n\n- [ ] b\n", 20, 5)

	rows, _ := Render(s)
	checkGolden(t, "blank", rows)

	s, _ = press(s, term.Rune('j'))
	rows, _ = Render(s)
	checkGolden(t, "blank_cursor", rows)
}

func TestReloadKeepsCursorOnBlankLineOnlyAtSamePath(t *testing.T) {
	tests := []struct {
		name    string
		after   string
		wantCur outline.Path
	}{
		{"same path", "- [ ] a\n\n- [ ] b\n- [ ] c\n", outline.Path{1}},
		{"no blank line there: same row", "\n- [ ] a\n- [ ] b\n", outline.Path{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState("- [ ] a\n\n- [ ] b\n", 40, 10), term.Rune('j'))

			s = s.Reload(outline.Parse(tt.after))

			checkCursor(t, s, tt.wantCur)
		})
	}
}

func TestResolveConflictNeverWritesTextIntoBlankLine(t *testing.T) {
	// The empty item is edited while on disk it became a blank line: the text
	// must not disappear into the blank line.
	s, _ := press(newState("- [ ] a\n- [ ] \n", 40, 10), append(typed("jAx"), esc)...)

	s, _ = s.ResolveConflict(outline.Parse("- [ ] a\n\n"))

	checkOutline(t, s, "- [ ] a\n\n- [ ] x\n")
}

func TestResolveConflictNewItemBelowBlankAnchor(t *testing.T) {
	s, _ := press(newState("- [ ] a\n\n- [ ] b\n", 40, 10), append(typed("jonew"), esc)...)

	s, _ = s.ResolveConflict(outline.Parse("- [ ] a\n\n- [ ] b\n- [ ] external\n"))

	checkOutline(t, s, "- [ ] a\n\n- [ ] new\n- [ ] b\n- [ ] external\n")
}

func TestResolveConflictNewItemBelowBlankLineAfterGroup(t *testing.T) {
	s, _ := press(newState("- [ ] a\n  - [ ] b\n", 40, 10), append(typed("jbonew"), esc)...)

	s, _ = s.ResolveConflict(outline.Parse("- [ ] a\n  - [ ] b\n\n- [ ] external\n"))

	checkOutline(t, s, "- [ ] a\n  - [ ] b\n\n- [ ] new\n- [ ] external\n")
}
