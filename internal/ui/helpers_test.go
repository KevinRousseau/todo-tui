package ui

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/KevinRousseau/todo-tui/internal/outline"
	"github.com/KevinRousseau/todo-tui/internal/term"
)

var update = flag.Bool("update", false, "rewrite golden files")

// typed turns text into keys, one per rune.
func typed(s string) []term.Key {
	var ks []term.Key
	for _, r := range s {
		ks = append(ks, term.Rune(r))
	}
	return ks
}

var (
	esc       = term.Key{Kind: term.KeyEsc}
	enter     = term.Key{Kind: term.KeyEnter}
	tab       = term.Key{Kind: term.KeyTab}
	backtab   = term.Key{Kind: term.KeyBacktab}
	backspace = term.Key{Kind: term.KeyBackspace}
	up        = term.Key{Kind: term.KeyUp}
	down      = term.Key{Kind: term.KeyDown}
	left      = term.Key{Kind: term.KeyLeft}
	right     = term.Key{Kind: term.KeyRight}
)

// press sends keys to Update and collects the effects.
func press(s State, keys ...term.Key) (State, []Effect) {
	var all []Effect
	for _, k := range keys {
		var eff []Effect
		s, eff = Update(s, k)
		all = append(all, eff...)
	}
	return s, all
}

func newState(md string, width, height int) State {
	return New(outline.Parse(md), width, height)
}

func checkOutline(t *testing.T, s State, want string) {
	t.Helper()
	if got := outline.Format(s.Outline); got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
}

func checkCursor(t *testing.T, s State, want outline.Path) {
	t.Helper()
	if !reflect.DeepEqual(s.Cursor, want) {
		t.Errorf("cursor = %v, want %v", s.Cursor, want)
	}
}

func hasEffect(effects []Effect, e Effect) bool { return slices.Contains(effects, e) }

// dump renders a screen in readable form: styled spans as {styles:text}, each
// row ending in |.
func dump(rows [][]term.Span) string {
	var b strings.Builder
	for _, row := range rows {
		for _, sp := range row {
			if sp.Style == 0 {
				b.WriteString(sp.Text)
				continue
			}
			var names []string
			for _, st := range []struct {
				s    term.Style
				name string
			}{{term.Dim, "dim"}, {term.Strike, "strike"}, {term.Inverse, "inv"}} {
				if sp.Style&st.s != 0 {
					names = append(names, st.name)
				}
			}
			b.WriteString("{" + strings.Join(names, ",") + ":" + sp.Text + "}")
		}
		b.WriteString("|\n")
	}
	return b.String()
}

func checkGolden(t *testing.T, name string, rows [][]term.Span) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	got := dump(rows)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden %s missing (run with -update): %v", name, err)
	}
	if got != string(want) {
		t.Errorf("screen %s =\n%s\nwant\n%s", name, got, want)
	}
}
