package outline

// Toggle gives the item at p and all its descendants the opposite of the
// item's status, then updates its ancestors (see recompute).
func (o *Outline) Toggle(p Path) {
	it := o.At(p)
	if it == nil {
		return
	}
	setDone(it, !it.Done)
	o.recompute(p.parent())
}

func setDone(it *Item, done bool) {
	it.Done = done
	for _, ch := range it.Children {
		setDone(ch, done)
	}
}

// recompute updates the status of the item at q and all its ancestors: an
// item with children is done exactly when all its children are done. An item
// without children keeps its status.
func (o *Outline) recompute(q Path) {
	for ; len(q) > 0; q = q.parent() {
		it := o.At(q)
		if len(it.Children) == 0 {
			continue
		}
		it.Done = true
		for _, ch := range it.Children {
			if !ch.Done {
				it.Done = false
				break
			}
		}
	}
}
