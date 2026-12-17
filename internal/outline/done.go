package outline

// Toggle gives the item at p and all its descendants the opposite of the
// item's status, then updates its ancestors (see recompute).
func (o *Outline) Toggle(p Path) {
	it := o.At(p)
	if it == nil || it.Blank {
		return
	}
	setDone(it, !it.Done)
	o.recompute(p.parent())
}

func setDone(it *Item, done bool) {
	it.Done = done && !it.Blank
	for _, ch := range it.Children {
		setDone(ch, done)
	}
}

// recompute updates the status of the item at q and all its ancestors: an
// item with children is done exactly when all its children are done. Blank
// lines do not count, and an item without other children keeps its status.
func (o *Outline) recompute(q Path) {
	for ; len(q) > 0; q = q.parent() {
		it := o.At(q)
		if done, ok := childrenDone(it); ok {
			it.Done = done
		}
	}
}

// childrenDone reports whether all children of it except blank lines are
// done. ok is false if there are no such children.
func childrenDone(it *Item) (done, ok bool) {
	for _, ch := range it.Children {
		if ch.Blank {
			continue
		}
		if !ch.Done {
			return false, true
		}
		ok = true
	}
	return true, ok
}
