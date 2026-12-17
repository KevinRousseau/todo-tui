package ui

import (
	"slices"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

// Reload replaces the list with o after an external change. The cursor stays
// on the same item: first at the same path with the same text, then at the
// same text anywhere else, and otherwise on the same row number.
func (s State) Reload(o *outline.Outline) State {
	oldLines := s.Outline.Lines()
	oldRow := s.row(oldLines)
	var oldText string
	if oldRow >= 0 {
		oldText = oldLines[oldRow].Item.Text
	}

	s.Outline = o
	s.history = history{}
	s.pendingCut = false
	lines := o.Lines()
	switch {
	case len(lines) == 0:
		s.Cursor = nil
	case oldRow >= 0 && o.At(s.Cursor) != nil && o.At(s.Cursor).Text == oldText:
		// same path, same text: the cursor stays
	default:
		if i := slices.IndexFunc(lines, func(l outline.Line) bool { return oldRow >= 0 && l.Item.Text == oldText }); i >= 0 {
			s.Cursor = lines[i].Path
		} else {
			s.Cursor = lines[min(max(oldRow, 0), len(lines)-1)].Path
		}
	}
	s.scroll()
	return s
}
