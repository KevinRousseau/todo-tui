package term

import (
	"reflect"
	"testing"
)

func TestDecoderRecognizesKeys(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Key
	}{
		{"letter", "j", []Key{Rune('j')}},
		{"space", " ", []Key{Rune(' ')}},
		{"accented letter", "é", []Key{Rune('é')}},
		{"enter", "\r", []Key{{Kind: KeyEnter}}},
		{"line feed as enter", "\n", []Key{{Kind: KeyEnter}}},
		{"tab", "\t", []Key{{Kind: KeyTab}}},
		{"shift-tab", "\x1b[Z", []Key{{Kind: KeyBacktab}}},
		{"backspace", "\x7f", []Key{{Kind: KeyBackspace}}},
		{"ctrl-h as backspace", "\x08", []Key{{Kind: KeyBackspace}}},
		{"option-backspace", "\x1b\x7f", []Key{{Kind: KeyAltBackspace}}},
		{"arrow up", "\x1b[A", []Key{{Kind: KeyUp}}},
		{"arrow down", "\x1b[B", []Key{{Kind: KeyDown}}},
		{"arrow right", "\x1b[C", []Key{{Kind: KeyRight}}},
		{"arrow left", "\x1b[D", []Key{{Kind: KeyLeft}}},
		{"arrow up in application mode", "\x1bOA", []Key{{Kind: KeyUp}}},
		{"option-arrow is ignored", "\x1b[1;3D", nil},
		{"ctrl-a", "\x01", []Key{Ctrl('a')}},
		{"ctrl-c", "\x03", []Key{Ctrl('c')}},
		{"ctrl-e", "\x05", []Key{Ctrl('e')}},
		{"ctrl-r", "\x12", []Key{Ctrl('r')}},
		{"ctrl-w", "\x17", []Key{Ctrl('w')}},
		{"several keys in one read", "dd", []Key{Rune('d'), Rune('d')}},
		{"escape followed by a letter", "\x1bj", []Key{{Kind: KeyEsc}, Rune('j')}},
		{"bracketed paste", "\x1b[200~line1\nline2\x1b[201~", []Key{{Kind: KeyPaste, Text: "line1\nline2"}}},
		{"paste followed by enter", "\x1b[200~x\x1b[201~\r", []Key{{Kind: KeyPaste, Text: "x"}, {Kind: KeyEnter}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d Decoder
			got := d.Feed([]byte(tt.input))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Feed(%q) = %v, want %v", tt.input, got, tt.want)
			}
			if d.Pending() {
				t.Errorf("Feed(%q) left bytes pending", tt.input)
			}
		})
	}
}

func TestDecoderWaitsForLoneEscapeUntilFlush(t *testing.T) {
	var d Decoder

	if got := d.Feed([]byte("\x1b")); len(got) != 0 {
		t.Fatalf("Feed(ESC) = %v, want nothing until flush", got)
	}
	if !d.Pending() {
		t.Fatal("Pending() = false after lone ESC, want true")
	}
	if got, want := d.Flush(), []Key{{Kind: KeyEsc}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Flush() = %v, want %v", got, want)
	}
	if d.Pending() {
		t.Error("Pending() = true after Flush, want false")
	}
}

func TestDecoderCompletesEscapeSequenceSplitOverReads(t *testing.T) {
	var d Decoder

	d.Feed([]byte("\x1b"))
	got := d.Feed([]byte("[Z"))

	if want := []Key{{Kind: KeyBacktab}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Feed(ESC) + Feed([Z) = %v, want %v", got, want)
	}
}

func TestDecoderCompletesRuneSplitOverReads(t *testing.T) {
	var d Decoder

	first := d.Feed([]byte{0xc3})
	second := d.Feed([]byte{0xa9})

	if len(first) != 0 {
		t.Errorf("Feed(first byte of é) = %v, want nothing", first)
	}
	if want := []Key{Rune('é')}; !reflect.DeepEqual(second, want) {
		t.Errorf("Feed(second byte of é) = %v, want %v", second, want)
	}
}

func TestDecoderKeepsWaitingForUnfinishedPasteOnFlush(t *testing.T) {
	var d Decoder

	d.Feed([]byte("\x1b[200~long te"))
	if got := d.Flush(); len(got) != 0 {
		t.Errorf("Flush() during paste = %v, want nothing", got)
	}
	got := d.Feed([]byte("xt\x1b[201~"))

	if want := []Key{{Kind: KeyPaste, Text: "long text"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("paste over two reads = %v, want %v", got, want)
	}
}
