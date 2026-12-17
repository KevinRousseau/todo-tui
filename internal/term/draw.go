package term

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Style is a combination of text styles.
type Style uint8

const (
	Dim Style = 1 << iota
	Strike
	Inverse
)

// Span is a piece of text with one style.
type Span struct {
	Text  string
	Style Style
}

// Cursor is the position of the terminal cursor (0-based). If it is not
// visible, it is hidden.
type Cursor struct {
	Visible  bool
	Row, Col int
}

// Frame returns the bytes that draw rows on a screen of width columns; rows
// must fill the whole screen. Each row is written in place and then cleared
// to the end; the screen is never cleared as a whole, so nothing flickers.
// Synchronized output (mode 2026) lets terminals that support it show the
// frame at once.
func Frame(rows [][]Span, cursor Cursor, width int) []byte {
	var b strings.Builder
	b.WriteString("\x1b[?2026h\x1b[?25l")
	for i, row := range rows {
		moveTo(&b, i, 0)
		cols := 0
		for _, sp := range row {
			cols += utf8.RuneCountInString(sp.Text)
			if sp.Style == 0 {
				b.WriteString(sp.Text)
				continue
			}
			b.WriteString(sgr(sp.Style))
			b.WriteString(sp.Text)
			b.WriteString("\x1b[0m")
		}
		// After a full row the cursor sits in "pending wrap" on the last
		// column, and ESC[K would then erase the last character.
		if cols < width {
			b.WriteString("\x1b[K")
		}
	}
	if cursor.Visible {
		moveTo(&b, cursor.Row, cursor.Col)
		b.WriteString("\x1b[?25h")
	}
	b.WriteString("\x1b[?2026l")
	return []byte(b.String())
}

func moveTo(b *strings.Builder, row, col int) {
	b.WriteString("\x1b[")
	b.WriteString(strconv.Itoa(row + 1))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(col + 1))
	b.WriteByte('H')
}

func sgr(s Style) string {
	codes := "\x1b[0"
	if s&Dim != 0 {
		codes += ";2"
	}
	if s&Strike != 0 {
		codes += ";9"
	}
	if s&Inverse != 0 {
		codes += ";7"
	}
	return codes + "m"
}
