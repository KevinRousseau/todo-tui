package ui

import (
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

func TestReloadKeepsCursor(t *testing.T) {
	tests := []struct {
		name    string
		before  string
		keys    string
		after   string
		wantCur outline.Path
	}{
		{"same path, same text", "- [ ] a\n- [ ] b\n", "j", "- [ ] a\n- [ ] b\n- [ ] c\n", outline.Path{1}},
		{"text moved elsewhere", "- [ ] a\n- [ ] b\n", "j", "- [ ] new\n- [ ] a\n  - [ ] b\n", outline.Path{1, 0}},
		{"text gone: same row", "- [ ] a\n- [ ] b\n- [ ] c\n", "j", "- [ ] a\n- [ ] x\n- [ ] c\n", outline.Path{1}},
		{"text gone and fewer rows: last row", "- [ ] a\n- [ ] b\n- [ ] c\n", "G", "- [ ] x\n", outline.Path{0}},
		{"everything gone", "- [ ] a\n", "", "", nil},
		{"from empty to items", "", "", "- [ ] a\n- [ ] b\n", outline.Path{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := press(newState(tt.before, 40, 10), typed(tt.keys)...)

			s = s.Reload(outline.Parse(tt.after))

			checkOutline(t, s, tt.after)
			checkCursor(t, s, tt.wantCur)
		})
	}
}
