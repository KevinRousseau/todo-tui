package ui

import (
	"slices"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

// Reload replaces the list with o after an external change. The cursor stays
// on the same item: first at the same path with the same text, then at the
// same text anywhere else, and otherwise on the same row number. A blank line
// is only recognized at the same path.
func (s State) Reload(o *outline.Outline) State {
	oldLines := s.Outline.Lines()
	oldRow := s.row(oldLines)
	var oldText string
	var oldBlank bool
	if oldRow >= 0 {
		oldText, oldBlank = oldLines[oldRow].Item.Text, oldLines[oldRow].Item.Blank
	}

	s.Outline = o
	s.history = history{}
	s.pendingCut = false
	lines := o.Lines()
	switch {
	case len(lines) == 0:
		s.Cursor = nil
	case oldRow >= 0 && matches(o.At(s.Cursor), oldText, oldBlank):
		// same path, same text: the cursor stays
	default:
		if i := slices.IndexFunc(lines, func(l outline.Line) bool { return oldRow >= 0 && !oldBlank && matches(l.Item, oldText, false) }); i >= 0 {
			s.Cursor = lines[i].Path
		} else {
			s.Cursor = lines[min(max(oldRow, 0), len(lines)-1)].Path
		}
	}
	s.scroll()
	return s
}
