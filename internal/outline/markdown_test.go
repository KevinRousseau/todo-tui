package outline

import (
	"fmt"
	"strings"
	"testing"
)

func TestFormatOfParseReturnsCanonicalInputUnchanged(t *testing.T) {
	inputs := map[string]string{
		"empty":      "",
		"flat":       "- [ ] a\n- [x] b\n",
		"empty item": "- [ ] \n",
		"nested": "- [ ] groceries\n" +
			"  - [ ] milk\n" +
			"  - [x] bread\n" +
			"- [x] call mom\n" +
			"- [ ] project\n" +
			"  - [ ] phase 1\n" +
			"    - [ ] task a\n" +
			"  - [ ] phase 2\n",
		"text that looks like markup": "- [ ] [x] not a checkbox\n- [ ]   with spaces\n",
		"blank lines":                 "\n- [ ] a\n\n\n- [ ] b\n  - [ ] c\n\n  - [ ] d\n\n",
	}
	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			if got := Format(Parse(in)); got != in {
				t.Errorf("Format(Parse(%q)) = %q", in, got)
			}
		})
	}
}

func TestParseReadsLenientInputWithoutLosingText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"star and plus bullets", "* foo\n+ bar\n", "- [ ] foo\n- [ ] bar\n"},
		{"capital X", "- [X] foo\n", "- [x] foo\n"},
		{"bullet without checkbox", "- foo\n", "- [ ] foo\n"},
		{"heading and loose text", "# Heading\nloose text\n", "- [ ] # Heading\n- [ ] loose text\n"},
		{"tab indent", "- a\n\t- b\n", "- [ ] a\n  - [ ] b\n"},
		{"four space indent", "- a\n    - b\n        - c\n", "- [ ] a\n  - [ ] b\n    - [ ] c\n"},
		{"deep jump nests one level", "- a\n      - b\n  - c\n", "- [ ] a\n  - [ ] b\n  - [ ] c\n"},
		{"indented first line", "  - a\n- b\n", "- [ ] a\n- [ ] b\n"},
		{"blank lines are kept", "- a\n\n   \n- b\n", "- [ ] a\n\n\n- [ ] b\n"},
		{"empty checkbox without trailing space", "- [ ]\n", "- [ ] \n"},
		{"windows line endings", "- a\r\n- b\r\n", "- [ ] a\n- [ ] b\n"},
		{"dash without space is text", "-foo\n", "- [ ] -foo\n"},
		{"no newline at end", "- [ ] a", "- [ ] a\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Format(Parse(tt.in)); got != tt.want {
				t.Errorf("Format(Parse(%q)) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseBuildsTree(t *testing.T) {
	o := Parse("- [ ] a\n  - [x] b\n")

	if len(o.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(o.Items))
	}
	a := o.Items[0]
	if a.Text != "a" || a.Done || len(a.Children) != 1 {
		t.Errorf("a = %+v, want open item a with one child", a)
	}
	if b := a.Children[0]; b.Text != "b" || !b.Done {
		t.Errorf("b = %+v, want done item b", b)
	}
}

func TestParsePutsBlankLineNextToItemBelow(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n\n  - [ ] c\n\n- [ ] d\n\n")

	a := o.Items[0]
	if len(a.Children) != 3 || !a.Children[1].Blank {
		t.Errorf("children of a = %d, want b, blank, c", len(a.Children))
	}
	if len(o.Items) != 4 || !o.Items[1].Blank || !o.Items[3].Blank {
		t.Errorf("top level = %d items, want a, blank, d, blank", len(o.Items))
	}
	for _, l := range o.Lines() {
		if l.Item.Blank && (l.Item.Text != "" || l.Item.Done || len(l.Item.Children) > 0) {
			t.Errorf("blank line at %v = %+v, want no text, open, no children", l.Path, l.Item)
		}
	}
}

// sample1000 is a list of 1000 items across three levels.
func sample1000() string {
	var b strings.Builder
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&b, "%s- [ ] item %d with some text\n", strings.Repeat("  ", i%3), i)
	}
	return b.String()
}

func BenchmarkParse1000(b *testing.B) {
	src := sample1000()
	for b.Loop() {
		Parse(src)
	}
}

func BenchmarkFormat1000(b *testing.B) {
	o := Parse(sample1000())
	for b.Loop() {
		Format(o)
	}
}
