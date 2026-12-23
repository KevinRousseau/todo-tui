package ui

import (
	"strings"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

// Update handles one key and returns the new state and the effects.
func Update(s State, k term.Key) (State, []Effect) {
	s.Message = ""
	s.commit = nil
	var eff []Effect
	switch {
	case s.help:
		s.updateHelp(k)
	case s.Mode == Insert:
		eff = s.updateInsert(k)
	case s.Mode == Search:
		eff = s.updateSearch(k)
	case s.pendingCut:
		// After d only a second d counts; any other key cancels.
		s.pendingCut = false
		if k == term.Rune('d') {
			eff = s.runNormal(&binding{action: cut})
		}
	default:
		if b, ok := normalIndex[k]; ok {
			eff = s.runNormal(b)
		}
	}
	if s.Mode == Normal {
		s.tidyBlanks()
	}
	s.scroll()
	return s, eff
}

// tidyBlanks gives blank lines the place they get when the file is read back
// (see outline.TidyBlanks), so an item added below a blank line gets the level
// of the item below it, or the top level. The cursor stays on its row.
func (s *State) tidyBlanks() {
	cur := s.Outline.At(s.Cursor)
	if !s.Outline.TidyBlanks() || cur == nil {
		return
	}
	for _, l := range s.Outline.Lines() {
		if l.Item == cur {
			s.Cursor = l.Path
			return
		}
	}
}

// runNormal runs a normal mode action and records undo history: an action
// that saves something is one step. If the action opens insert mode, the
// whole insert session becomes one step (see updateInsert).
func (s *State) runNormal(b *binding) []Effect {
	if b.ownHistory {
		return b.action(s)
	}
	before := s.snapshot()
	eff := b.action(s)
	switch {
	case s.Mode == Insert:
		s.session, s.sessionWrote = before, false
	case hasWrite(eff):
		s.history.record(before)
	}
	return eff
}

func hasWrite(eff []Effect) bool {
	for _, e := range eff {
		if e == Write {
			return true
		}
	}
	return false
}

func written() []Effect { return []Effect{Write} }

// structural runs an operation that moves the cursor and returns Write if it
// changed anything.
func (s *State) structural(op func(outline.Path) (outline.Path, bool)) []Effect {
	if s.Cursor == nil {
		return nil
	}
	p, ok := op(s.Cursor)
	if !ok {
		return nil
	}
	s.Cursor = p
	return written()
}

func indent(s *State) []Effect   { return s.structural(s.Outline.Indent) }
func outdent(s *State) []Effect  { return s.structural(s.Outline.Outdent) }
func moveDown(s *State) []Effect { return s.structural(s.Outline.MoveDown) }
func moveUp(s *State) []Effect   { return s.structural(s.Outline.MoveUp) }

func toggle(s *State) []Effect {
	if it := s.Outline.At(s.Cursor); it == nil || it.Blank {
		return nil
	}
	s.Outline.Toggle(s.Cursor)
	return written()
}

func startCut(s *State) []Effect {
	s.pendingCut = s.Cursor != nil
	return nil
}

func cut(s *State) []Effect {
	s.register, s.Cursor = s.Outline.Cut(s.Cursor)
	return written()
}

// blankBelow inserts a blank line where o would insert a new item.
func blankBelow(s *State) []Effect {
	s.Cursor = s.Outline.InsertBelow(s.Cursor, &outline.Item{Blank: true})
	return written()
}

func blankAbove(s *State) []Effect {
	s.Cursor = s.Outline.InsertAbove(s.Cursor, &outline.Item{Blank: true})
	return written()
}

func pasteBelow(s *State) []Effect {
	if s.register == nil {
		return nil
	}
	s.Cursor = s.Outline.InsertBelow(s.Cursor, s.register.Clone())
	return written()
}

func pasteAbove(s *State) []Effect {
	if s.register == nil {
		return nil
	}
	s.Cursor = s.Outline.InsertAbove(s.Cursor, s.register.Clone())
	return written()
}

// moveTo puts the cursor on row r, clamped to the existing rows.
func (s *State) moveTo(r func(cur, n int) int) []Effect {
	lines := s.Outline.Lines()
	if len(lines) == 0 {
		return nil
	}
	s.Cursor = lines[min(max(r(s.row(lines), len(lines)), 0), len(lines)-1)].Path
	return nil
}

func cursorDown(s *State) []Effect  { return s.moveTo(func(cur, _ int) int { return cur + 1 }) }
func cursorUp(s *State) []Effect    { return s.moveTo(func(cur, _ int) int { return cur - 1 }) }
func cursorFirst(s *State) []Effect { return s.moveTo(func(_, _ int) int { return 0 }) }
func cursorLast(s *State) []Effect  { return s.moveTo(func(_, n int) int { return n - 1 }) }
func quit(*State) []Effect          { return []Effect{Quit} }

func toggleFile(s *State) []Effect {
	s.showFile = !s.showFile
	return nil
}

func (s *State) updateInsert(k term.Key) []Effect {
	if b, ok := insertIndex[k]; ok {
		eff := b.action(s)
		s.sessionWrote = s.sessionWrote || hasWrite(eff)
		if s.Mode == Normal && s.sessionWrote {
			s.history.record(s.session)
		}
		return eff
	}
	switch k.Kind {
	case term.KeyRune:
		s.edit.insert(string(k.Rune))
	case term.KeyPaste:
		s.edit.insert(pasteCleaner.Replace(k.Text))
	}
	return nil
}

// pasteCleaner turns line breaks and tabs in pasted text into spaces.
var pasteCleaner = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")

// editing turns a line editor operation into an action.
func editing(op func(*lineEdit)) func(*State) []Effect {
	return func(s *State) []Effect {
		op(&s.edit)
		return nil
	}
}

func (s *State) startInsert(atEnd bool) []Effect {
	it := s.Outline.At(s.Cursor)
	if it == nil || it.Blank {
		return nil
	}
	s.Mode, s.edit, s.editNew, s.hscroll = Insert, newLineEdit(it.Text, atEnd), false, 0
	return nil
}

// startNew inserts an empty item above or below the cursor and opens insert
// mode.
func (s *State) startNew(above bool) []Effect {
	anchor := s.Cursor
	s.editAnchorTxt, s.editAnchorBlank = "", false
	if it := s.Outline.At(anchor); it != nil {
		s.editAnchorTxt, s.editAnchorBlank = it.Text, it.Blank
	}
	if above {
		s.Cursor = s.Outline.InsertAbove(anchor, &outline.Item{})
	} else {
		s.Cursor = s.Outline.InsertBelow(anchor, &outline.Item{})
	}
	s.Mode, s.edit, s.editNew, s.editAnchor, s.editAbove, s.hscroll = Insert, lineEdit{}, true, anchor, above, 0
	return nil
}

// moveNew indents or outdents the new item being typed. It is only saved
// together with its text, so nothing is written yet.
func (s *State) moveNew(op func(outline.Path) (outline.Path, bool)) []Effect {
	if s.editNew {
		s.Cursor, _ = op(s.Cursor)
	}
	return nil
}

func indentNew(s *State) []Effect  { return s.moveNew(s.Outline.Indent) }
func outdentNew(s *State) []Effect { return s.moveNew(s.Outline.Outdent) }

func newBelow(s *State) []Effect { return s.startNew(false) }
func newAbove(s *State) []Effect { return s.startNew(true) }

func insertAtStart(s *State) []Effect { return s.startInsert(false) }
func insertAtEnd(s *State) []Effect   { return s.startInsert(true) }

// commitInsert puts the edited text in the item and returns to normal mode.
// Only changed text is saved. A new item that stayed empty disappears again
// and the cursor goes back to where it was.
func commitInsert(s *State) []Effect {
	s.Mode = Normal
	it := s.Outline.At(s.Cursor)
	text := s.edit.String()
	isNew := s.editNew
	s.editNew = false
	switch {
	case it == nil:
		return nil
	case isNew && text == "" && len(it.Children) == 0:
		s.Outline.Cut(s.Cursor)
		s.Outline.TidyBlanks()
		s.Cursor = s.editAnchor
		return nil
	case !isNew && it.Text == text:
		return nil
	}
	s.commit = &commitInfo{
		path: s.Cursor, oldText: it.Text, text: text, isNew: isNew,
		anchor: s.editAnchor, anchorText: s.editAnchorTxt, anchorBlank: s.editAnchorBlank, above: s.editAbove,
	}
	it.Text = text
	return written()
}

// commitAndContinue saves the item and immediately adds a new item below it.
// On an empty new item it acts like Esc, so pressing Enter twice stops.
func commitAndContinue(s *State) []Effect {
	if s.editNew && s.edit.String() == "" {
		return commitInsert(s)
	}
	eff := commitInsert(s)
	newBelow(s)
	return eff
}

func commitAndQuit(s *State) []Effect { return append(commitInsert(s), Quit) }
