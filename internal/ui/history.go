package ui

import (
	"slices"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

const maxUndo = 100

// snapshot is the list and the cursor at one moment.
type snapshot struct {
	outline *outline.Outline
	cursor  outline.Path
}

func (s *State) snapshot() snapshot {
	return snapshot{s.Outline.Clone(), slices.Clone(s.Cursor)}
}

func (s *State) restore(snap snapshot) {
	s.Outline, s.Cursor = snap.outline, snap.cursor
}

// history keeps the steps for undo and redo.
type history struct {
	undo, redo []snapshot
}

// record keeps the state from before a new action and clears the redo stack.
func (h *history) record(before snapshot) {
	h.undo = append(h.undo, before)
	if len(h.undo) > maxUndo {
		h.undo = slices.Delete(h.undo, 0, len(h.undo)-maxUndo)
	}
	h.redo = nil
}

func undoStep(s *State) []Effect {
	if len(s.history.undo) == 0 {
		return nil
	}
	prev := s.history.undo[len(s.history.undo)-1]
	s.history.undo = s.history.undo[:len(s.history.undo)-1]
	s.history.redo = append(s.history.redo, s.snapshot())
	s.restore(prev)
	return written()
}

func redoStep(s *State) []Effect {
	if len(s.history.redo) == 0 {
		return nil
	}
	next := s.history.redo[len(s.history.redo)-1]
	s.history.redo = s.history.redo[:len(s.history.redo)-1]
	s.history.undo = append(s.history.undo, s.snapshot())
	s.restore(next)
	return written()
}
