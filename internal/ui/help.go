package ui

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/KevinRousseau/todo-tui/internal/term"
)

const helpTitle = " Keys "

func openHelp(s *State) []Effect {
	s.help, s.helpTop = true, 0
	return nil
}

// updateHelp: j and k scroll, any other key closes the window without doing
// anything else.
func (s *State) updateHelp(k term.Key) {
	switch k {
	case term.Rune('j'), term.Key{Kind: term.KeyDown}:
		s.helpTop++
	case term.Rune('k'), term.Key{Kind: term.KeyUp}:
		s.helpTop--
	default:
		s.help = false
	}
	content, innerH := s.helpViewport()
	s.helpTop = min(max(s.helpTop, 0), max(len(content)-innerH, 0))
}

// helpLines builds the contents of the help window: the file, if known, and
// the keymaps.
func helpLines(file string) []string {
	all := slices.Concat(normalMode, insertMode)
	labelW := 0
	for _, b := range all {
		labelW = max(labelW, utf8.RuneCountInString(b.label))
	}
	var lines []string
	if file != "" {
		lines = append(lines, "File", "  "+file, "")
	}
	for i, g := range helpGroups {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, g)
		for _, b := range all {
			if b.group == g {
				pad := strings.Repeat(" ", labelW-utf8.RuneCountInString(b.label))
				lines = append(lines, "  "+b.label+pad+"  "+b.help)
			}
		}
	}
	return lines
}

// helpViewport returns the contents and the number of rows that fit inside
// the frame.
func (s State) helpViewport() (content []string, innerH int) {
	// The path is shortened to the widest the window can get (screen minus
	// frame, padding and indent), in the middle so the file name stays.
	content = helpLines(fitMiddle(s.File, s.width-6))
	return content, max(min(len(content), s.listRows()-2), 0)
}

// renderHelp draws the help window centered over the list.
func (s State) renderHelp(rows [][]term.Span) {
	content, innerH := s.helpViewport()
	if innerH == 0 {
		return
	}
	innerW := utf8.RuneCountInString(helpTitle) + 2
	for _, l := range content {
		innerW = max(innerW, utf8.RuneCountInString(l))
	}
	boxW := min(innerW+4, s.width)
	innerW = boxW - 4
	x := (s.width - boxW) / 2
	y := (s.listRows() - innerH - 2) / 2

	box := []string{border("┌", helpTitle, "┐", boxW)}
	for _, l := range content[s.helpTop : s.helpTop+innerH] {
		l = fit(l, innerW)
		box = append(box, "│ "+l+strings.Repeat(" ", innerW-utf8.RuneCountInString(l))+" │")
	}
	hint := ""
	if len(content) > innerH {
		hint = " j/k scroll "
	}
	box = append(box, border("└", hint, "┘", boxW))

	for i, line := range box {
		rows[y+i] = overlay(rows[y+i], x, line)
	}
}

// border builds a horizontal border of width columns with label in it.
func border(left, label, right string, width int) string {
	inner := width - 2
	label = fit(label, max(inner-1, 0))
	if label == "" {
		return left + strings.Repeat("─", inner) + right
	}
	return left + "─" + label + strings.Repeat("─", inner-1-utf8.RuneCountInString(label)) + right
}

// overlay places text over row starting at column x.
func overlay(row []term.Span, x int, text string) []term.Span {
	w := utf8.RuneCountInString(text)
	left := sliceSpans(row, 0, x)
	if gap := x - spansWidth(left); gap > 0 {
		left = append(left, term.Span{Text: strings.Repeat(" ", gap)})
	}
	out := append(left, term.Span{Text: text})
	return nonEmpty(append(out, sliceSpans(row, x+w, -1)...))
}

// sliceSpans returns columns [from, to) of row; to < 0 means up to the end.
func sliceSpans(row []term.Span, from, to int) []term.Span {
	var out []term.Span
	col := 0
	for _, sp := range row {
		r := []rune(sp.Text)
		start := min(max(from-col, 0), len(r))
		end := len(r)
		if to >= 0 {
			end = min(max(to-col, 0), len(r))
		}
		if start < end {
			out = append(out, term.Span{Text: string(r[start:end]), Style: sp.Style})
		}
		col += len(r)
	}
	return out
}

func spansWidth(row []term.Span) int {
	w := 0
	for _, sp := range row {
		w += utf8.RuneCountInString(sp.Text)
	}
	return w
}
