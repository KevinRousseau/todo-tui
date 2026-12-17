package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

const sample = "- [ ] groceries\n  - [ ] milk\n  - [x] bread\n- [x] call mom\n- [ ] project\n"

func TestNewPutsCursorOnFirstItem(t *testing.T) {
	checkCursor(t, newState(sample, 40, 10), outline.Path{0})
	checkCursor(t, newState("", 40, 10), nil)
}

func TestNavigationFollowsVisibleLines(t *testing.T) {
	tests := []struct {
		name string
		keys []term.Key
		want outline.Path
	}{
		{"j goes into children", typed("j"), outline.Path{0, 0}},
		{"down arrow", []term.Key{down, down}, outline.Path{0, 1}},
		{"k goes back", typed("jjjk"), outline.Path{0, 1}},
		{"up arrow", []term.Key{down, up}, outline.Path{0}},
		{"j stops at last line", typed("jjjjjjjj"), outline.Path{2}},
		{"k stops at first line", typed("kk"), outline.Path{0}},
		{"G goes to last line", typed("G"), outline.Path{2}},
		{"g goes to first line", typed("Gg"), outline.Path{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(sample, 40, 10), tt.keys...)
			checkCursor(t, s, tt.want)
		})
	}
}

func TestNavigationInEmptyListDoesNothing(t *testing.T) {
	s, _ := press(newState("", 40, 10), typed("jkgG")...)
	checkCursor(t, s, nil)
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []term.Key{term.Rune('q'), term.Ctrl('c')} {
		_, eff := press(newState(sample, 40, 10), k)
		if !hasEffect(eff, Quit) {
			t.Errorf("key %v: effects %v, want Quit", k, eff)
		}
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		name          string
		md            string
		width, height int
		keys          []term.Key
	}{
		{"empty", "", 50, 4, nil},
		{"nested", sample, 30, 7, typed("jj")},
		{"narrow", "- [ ] a line that is far too long to fit\n  - [x] this child is too long as well\n", 20, 3, nil},
		{"scrolled_to_end", sample, 30, 4, typed("G")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(tt.md, tt.width, tt.height), tt.keys...)
			rows, _ := Render(s)
			if len(rows) != tt.height {
				t.Errorf("Render gave %d rows, want %d", len(rows), tt.height)
			}
			checkGolden(t, tt.name, rows)
		})
	}
}

func TestResizeKeepsCursorVisible(t *testing.T) {
	s, _ := press(newState(sample, 30, 10), typed("G")...)

	s = s.Resize(30, 3)

	rows, _ := Render(s)
	checkGolden(t, "resized_small", rows)
}
