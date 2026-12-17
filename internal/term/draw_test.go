package term

import "testing"

func TestFrameWritesEachRowWithStylesAndClearsToEndOfLine(t *testing.T) {
	rows := [][]Span{
		{{Text: "  "}, {Text: "[x] a", Style: Dim | Strike}},
		{{Text: "[ ] b", Style: Inverse}},
	}

	got := string(Frame(rows, Cursor{}, 10))

	want := "\x1b[?2026h\x1b[?25l" +
		"\x1b[1;1H" + "  " + "\x1b[0;2;9m[x] a\x1b[0m" + "\x1b[K" +
		"\x1b[2;1H" + "\x1b[0;7m[ ] b\x1b[0m" + "\x1b[K" +
		"\x1b[?2026l"
	if got != want {
		t.Errorf("Frame =\n%q\nwant\n%q", got, want)
	}
}

func TestFrameShowsCursorAtPosition(t *testing.T) {
	got := string(Frame([][]Span{{{Text: "abc"}}}, Cursor{Visible: true, Row: 0, Col: 2}, 10))

	want := "\x1b[?2026h\x1b[?25l" +
		"\x1b[1;1Habc\x1b[K" +
		"\x1b[1;3H\x1b[?25h" +
		"\x1b[?2026l"
	if got != want {
		t.Errorf("Frame =\n%q\nwant\n%q", got, want)
	}
}

// After a full-width row the cursor sits in "pending wrap" on the last
// column; ESC[K would then erase the last character.
func TestFrameDoesNotEraseAfterFullWidthRow(t *testing.T) {
	got := string(Frame([][]Span{{{Text: "ab"}, {Text: "cé", Style: Dim}}}, Cursor{}, 4))

	want := "\x1b[?2026h\x1b[?25l" +
		"\x1b[1;1Hab\x1b[0;2mcé\x1b[0m" +
		"\x1b[?2026l"
	if got != want {
		t.Errorf("Frame =\n%q\nwant\n%q", got, want)
	}
}
