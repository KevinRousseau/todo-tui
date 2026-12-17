package outline

import "testing"

func checkFormat(t *testing.T, o *Outline, want string) {
	t.Helper()
	if got := Format(o); got != want {
		t.Errorf("outline =\n%s\nwant\n%s", got, want)
	}
}

func TestToggleParentChecksAllChildren(t *testing.T) {
	o := Parse("- [ ] groceries\n  - [ ] milk\n  - [x] bread\n")

	o.Toggle(Path{0})

	checkFormat(t, o, "- [x] groceries\n  - [x] milk\n  - [x] bread\n")
}

func TestToggleDoneParentReopensAllDescendants(t *testing.T) {
	o := Parse("- [x] a\n  - [x] b\n    - [x] c\n")

	o.Toggle(Path{0})

	checkFormat(t, o, "- [ ] a\n  - [ ] b\n    - [ ] c\n")
}

func TestToggleLeafWithoutParent(t *testing.T) {
	o := Parse("- [ ] a\n")

	o.Toggle(Path{0})

	checkFormat(t, o, "- [x] a\n")
}

func TestCheckingLastOpenChildChecksAncestors(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n    - [x] c\n    - [ ] d\n")

	o.Toggle(Path{0, 0, 1})

	checkFormat(t, o, "- [x] a\n  - [x] b\n    - [x] c\n    - [x] d\n")
}

func TestReopeningChildReopensAncestors(t *testing.T) {
	o := Parse("- [x] a\n  - [x] b\n    - [x] c\n")

	o.Toggle(Path{0, 0, 0})

	checkFormat(t, o, "- [ ] a\n  - [ ] b\n    - [ ] c\n")
}

func TestInsertingOpenChildReopensDoneParent(t *testing.T) {
	o := Parse("- [x] a\n  - [x] b\n")

	o.InsertBelow(Path{0}, &Item{Text: "new"})

	checkFormat(t, o, "- [ ] a\n  - [ ] new\n  - [x] b\n")
}

func TestInsertingDoneChildNextToDoneChildrenChecksParent(t *testing.T) {
	o := Parse("- [ ] a\n  - [x] b\n- [x] c\n")
	reg, _ := o.Cut(Path{1})

	o.InsertBelow(Path{0}, reg)

	checkFormat(t, o, "- [x] a\n  - [x] c\n  - [x] b\n")
}

func TestCuttingLastOpenChildChecksParent(t *testing.T) {
	o := Parse("- [ ] a\n  - [x] b\n  - [ ] c\n")

	o.Cut(Path{0, 1})

	checkFormat(t, o, "- [x] a\n  - [x] b\n")
}

func TestCuttingOnlyChildKeepsParentStatus(t *testing.T) {
	for _, in := range []string{"- [ ] a\n  - [ ] b\n", "- [x] a\n  - [x] b\n"} {
		o := Parse(in)
		want := in[:len("- [ ] a\n")]

		o.Cut(Path{0, 0})

		checkFormat(t, o, want)
	}
}

func TestIndentingOpenItemUnderDoneItemReopensIt(t *testing.T) {
	o := Parse("- [x] a\n- [ ] b\n")

	o.Indent(Path{1})

	checkFormat(t, o, "- [ ] a\n  - [ ] b\n")
}

func TestOutdentingOnlyOpenChildChecksOldParent(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n  - [x] c\n")

	o.Outdent(Path{0, 0})

	checkFormat(t, o, "- [x] a\n  - [x] c\n- [ ] b\n")
}

func TestParseDoesNotRecompute(t *testing.T) {
	in := "- [ ] a\n  - [x] b\n- [x] c\n  - [ ] d\n"

	checkFormat(t, Parse(in), in)
}

func TestBlankLinesDoNotCountForDone(t *testing.T) {
	o := Parse("- [ ] a\n  - [ ] b\n\n  - [ ] c\n")

	o.Toggle(Path{0, 0})
	o.Toggle(Path{0, 2})

	checkFormat(t, o, "- [x] a\n  - [x] b\n\n  - [x] c\n")
	if o.At(Path{0, 1}).Done {
		t.Error("blank line became done")
	}
}

func TestParentWithOnlyBlankChildrenKeepsStatus(t *testing.T) {
	o := Parse("- [x] a\n- [ ] b\n")
	o.Items[0].Children = []*Item{{Blank: true}}
	o.Items[1].Children = []*Item{{Blank: true}}

	o.Toggle(Path{0})
	o.Toggle(Path{1})

	if o.Items[0].Done || !o.Items[1].Done {
		t.Errorf("done = %v, %v; want false, true", o.Items[0].Done, o.Items[1].Done)
	}
}

func TestToggleBlankLineDoesNothing(t *testing.T) {
	o := Parse("- [ ] a\n\n- [ ] b\n")

	o.Toggle(Path{1})

	checkFormat(t, o, "- [ ] a\n\n- [ ] b\n")
	if o.At(Path{1}).Done {
		t.Error("blank line became done")
	}
}
