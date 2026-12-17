package term

import (
	"bytes"
	"unicode/utf8"
)

// KeyKind is the kind of key.
type KeyKind int

const (
	KeyRune KeyKind = iota // a regular character, in Key.Rune
	KeyCtrl                // Ctrl + letter, the letter in Key.Rune
	KeyEnter
	KeyEsc
	KeyTab
	KeyBacktab // Shift-Tab
	KeyBackspace
	KeyAltBackspace // ⌥⌫
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyPaste // pasted text, in Key.Text
)

// Key is one key press or one pasted block of text. Key is comparable, so it
// can be used as a map key.
type Key struct {
	Kind KeyKind
	Rune rune
	Text string
}

// Rune returns the key for the character r.
func Rune(r rune) Key { return Key{Kind: KeyRune, Rune: r} }

// Ctrl returns the key Ctrl + letter.
func Ctrl(letter rune) Key { return Key{Kind: KeyCtrl, Rune: letter} }

const esc = 0x1b

var (
	pasteStart = []byte("\x1b[200~")
	pasteEnd   = []byte("\x1b[201~")
)

// Decoder turns raw bytes from the terminal into keys. A lone ESC may start a
// sequence; the caller calls Flush when nothing follows within a short
// timeout.
type Decoder struct {
	buf []byte
}

// Feed adds bytes that were read and returns all complete keys.
func (d *Decoder) Feed(p []byte) []Key {
	d.buf = append(d.buf, p...)
	return d.decode(false)
}

// Pending reports whether incomplete bytes are waiting.
func (d *Decoder) Pending() bool { return len(d.buf) > 0 }

// Flush handles waiting bytes as if nothing else follows: a lone ESC becomes
// the Esc key. An unfinished paste keeps waiting.
func (d *Decoder) Flush() []Key {
	return d.decode(true)
}

func (d *Decoder) decode(flush bool) []Key {
	var keys []Key
	for len(d.buf) > 0 {
		key, n, ok := parse(d.buf)
		if n == 0 { // incomplete
			if !flush || bytes.HasPrefix(d.buf, pasteStart) {
				break
			}
			if d.buf[0] == esc {
				key, n, ok = Key{Kind: KeyEsc}, 1, true
			} else {
				n = len(d.buf) // incomplete UTF-8: drop it
			}
		}
		if ok {
			keys = append(keys, key)
		}
		d.buf = d.buf[n:]
	}
	if len(d.buf) == 0 {
		d.buf = nil
	}
	return keys
}

// parse reads one key at the start of b. n is the number of bytes consumed;
// n == 0 means b is incomplete. ok == false means the bytes are not a key we
// know and are skipped.
func parse(b []byte) (key Key, n int, ok bool) {
	switch c := b[0]; {
	case c == esc:
		return parseEscape(b)
	case c == '\r' || c == '\n':
		return Key{Kind: KeyEnter}, 1, true
	case c == '\t':
		return Key{Kind: KeyTab}, 1, true
	case c == 0x7f || c == 0x08:
		return Key{Kind: KeyBackspace}, 1, true
	case c >= 0x01 && c <= 0x1a:
		return Ctrl(rune('a' + c - 1)), 1, true
	case c < 0x20:
		return Key{}, 1, false
	}
	if !utf8.FullRune(b) {
		return Key{}, 0, false
	}
	r, size := utf8.DecodeRune(b)
	if r == utf8.RuneError {
		return Key{}, size, false
	}
	return Rune(r), size, true
}

func parseEscape(b []byte) (Key, int, bool) {
	if len(b) < 2 {
		return Key{}, 0, false
	}
	switch b[1] {
	case 0x7f:
		return Key{Kind: KeyAltBackspace}, 2, true
	case 'O':
		if len(b) < 3 {
			return Key{}, 0, false
		}
		k, ok := arrow(b[2])
		return k, 3, ok
	case '[':
		return parseCSI(b)
	}
	// ESC followed by something else: Esc, then the next byte on its own.
	return Key{Kind: KeyEsc}, 1, true
}

func parseCSI(b []byte) (Key, int, bool) {
	if bytes.HasPrefix(b, pasteStart) {
		end := bytes.Index(b, pasteEnd)
		if end < 0 {
			return Key{}, 0, false
		}
		text := string(b[len(pasteStart):end])
		return Key{Kind: KeyPaste, Text: text}, end + len(pasteEnd), true
	}
	if len(pasteStart) > len(b) && bytes.HasPrefix(pasteStart, b) {
		return Key{}, 0, false // possibly the start of a paste
	}
	// Parameter bytes (0x30–0x3f) and intermediate bytes (0x20–0x2f), then a final byte.
	for i := 2; i < len(b); i++ {
		c := b[i]
		if c >= 0x40 && c <= 0x7e {
			if i > 2 { // with parameters, e.g. ⌥← = ESC[1;3D: unused
				return Key{}, i + 1, false
			}
			if c == 'Z' {
				return Key{Kind: KeyBacktab}, i + 1, true
			}
			k, ok := arrow(c)
			return k, i + 1, ok
		}
		if c < 0x20 || c > 0x3f {
			return Key{}, i, false // invalid sequence
		}
	}
	return Key{}, 0, false
}

func arrow(c byte) (Key, bool) {
	switch c {
	case 'A':
		return Key{Kind: KeyUp}, true
	case 'B':
		return Key{Kind: KeyDown}, true
	case 'C':
		return Key{Kind: KeyRight}, true
	case 'D':
		return Key{Kind: KeyLeft}, true
	}
	return Key{}, false
}
