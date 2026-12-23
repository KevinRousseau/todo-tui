package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

const emptyHint = "empty — press o to add an item"

// Render returns the screen as rows of styled spans, plus the position of the
// terminal cursor. Each rune counts as one column.
func Render(s State) ([][]term.Span, term.Cursor) {
	if s.width <= 0 || s.height <= 0 {
		return nil, term.Cursor{}
	}
	rows := make([][]term.Span, 0, s.height)
	lines := s.Outline.Lines()
	cur := s.row(lines)
	var cursor term.Cursor
	m := newMatcher(s.highlight())
	for r := range s.listRows() {
		i := s.top + r
		// The search prompt hides the cursor bar: there the reverse video
		// belongs to the matches alone. The bar is back when it closes.
		bar := i == cur && s.Mode != Search
		switch {
		case len(lines) == 0 && r == 0:
			rows = append(rows, []term.Span{{Text: fit(emptyHint, s.width), Style: term.Dim}})
		case i >= len(lines):
			rows = append(rows, nil)
		case i == cur && s.Mode == Insert:
			row, col := s.renderEditLine(lines[i].Level, lines[i].Item.Done)
			cursor = term.Cursor{Visible: true, Row: r, Col: col}
			rows = append(rows, row)
		case lines[i].Item.Blank:
			rows = append(rows, s.renderBlank(bar))
		default:
			rows = append(rows, s.renderLine(lines[i].Level, lines[i].Item.Done, lines[i].Item.Text, bar, m))
		}
	}
	if s.help {
		s.renderHelp(rows)
	}
	if s.Mode == Search {
		row, col := s.searchLine(lines)
		cursor = term.Cursor{Visible: true, Row: len(rows), Col: col}
		return append(rows, row), cursor
	}
	rows = append(rows, s.statusLine())
	return rows, cursor
}

// renderEditLine shows the row in insert mode, shifted horizontally by
// hscroll, and returns the column of the cursor.
func (s State) renderEditLine(level int, done bool) ([]term.Span, int) {
	full := []rune(strings.Repeat("  ", level) + checkbox(done) + s.edit.String())
	start := min(s.hscroll, len(full))
	visible := full[start:min(start+s.width, len(full))]
	split := min(max(2*level-start, 0), len(visible))
	var body term.Style
	if done {
		body = term.Dim | term.Strike
	}
	col := min(prefixWidth(level)+s.edit.pos-start, s.width-1)
	return nonEmpty([]term.Span{{Text: string(visible[:split])}, {Text: string(visible[split:]), Style: body}}), col
}

func checkbox(done bool) string {
	if done {
		return "[x] "
	}
	return "[ ] "
}

// renderLine shows an item, with the matches of m in its text in reverse
// video. The cursor bar is reverse video as a whole and shows no matches.
func (s State) renderLine(level int, done bool, text string, isCursor bool, m matcher) []term.Span {
	indent := strings.Repeat("  ", level)
	line := indent + checkbox(done) + text
	full := []rune(fit(line, s.width))
	n := min(utf8.RuneCountInString(indent), len(full))
	var base term.Style
	if isCursor {
		base = term.Inverse
	}
	body := base
	if done {
		body |= term.Dim | term.Strike
	}
	spans := []term.Span{{Text: string(full[:n]), Style: base}, {Text: string(full[n:]), Style: body}}
	if !isCursor && m.find([]rune(text), 0) >= 0 {
		styles := make([]term.Style, len(full))
		for c := range styles {
			styles[c] = body
			if c < n {
				styles[c] = base
			}
		}
		limit := len(full)
		if utf8.RuneCountInString(line) > len(full) {
			limit-- // the … of a cut off item is not part of a match
		}
		m.mark(styles, text, prefixWidth(level), limit)
		spans = styled(full, styles)
	}
	if pad := s.width - len(full); isCursor && pad > 0 {
		spans = append(spans, term.Span{Text: strings.Repeat(" ", pad), Style: base})
	}
	return nonEmpty(spans)
}

// renderBlank shows a blank line: empty, or a full-width bar under the
// cursor.
func (s State) renderBlank(isCursor bool) []term.Span {
	if !isCursor {
		return nil
	}
	return []term.Span{{Text: strings.Repeat(" ", s.width), Style: term.Inverse}}
}

func (s State) statusLine() []term.Span {
	left := "NORMAL"
	switch {
	case s.help:
		left = "HELP — any key closes"
	case s.Mode == Insert:
		left = "INSERT"
	}
	if s.Message != "" {
		left = s.Message
	}
	right, fits := s.statusRight(s.width - utf8.RuneCountInString(left) - 1)
	gap := s.width - utf8.RuneCountInString(left) - utf8.RuneCountInString(right)
	if !fits || gap < 1 {
		return []term.Span{{Text: fit(left, s.width)}}
	}
	return nonEmpty([]term.Span{{Text: left + strings.Repeat(" ", gap)}, {Text: right, Style: term.Dim}})
}

// statusRight returns the right side of the status line: the file, a newer
// release and the help hint, in that order. When they do not all fit in room,
// they are dropped from the end, and a file that does not fit on its own is
// shortened in the middle. It reports false when nothing fits.
func (s State) statusRight(room int) (string, bool) {
	if s.help {
		return "", true
	}
	var parts []string
	if s.showFile && s.File != "" {
		parts = append(parts, s.File)
	}
	if s.Release != "" {
		parts = append(parts, s.Release+" available")
	}
	parts = append(parts, "? help")
	for n := len(parts); n > 0; n-- {
		if right := strings.Join(parts[:n], "  "); utf8.RuneCountInString(right) <= room {
			return right, true
		}
	}
	if s.showFile && s.File != "" {
		return fitMiddle(s.File, room), true
	}
	return "", false
}

// fit truncates text to width columns, with … as the last character.
func fit(text string, width int) string {
	if utf8.RuneCountInString(text) <= width {
		return text
	}
	if width <= 0 {
		return ""
	}
	return string([]rune(text)[:width-1]) + "…"
}

// fitMiddle truncates text to width columns by replacing its middle with …,
// so the start and the end (the file name of a path) stay visible.
func fitMiddle(text string, width int) string {
	r := []rune(text)
	if len(r) <= width {
		return text
	}
	if width <= 0 {
		return ""
	}
	head := (width - 1) / 2
	tail := width - 1 - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

// styled turns text with a style per column into spans.
func styled(text []rune, styles []term.Style) []term.Span {
	var spans []term.Span
	for from := 0; from < len(text); {
		to := from + 1
		for to < len(text) && styles[to] == styles[from] {
			to++
		}
		spans = append(spans, term.Span{Text: string(text[from:to]), Style: styles[from]})
		from = to
	}
	return spans
}

func spaces(n int) string { return strings.Repeat(" ", n) }

func nonEmpty(spans []term.Span) []term.Span {
	out := spans[:0]
	for _, sp := range spans {
		if sp.Text != "" {
			out = append(out, sp)
		}
	}
	return out
}
