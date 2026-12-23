package ui

import (
	"slices"
	"strconv"
	"unicode"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

// matcher finds a search text in item texts. It works on runes, and folds
// case per rune, so a position in a text is also its column on screen.
type matcher struct {
	query []rune
	fold  bool // ignore case: the search text has no uppercase letter
}

// newMatcher uses smart case: a search text without an uppercase letter
// ignores case, one with an uppercase letter must match exactly.
func newMatcher(query string) matcher {
	m := matcher{query: []rune(query)}
	m.fold = !slices.ContainsFunc(m.query, unicode.IsUpper)
	return m
}

// find returns the position of the first match in text at or after from, or
// -1.
func (m matcher) find(text []rune, from int) int {
	if len(m.query) == 0 {
		return -1
	}
	for i := from; i+len(m.query) <= len(text); i++ {
		if m.at(text[i:]) {
			return i
		}
	}
	return -1
}

func (m matcher) at(text []rune) bool {
	for j, q := range m.query {
		r := text[j]
		if m.fold {
			r = unicode.ToLower(r)
		}
		if r != q {
			return false
		}
	}
	return true
}

// matches reports whether the item contains the search text. A blank line
// never does.
func (m matcher) matches(it *outline.Item) bool {
	return !it.Blank && m.find([]rune(it.Text), 0) >= 0
}

// ranges returns all matches in text as [start, end), without overlap.
func (m matcher) ranges(text []rune) [][2]int {
	var out [][2]int
	for i := m.find(text, 0); i >= 0; i = m.find(text, i+len(m.query)) {
		out = append(out, [2]int{i, i + len(m.query)})
	}
	return out
}

// matchRows returns the rows of lines that match, in order.
func (m matcher) matchRows(lines []outline.Line) []int {
	var rows []int
	for i, l := range lines {
		if m.matches(l.Item) {
			rows = append(rows, i)
		}
	}
	return rows
}

// highlight returns the search text whose matches are shown: what is being
// typed in the prompt, or else the active search.
func (s State) highlight() string {
	if s.Mode == Search {
		return s.search.String()
	}
	return s.query
}

func openSearch(s *State) []Effect {
	s.Mode, s.search = Search, lineEdit{}
	s.searchOrigin, s.searchTop = slices.Clone(s.Cursor), s.top
	return nil
}

// closeSearch leaves the prompt and puts the cursor and the list back where
// they were.
func (s *State) closeSearch() {
	s.Mode, s.Cursor, s.top = Normal, s.searchOrigin, s.searchTop
}

func clearSearch(s *State) []Effect {
	s.query = ""
	return nil
}

// updateSearch handles a key in the search prompt.
func (s *State) updateSearch(k term.Key) []Effect {
	switch k {
	case term.Key{Kind: term.KeyEsc}:
		s.closeSearch()
		return nil
	case term.Key{Kind: term.KeyEnter}:
		s.acceptSearch()
		return nil
	case term.Ctrl('c'):
		s.closeSearch()
		return []Effect{Quit}
	case term.Key{Kind: term.KeyBackspace}:
		if len(s.search.text) == 0 {
			s.closeSearch()
			return nil
		}
		s.search.backspace()
	case term.Key{Kind: term.KeyAltBackspace}, term.Ctrl('w'):
		s.search.deleteWord()
	case term.Key{Kind: term.KeyLeft}:
		s.search.left()
	case term.Key{Kind: term.KeyRight}:
		s.search.right()
	case term.Ctrl('a'):
		s.search.home()
	case term.Ctrl('e'):
		s.search.end()
	default:
		switch k.Kind {
		case term.KeyRune:
			s.search.insert(string(k.Rune))
		case term.KeyPaste:
			s.search.insert(pasteCleaner.Replace(k.Text))
		}
	}
	s.searchJump()
	return nil
}

// searchJump puts the cursor on the first match below the origin, wrapping
// around, with the origin itself as the last candidate. It always starts from
// the origin, so the result only depends on the text and not on the keys that
// led to it. Without a match the cursor is back on the origin.
func (s *State) searchJump() {
	s.Cursor, s.top = s.searchOrigin, s.searchTop
	lines := s.Outline.Lines()
	m := newMatcher(s.search.String())
	origin := max(s.row(lines), 0)
	for i := 1; i <= len(lines); i++ {
		if l := lines[(origin+i)%len(lines)]; m.matches(l.Item) {
			s.Cursor = l.Path
			return
		}
	}
}

// acceptSearch makes the text in the prompt the active search. Without text
// it acts like Esc; without a match the previous search stays.
func (s *State) acceptSearch() {
	query := s.search.String()
	if query == "" {
		s.closeSearch()
		return
	}
	s.Mode = Normal
	pos, n := s.searchPosition(s.Outline.Lines(), newMatcher(query))
	if n == 0 {
		s.Message = "not found: " + query
		return
	}
	s.query = query
	s.Message = searchMessage(query, pos, n)
}

// searchPosition returns the 1-based position of the cursor among the n
// matching rows, or 0 if the cursor is not on a match.
func (s State) searchPosition(lines []outline.Line, m matcher) (pos, n int) {
	rows := m.matchRows(lines)
	return slices.Index(rows, s.row(lines)) + 1, len(rows)
}

func searchMessage(query string, pos, n int) string {
	return "/" + query + "  " + strconv.Itoa(pos) + "/" + strconv.Itoa(n)
}

func searchNext(s *State) []Effect { return s.searchStep(+1) }
func searchPrev(s *State) []Effect { return s.searchStep(-1) }

// searchStep moves the cursor to the next (dir +1) or previous (dir -1)
// match, wrapping around.
func (s *State) searchStep(dir int) []Effect {
	if s.query == "" {
		s.Message = "no search yet"
		return nil
	}
	lines := s.Outline.Lines()
	rows := newMatcher(s.query).matchRows(lines)
	if len(rows) == 0 {
		s.Message = "not found: " + s.query
		return nil
	}
	cur := s.row(lines)
	// i is the first match at or below the cursor.
	i, onMatch := slices.BinarySearch(rows, cur)
	switch {
	case dir > 0 && onMatch:
		i++
	case dir < 0:
		i--
	}
	i = (i + len(rows)) % len(rows)
	s.Cursor = lines[rows[i]].Path
	s.Message = searchMessage(s.query, i+1, len(rows))
	return nil
}

// searchLine is the status line while the prompt is open: the search text
// with the terminal cursor in it, and the position among the matches on the
// right. A text that does not fit scrolls so the cursor stays visible. It
// returns the column of the cursor.
func (s State) searchLine(lines []outline.Line) ([]term.Span, int) {
	full := []rune("/" + s.search.String())
	col := 1 + s.search.pos
	right := ""
	if len(full) > 1 {
		right = "no match"
		if pos, n := s.searchPosition(lines, newMatcher(s.search.String())); n > 0 {
			right = strconv.Itoa(pos) + "/" + strconv.Itoa(n)
		}
	}
	if gap := s.width - len(full) - len(right); right != "" && gap >= 1 {
		return []term.Span{{Text: string(full) + spaces(gap)}, {Text: right, Style: term.Dim}}, col
	}
	start := max(col-s.width+1, 0)
	return nonEmpty([]term.Span{{Text: string(full[start:min(start+s.width, len(full))])}}), col - start
}

// mark puts the matches of m in a rendered row in reverse video. styles holds
// the style of each column, and the item text starts at column textCol.
// Columns from limit on are left alone.
func (m matcher) mark(styles []term.Style, text string, textCol, limit int) {
	for _, r := range m.ranges([]rune(text)) {
		for c := textCol + r[0]; c < min(textCol+r[1], limit); c++ {
			styles[c] |= term.Inverse
		}
	}
}
