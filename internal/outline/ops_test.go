package outline

import (
	"reflect"
	"testing"
)

func checkResult(t *testing.T, o *Outline, gotPath Path, want string, wantPath Path) {
	t.Helper()
	if got := Format(o); got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
	if !reflect.DeepEqual(gotPath, wantPath) {
		t.Errorf("cursor = %v, want %v", gotPath, wantPath)
	}
}

func TestInsertBelow(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		at       Path
		want     string
		wantPath Path
	}{
		{"after leaf as next sibling", "- [ ] a\n- [ ] b\n", Path{0}, "- [ ] a\n- [ ] new\n- [ ] b\n", Path{1}},
		{"item with children gets new first child", "- [ ] a\n  - [ ] b\n", Path{0}, "- [ ] a\n  - [ ] new\n  - [ ] b\n", Path{0, 0}},
		{"after last child", "- [ ] a\n  - [ ] b\n", Path{0, 0}, "- [ ] a\n  - [ ] b\n  - [ ] new\n", Path{0, 1}},
		{"empty list", "", nil, "- [ ] new\n", Path{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			p := o.InsertBelow(tt.at, &Item{Text: "new"})
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestInsertAbove(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		at       Path
		want     string
		wantPath Path
	}{
		{"before sibling", "- [ ] a\n- [ ] b\n", Path{1}, "- [ ] a\n- [ ] new\n- [ ] b\n", Path{1}},
		{"before first child", "- [ ] a\n  - [ ] b\n", Path{0, 0}, "- [ ] a\n  - [ ] new\n  - [ ] b\n", Path{0, 0}},
		{"empty list", "", nil, "- [ ] new\n", Path{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			p := o.InsertAbove(tt.at, &Item{Text: "new"})
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestIndent(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		at       Path
		want     string
		wantPath Path
		wantOK   bool
	}{
		{"moves with children under previous sibling", "- [ ] a\n- [ ] b\n  - [ ] c\n", Path{1}, "- [ ] a\n  - [ ] b\n    - [ ] c\n", Path{0, 0}, true},
		{"becomes last child of previous sibling", "- [ ] a\n  - [ ] x\n- [ ] b\n", Path{1}, "- [ ] a\n  - [ ] x\n  - [ ] b\n", Path{0, 1}, true},
		{"first item cannot indent", "- [ ] a\n- [ ] b\n", Path{0}, "- [ ] a\n- [ ] b\n", Path{0}, false},
		{"first child cannot indent", "- [ ] a\n  - [ ] b\n", Path{0, 0}, "- [ ] a\n  - [ ] b\n", Path{0, 0}, false},
		{"blank lines above move along", "- [ ] a\n\n\n- [ ] b\n", Path{3}, "- [ ] a\n\n\n  - [ ] b\n", Path{0, 2}, true},
		{"only blank lines above cannot indent", "\n- [ ] b\n", Path{1}, "\n- [ ] b\n", Path{1}, false},
		{"blank line cannot indent", "- [ ] a\n\n- [ ] b\n", Path{1}, "- [ ] a\n\n- [ ] b\n", Path{1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			p, ok := o.Indent(tt.at)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestOutdent(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		at       Path
		want     string
		wantPath Path
		wantOK   bool
	}{
		{"later siblings stay with old parent", "- [ ] a\n  - [ ] b\n  - [ ] c\n- [ ] d\n", Path{0, 0}, "- [ ] a\n  - [ ] c\n- [ ] b\n- [ ] d\n", Path{1}, true},
		{"moves with children", "- [ ] a\n  - [ ] b\n    - [ ] x\n", Path{0, 0}, "- [ ] a\n- [ ] b\n  - [ ] x\n", Path{1}, true},
		{"from third level", "- [ ] a\n  - [ ] b\n    - [ ] c\n", Path{0, 0, 0}, "- [ ] a\n  - [ ] b\n  - [ ] c\n", Path{0, 1}, true},
		{"top level cannot outdent", "- [ ] a\n", Path{0}, "- [ ] a\n", Path{0}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			p, ok := o.Outdent(tt.at)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestMove(t *testing.T) {
	tree := "- [ ] a\n  - [ ] x\n- [ ] b\n"
	tests := []struct {
		name     string
		in       string
		at       Path
		down     bool
		want     string
		wantPath Path
		wantOK   bool
	}{
		{"down swaps with next sibling including children", tree, Path{0}, true, "- [ ] b\n- [ ] a\n  - [ ] x\n", Path{1}, true},
		{"up swaps with previous sibling", tree, Path{1}, false, "- [ ] b\n- [ ] a\n  - [ ] x\n", Path{0}, true},
		{"last sibling cannot move down", tree, Path{1}, true, tree, Path{1}, false},
		{"first sibling cannot move up", tree, Path{0}, false, tree, Path{0}, false},
		{"only child does not leave its parent", tree, Path{0, 0}, false, tree, Path{0, 0}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			var p Path
			var ok bool
			if tt.down {
				p, ok = o.MoveDown(tt.at)
			} else {
				p, ok = o.MoveUp(tt.at)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestCut(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		at       Path
		wantCut  string
		want     string
		wantPath Path
	}{
		{"cursor goes to next item", "- [ ] a\n- [ ] b\n- [ ] c\n", Path{1}, "- [ ] b\n", "- [ ] a\n- [ ] c\n", Path{1}},
		{"cursor goes to previous item at the end", "- [ ] a\n- [ ] b\n- [ ] c\n", Path{2}, "- [ ] c\n", "- [ ] a\n- [ ] b\n", Path{1}},
		{"cuts children along", "- [ ] a\n  - [x] b\n- [ ] c\n", Path{0}, "- [ ] a\n  - [x] b\n", "- [ ] c\n", Path{0}},
		{"last child: cursor goes to next visible item", "- [ ] a\n  - [ ] b\n- [ ] c\n", Path{0, 0}, "- [ ] b\n", "- [ ] a\n- [ ] c\n", Path{1}},
		{"last visible item: cursor goes to parent", "- [ ] a\n  - [ ] b\n", Path{0, 0}, "- [ ] b\n", "- [ ] a\n", Path{0}},
		{"only item leaves no cursor", "- [ ] a\n", Path{0}, "- [ ] a\n", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			cut, p := o.Cut(tt.at)
			if got := Format(&Outline{Items: []*Item{cut}}); got != tt.wantCut {
				t.Errorf("cut = %q, want %q", got, tt.wantCut)
			}
			checkResult(t, o, p, tt.want, tt.wantPath)
		})
	}
}

func TestPastingACloneTwiceKeepsStructureAndStatus(t *testing.T) {
	o := Parse("- [ ] a\n  - [x] b\n- [ ] c\n")
	reg, _ := o.Cut(Path{0})

	o.InsertBelow(Path{0}, reg.Clone())
	o.InsertBelow(Path{0}, reg.Clone())

	want := "- [ ] c\n- [ ] a\n  - [x] b\n- [ ] a\n  - [x] b\n"
	if got := Format(o); got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
	o.Items[1].Children[0].Text = "changed"
	if reg.Children[0].Text != "b" {
		t.Error("changing a pasted copy changed the register")
	}
}

func TestLinesListsVisibleItemsInOrder(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n- [ ] c\n")

	lines := o.Lines()

	var got []Path
	for _, l := range lines {
		got = append(got, l.Path)
	}
	if want := []Path{{0}, {0, 0}, {1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
	if lines[1].Item.Text != "b" || lines[1].Level != 1 {
		t.Errorf("lines[1] = %+v, want item b at level 1", lines[1])
	}
}

func TestOutlineCloneIsIndependent(t *testing.T) {
	o := Parse("- [ ] a\n  - [x] b\n")

	c := o.Clone()
	c.Items[0].Children[0].Text = "changed"
	c.Toggle(Path{0})

	if got := Format(o); got != "- [ ] a\n  - [x] b\n" {
		t.Errorf("original changed to %q", got)
	}
}

func TestTidyBlanksPutsBlankLinesWhereParseDoes(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		build     func(o *Outline)
		wantBlank Path
	}{
		{"after the last child", "- [ ] a\n  - [ ] b\n",
			func(o *Outline) { o.InsertBelow(Path{0, 0}, &Item{Blank: true}) }, Path{1}},
		{"after the last grandchild", "- [ ] a\n  - [ ] b\n    - [ ] c\n- [ ] d\n",
			func(o *Outline) { o.InsertBelow(Path{0, 0, 0}, &Item{Blank: true}) }, Path{1}},
		{"up to the level of the item below", "- [ ] a\n  - [ ] b\n    - [ ] c\n  - [ ] d\n",
			func(o *Outline) { o.InsertBelow(Path{0, 0, 0}, &Item{Blank: true}) }, Path{0, 1}},
		{"between children it stays", "- [ ] a\n  - [ ] b\n  - [ ] c\n",
			func(o *Outline) { o.InsertBelow(Path{0, 0}, &Item{Blank: true}) }, Path{0, 1}},
		{"only blank children left", "- [ ] a\n  - [ ] b\n",
			func(o *Outline) { o.InsertAbove(Path{0, 0}, &Item{Blank: true}); o.Cut(Path{0, 1}) }, Path{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Parse(tt.in)
			tt.build(o)
			before := Format(o)

			o.TidyBlanks()

			if got := Format(o); got != before {
				t.Errorf("screen order changed:\n%s\nwant\n%s", got, before)
			}
			if it := o.At(tt.wantBlank); it == nil || !it.Blank {
				t.Errorf("no blank line at %v", tt.wantBlank)
			}
			if fresh := Parse(Format(o)); !reflect.DeepEqual(o, fresh) {
				t.Error("structure differs from reading the file back")
			}
		})
	}
}

func TestTidyBlanksReportsChange(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n\n  - [ ] c\n")
	if o.TidyBlanks() {
		t.Error("TidyBlanks on a parsed list reported a change")
	}
	o.InsertBelow(Path{0, 2}, &Item{Blank: true})
	if !o.TidyBlanks() {
		t.Error("TidyBlanks after a blank line at the end of a group reported no change")
	}
}
