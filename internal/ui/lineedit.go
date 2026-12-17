package ui

import "unicode"

// lineEdit is the text of one item during insert mode, with the cursor as a
// rune index.
type lineEdit struct {
	text []rune
	pos  int
}

func newLineEdit(text string, atEnd bool) lineEdit {
	e := lineEdit{text: []rune(text)}
	if atEnd {
		e.pos = len(e.text)
	}
	return e
}

func (e lineEdit) String() string { return string(e.text) }

func (e *lineEdit) insert(s string) {
	r := []rune(s)
	e.text = append(e.text[:e.pos], append(r, e.text[e.pos:]...)...)
	e.pos += len(r)
}

func (e *lineEdit) left()  { e.pos = max(e.pos-1, 0) }
func (e *lineEdit) right() { e.pos = min(e.pos+1, len(e.text)) }
func (e *lineEdit) home()  { e.pos = 0 }
func (e *lineEdit) end()   { e.pos = len(e.text) }

func (e *lineEdit) backspace() {
	if e.pos == 0 {
		return
	}
	e.text = append(e.text[:e.pos-1], e.text[e.pos:]...)
	e.pos--
}

// deleteWord deletes the word before the cursor, and the spaces in between.
func (e *lineEdit) deleteWord() {
	start := e.pos
	for start > 0 && unicode.IsSpace(e.text[start-1]) {
		start--
	}
	for start > 0 && !unicode.IsSpace(e.text[start-1]) {
		start--
	}
	e.text = append(e.text[:start], e.text[e.pos:]...)
	e.pos = start
}
