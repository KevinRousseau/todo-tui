package ui

import "github.com/KevinRousseau/todo-tui/internal/outline"

// ConflictMessage is shown when an action was cancelled because the file was
// changed by someone else in the meantime.
const ConflictMessage = "file changed externally — try again"

const movedMessage = "file changed externally — your text is at the bottom"

// commitInfo describes the text an Update saved from insert mode, so that on a
// conflict it can be applied to the fresh version.
type commitInfo struct {
	path        outline.Path // the item
	oldText     string       // the text before
	text        string       // the new text
	isNew       bool         // the item did not exist on disk yet
	anchor      outline.Path // for a new item: where the cursor was
	anchorText  string
	anchorBlank bool // the anchor is a blank line
	above       bool // the new item went above the anchor
}

// ResolveConflict handles a failed write: fresh is the version on disk. A
// normal mode action is cancelled. Typed text is never lost: it is applied if
// the item can still be found, and appended at the bottom otherwise. again
// reports whether the list must be saved again.
func (s State) ResolveConflict(fresh *outline.Outline) (st State, again bool) {
	c := s.commit
	s.commit = nil
	typingNew := s.Mode == Insert && s.editNew // after Enter a new item is already open
	s.Mode, s.editNew = Normal, false
	s = s.Reload(fresh)
	if c == nil {
		s.Message = ConflictMessage
		return s, false
	}
	s.Cursor = s.reapply(c)
	if typingNew {
		// The session continues on the fresh version; undo must not go back
		// to what was there before the conflict.
		s.session, s.sessionWrote = s.snapshot(), false
		newBelow(&s)
	}
	s.scroll()
	return s, true
}

// reapply applies c to s.Outline and returns the path of the item.
func (s *State) reapply(c *commitInfo) outline.Path {
	o := s.Outline
	switch {
	case !c.isNew:
		if p := find(o, c.path, c.oldText, false); p != nil {
			o.At(p).Text = c.text
			return p
		}
	case c.anchor != nil:
		if p := find(o, c.anchor, c.anchorText, c.anchorBlank); p != nil {
			if c.above {
				p = o.InsertAbove(p, &outline.Item{Text: c.text})
			} else {
				p = o.InsertBelow(p, &outline.Item{Text: c.text})
			}
			return toLevel(o, p, len(c.path))
		}
	}
	o.Items = append(o.Items, &outline.Item{Text: c.text})
	s.Message = movedMessage
	return outline.Path{len(o.Items) - 1}
}

// toLevel indents or outdents the item at p until it is at depth level, as far
// as the list allows, and returns its path.
func toLevel(o *outline.Outline, p outline.Path, level int) outline.Path {
	for moved := true; moved && len(p) != level; {
		if len(p) < level {
			p, moved = o.Indent(p)
		} else {
			p, moved = o.Outdent(p)
		}
	}
	return p
}

// find looks for the item with text, or for a blank line if blank is set:
// first at p, then anywhere else. Blank lines all look the same, so those
// are only found at p. It returns nil if there is none.
func find(o *outline.Outline, p outline.Path, text string, blank bool) outline.Path {
	if matches(o.At(p), text, blank) {
		return p
	}
	if blank {
		return nil
	}
	for _, l := range o.Lines() {
		if matches(l.Item, text, false) {
			return l.Path
		}
	}
	return nil
}

// matches reports whether it is a blank line (blank) or an item with text
// (not blank).
func matches(it *outline.Item, text string, blank bool) bool {
	return it != nil && it.Blank == blank && (blank || it.Text == text)
}
