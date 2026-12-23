// Package ui holds the state of the TUI, what each key does (Update) and
// what the screen looks like (Render). It does no I/O: Update returns effects
// such as saving to the caller.
package ui

import (
	"slices"

	"github.com/KevinRousseau/todo-tui/internal/outline"
)

// Mode is the editor mode.
type Mode int

const (
	Normal Mode = iota
	Insert
	Search // typing in the search prompt
)

// Effect is something the caller must do after an Update.
type Effect int

const (
	Quit  Effect = iota + 1 // quit
	Write                   // save the list
)

// State is the complete state of the TUI.
type State struct {
	Outline *outline.Outline
	Cursor  outline.Path // nil in an empty list
	Mode    Mode
	Message string // status line message, until the next key
	File    string // the file of the list as shown to the user, empty if unknown
	Release string // a newer release of todo, empty if there is none

	edit            lineEdit      // the text in insert mode
	editNew         bool          // the item in insert mode was just created
	editAnchor      outline.Path  // where the cursor was before the new item
	editAnchorTxt   string        // the text of that item
	editAnchorBlank bool          // that item is a blank line
	editAbove       bool          // the new item is above the anchor (O)
	commit          *commitInfo   // what this Update saved from insert mode
	history         history       // undo and redo
	session         snapshot      // the state at the start of the insert session
	sessionWrote    bool          // the insert session saved something
	help            bool          // the help window is open
	showFile        bool          // the status line shows File
	helpTop         int           // first visible row of the help
	hscroll         int           // first visible column of the row in insert mode
	pendingCut      bool          // the first d of dd was pressed
	register        *outline.Item // the item cut last
	top             int           // first visible row
	search          lineEdit      // the text in the search prompt
	searchOrigin    outline.Path  // where the cursor was when the prompt opened
	searchTop       int           // the first visible row at that moment
	query           string        // the active search, empty if there is none
	width, height   int
}

// New returns the initial state for o on a screen of width × height.
func New(o *outline.Outline, width, height int) State {
	s := State{Outline: o, width: width, height: height}
	if lines := o.Lines(); len(lines) > 0 {
		s.Cursor = lines[0].Path
	}
	return s
}

// Resize adapts the state to a new screen size.
func (s State) Resize(width, height int) State {
	s.width, s.height = width, height
	s.scroll()
	return s
}

// Width returns the screen width in columns.
func (s State) Width() int { return s.width }

// listRows is the number of rows for the list; the last row is the status
// line.
func (s State) listRows() int { return max(s.height-1, 0) }

// row returns the screen row of the cursor in lines, or -1.
func (s State) row(lines []outline.Line) int {
	return slices.IndexFunc(lines, func(l outline.Line) bool { return slices.Equal(l.Path, s.Cursor) })
}

// scroll keeps the cursor visible, also horizontally in insert mode.
func (s *State) scroll() {
	rows := s.listRows()
	lines := s.Outline.Lines()
	r := max(s.row(lines), 0)
	if r < s.top {
		s.top = r
	}
	if rows > 0 && r >= s.top+rows {
		s.top = r - rows + 1
	}
	if s.Mode != Insert || r >= len(lines) {
		return
	}
	prefix := prefixWidth(lines[r].Level)
	col := prefix + s.edit.pos
	if col < s.hscroll {
		s.hscroll = max(col-prefix, 0) // keep some context visible on the left
	}
	if s.width > 0 && col >= s.hscroll+s.width {
		s.hscroll = col - s.width + 1
	}
}

// prefixWidth is the width of the indentation and the checkbox.
func prefixWidth(level int) int { return 2*level + len("[ ] ") }

// Persisted returns the list as it should be saved: a new item that is still
// being typed only belongs to it after Esc or Enter.
func (s State) Persisted() *outline.Outline {
	if s.Mode != Insert || !s.editNew {
		return s.Outline
	}
	c := s.Outline.Clone()
	c.Cut(s.Cursor)
	return c
}
