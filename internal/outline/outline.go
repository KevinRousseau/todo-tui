// Package outline holds the todo list as a tree, the operations on it, and
// its markdown encoding. It does no I/O.
package outline

// Item is one line in the list, with its children.
type Item struct {
	Text     string
	Done     bool
	Children []*Item

	// Blank marks an empty line that only adds space between items. It has
	// no text, is never done and has no children.
	Blank bool
}

// Outline is the whole list.
type Outline struct {
	Items []*Item
}

// Path points at an item by its index on each level, starting at the root.
// Path{1, 0} is the first child of the second item.
type Path []int

// parent returns the path of the parent; empty for a top-level item.
func (p Path) parent() Path { return p[: len(p)-1 : len(p)-1] }

// index returns the position of the item among its siblings.
func (p Path) index() int { return p[len(p)-1] }

// child returns the path of the i-th child. The result shares no memory with p.
func (p Path) child(i int) Path {
	q := make(Path, len(p), len(p)+1)
	copy(q, p)
	return append(q, i)
}

// sibling returns the path of the sibling at position i.
func (p Path) sibling(i int) Path { return p.parent().child(i) }

// At returns the item at p, or nil if p does not exist.
func (o *Outline) At(p Path) *Item {
	items := o.Items
	var it *Item
	for _, i := range p {
		if i < 0 || i >= len(items) {
			return nil
		}
		it = items[i]
		items = it.Children
	}
	return it
}

// list returns the slice holding the children of parent; for an empty path
// that is the top level.
func (o *Outline) list(parent Path) *[]*Item {
	if len(parent) == 0 {
		return &o.Items
	}
	return &o.At(parent).Children
}

// Clone returns a deep copy of the list.
func (o *Outline) Clone() *Outline {
	c := &Outline{}
	for _, it := range o.Items {
		c.Items = append(c.Items, it.Clone())
	}
	return c
}

// Clone returns a deep copy of the item and its children.
func (it *Item) Clone() *Item {
	c := &Item{Text: it.Text, Done: it.Done, Blank: it.Blank}
	for _, ch := range it.Children {
		c.Children = append(c.Children, ch.Clone())
	}
	return c
}

// Line is one row as shown on screen.
type Line struct {
	Item  *Item
	Path  Path
	Level int
}

// Lines returns all items in display order.
func (o *Outline) Lines() []Line {
	var lines []Line
	var walk func(items []*Item, parent Path)
	walk = func(items []*Item, parent Path) {
		for i, it := range items {
			p := parent.child(i)
			lines = append(lines, Line{Item: it, Path: p, Level: len(p) - 1})
			walk(it.Children, p)
		}
	}
	walk(o.Items, nil)
	return lines
}
