package outline

import "slices"

// InsertBelow inserts it directly below the item at p: as its first child if
// that item has children, otherwise as its next sibling. In an empty list it
// becomes the first item. It returns the path of it.
func (o *Outline) InsertBelow(p Path, it *Item) Path {
	cur := o.At(p)
	if cur == nil {
		o.Items = slices.Insert(o.Items, 0, it)
		return Path{0}
	}
	if len(cur.Children) > 0 {
		cur.Children = slices.Insert(cur.Children, 0, it)
		o.recompute(p)
		return p.child(0)
	}
	list := o.list(p.parent())
	*list = slices.Insert(*list, p.index()+1, it)
	o.recompute(p.parent())
	return p.sibling(p.index() + 1)
}

// InsertAbove inserts it as the previous sibling of the item at p. In an
// empty list it becomes the first item. It returns the path of it.
func (o *Outline) InsertAbove(p Path, it *Item) Path {
	if o.At(p) == nil {
		o.Items = slices.Insert(o.Items, 0, it)
		return Path{0}
	}
	list := o.list(p.parent())
	*list = slices.Insert(*list, p.index(), it)
	o.recompute(p.parent())
	return p.sibling(p.index())
}

// Indent makes the item at p (with its children) the last child of its
// previous sibling that is not a blank line. Blank lines directly above the
// item move along, so the screen keeps its order. Without such a sibling, or
// for a blank line itself, nothing happens.
func (o *Outline) Indent(p Path) (Path, bool) {
	if it := o.At(p); it == nil || it.Blank {
		return p, false
	}
	list := o.list(p.parent())
	i := p.index()
	j := i - 1
	for j >= 0 && (*list)[j].Blank {
		j--
	}
	if j < 0 {
		return p, false
	}
	prev := (*list)[j]
	moved := slices.Clone((*list)[j+1 : i+1])
	*list = slices.Delete(*list, j+1, i+1)
	prev.Children = append(prev.Children, moved...)
	o.recompute(p.sibling(j))
	return p.sibling(j).child(len(prev.Children) - 1), true
}

// Outdent makes the item at p (with its children) the next sibling of its
// parent. Siblings below it stay with the old parent. At the top level
// nothing happens.
func (o *Outline) Outdent(p Path) (Path, bool) {
	if o.At(p) == nil || len(p) < 2 {
		return p, false
	}
	parent := p.parent()
	list := o.list(parent)
	it := (*list)[p.index()]
	*list = slices.Delete(*list, p.index(), p.index()+1)
	outer := o.list(parent.parent())
	*outer = slices.Insert(*outer, parent.index()+1, it)
	o.recompute(parent)
	return parent.sibling(parent.index() + 1), true
}

// MoveUp swaps the item at p with its previous sibling.
func (o *Outline) MoveUp(p Path) (Path, bool) { return o.swap(p, -1) }

// MoveDown swaps the item at p with its next sibling.
func (o *Outline) MoveDown(p Path) (Path, bool) { return o.swap(p, +1) }

func (o *Outline) swap(p Path, delta int) (Path, bool) {
	if o.At(p) == nil {
		return p, false
	}
	list := *o.list(p.parent())
	i, j := p.index(), p.index()+delta
	if j < 0 || j >= len(list) {
		return p, false
	}
	list[i], list[j] = list[j], list[i]
	return p.sibling(j), true
}

// Cut removes the item at p, with its children, from the list. The returned
// cursor points at the item now on the same row, or at the last row if the
// cut item was at the bottom. In an empty list the cursor is nil.
func (o *Outline) Cut(p Path) (*Item, Path) {
	it := o.At(p)
	if it == nil {
		return nil, p
	}
	row := slices.IndexFunc(o.Lines(), func(l Line) bool { return slices.Equal(l.Path, p) })
	list := o.list(p.parent())
	*list = slices.Delete(*list, p.index(), p.index()+1)
	o.recompute(p.parent())
	lines := o.Lines()
	if len(lines) == 0 {
		return it, nil
	}
	return it, lines[min(row, len(lines)-1)].Path
}

// TidyBlanks puts blank lines where Parse would put them: a blank line belongs
// to the item below it, so blank lines at the end of a group move up to the
// level of the item that follows the group, or to the top level. The order on
// screen stays the same. It reports whether anything moved.
func (o *Outline) TidyBlanks() bool {
	var moved bool
	o.Items, moved = tidy(o.Items)
	return moved
}

// tidy moves the blank lines at the end of the children of each item in
// items to just after that item, deepest level first, and returns items.
func tidy(items []*Item) ([]*Item, bool) {
	moved := false
	for i := 0; i < len(items); i++ {
		it := items[i]
		if len(it.Children) == 0 {
			continue
		}
		var m bool
		it.Children, m = tidy(it.Children)
		moved = moved || m
		n := len(it.Children)
		for n > 0 && it.Children[n-1].Blank {
			n--
		}
		if n == len(it.Children) {
			continue
		}
		trailing := it.Children[n:]
		items = slices.Insert(items, i+1, trailing...)
		i += len(trailing)
		it.Children = slices.Clip(it.Children[:n])
		if n == 0 {
			it.Children = nil
		}
		moved = true
	}
	return items, moved
}
