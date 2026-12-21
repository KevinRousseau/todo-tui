package ui

import (
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

func TestResolveConflict(t *testing.T) {
	tests := []struct {
		name        string
		before      string
		keys        []term.Key
		fresh       string
		want        string
		wantMessage string
	}{
		{"edit applies when item is unchanged on disk", "- [ ] a\n- [ ] b\n", append(typed("jA!"), esc),
			"- [ ] a\n- [ ] b\n- [ ] external\n", "- [ ] a\n- [ ] b!\n- [ ] external\n", ""},
		{"edit goes to bottom when item changed on disk", "- [ ] a\n- [ ] b\n", append(typed("jA!"), esc),
			"- [ ] a\n- [ ] B\n", "- [ ] a\n- [ ] B\n- [ ] b!\n", "at the bottom"},
		{"new item goes below its anchor", "- [ ] a\n- [ ] b\n", append(typed("onew"), esc),
			"- [ ] external\n- [ ] a\n- [ ] b\n", "- [ ] external\n- [ ] a\n- [ ] new\n- [ ] b\n", ""},
		{"new item goes to bottom when anchor is gone", "- [ ] a\n", append(typed("onew"), esc),
			"- [ ] x\n", "- [ ] x\n- [ ] new\n", "at the bottom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, eff := press(newState(tt.before, 40, 10), tt.keys...)
			if !hasEffect(eff, Write) {
				t.Fatal("no Write before the conflict")
			}

			s, again := s.ResolveConflict(outline.Parse(tt.fresh))

			if !again {
				t.Error("ResolveConflict asks for no new write, want one")
			}
			checkOutline(t, s, tt.want)
			if !strings.Contains(s.Message, tt.wantMessage) || (tt.wantMessage == "" && s.Message != "") {
				t.Errorf("message = %q, want it to contain %q", s.Message, tt.wantMessage)
			}
		})
	}
}

func TestResolveConflictAfterEnterReopensNewItemBelow(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), append(typed("A!"), enter)...)

	s, _ = s.ResolveConflict(outline.Parse("- [ ] a\n- [ ] external\n"))

	if s.Mode != Insert {
		t.Fatalf("mode = %v, want Insert", s.Mode)
	}
	checkOutline(t, s, "- [ ] a!\n- [ ] \n- [ ] external\n")
	checkCursor(t, s, outline.Path{1})
	if got := outline.Format(s.Persisted()); got != "- [ ] a!\n- [ ] external\n" {
		t.Errorf("Persisted = %q", got)
	}
}

func TestResolveConflictOfNormalActionCancelsIt(t *testing.T) {
	s, _ := press(newState("- [ ] a\n", 40, 10), term.Rune(' '))

	s, again := s.ResolveConflict(outline.Parse("- [ ] a\n- [ ] external\n"))

	if again {
		t.Error("cancelled action asks for a new write")
	}
	checkOutline(t, s, "- [ ] a\n- [ ] external\n")
	if !strings.Contains(s.Message, "changed externally") {
		t.Errorf("message = %q", s.Message)
	}
}

func TestResolveConflictFindsEditedItemThatMoved(t *testing.T) {
	s, _ := press(newState("- [ ] a\n- [ ] b\n", 40, 10), append(typed("jA!"), esc)...)

	s, _ = s.ResolveConflict(outline.Parse("- [ ] b\n- [ ] a\n"))

	checkOutline(t, s, "- [ ] b!\n- [ ] a\n")
}

func TestResolveConflictKeepsLevelOfNewItemMovedWithTab(t *testing.T) {
	tests := []struct {
		name, before string
		keys         []term.Key
		fresh, want  string
	}{
		{"indented", "- [ ] a\n", append(append(typed("o"), tab), append(typed("new"), esc)...),
			"- [ ] a\n- [ ] external\n", "- [ ] a\n  - [ ] new\n- [ ] external\n"},
		{"outdented", "- [ ] a\n  - [ ] b\n", append(append(typed("jo"), backtab), append(typed("new"), esc)...),
			"- [ ] a\n  - [ ] b\n- [ ] external\n", "- [ ] a\n  - [ ] b\n- [ ] new\n- [ ] external\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(tt.before, 40, 10), tt.keys...)

			s, _ = s.ResolveConflict(outline.Parse(tt.fresh))

			checkOutline(t, s, tt.want)
		})
	}
}
