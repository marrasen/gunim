package widget

import (
	"iter"

	"github.com/marrasen/gunim"
)

// builtKids are the children a node brought into the tree in its layout, with [gunim.Children.Build]. That layout's
// Children leave them out until the next, so a node that finds its children there lays these out and places them
// from here, in the layout that brings them: else their first frame paints them unplaced, at the node's corner, and
// the next moves them to their place.
type builtKids struct{ kids []gunim.Child }

// reset forgets the children built in the layout before, at the start of the next.
func (b *builtKids) reset() { b.kids = b.kids[:0] }

// build brings n into the tree as kids' last child, and keeps the child.
func (b *builtKids) build(kids gunim.Children, n gunim.Node) { b.kids = append(b.kids, kids.Build(n)) }

// buildAt brings n into the tree at i among kids, and keeps the child.
func (b *builtKids) buildAt(kids gunim.Children, i int, n gunim.Node) {
	b.kids = append(b.kids, kids.BuildAt(i, n))
}

// of is n among kids, or as it was built in this layout, or an empty child.
func (b *builtKids) of(kids gunim.Children, n gunim.Node) gunim.Child {
	if k := kids.Of(n); k.Node() != nil {
		return k
	}
	for _, k := range b.kids {
		if k.Node() == n {
			return k
		}
	}
	return gunim.Child{}
}

// all ranges over kids and then over those built in this layout, built at the end, as [gunim.Children.Build] puts
// them.
func (b *builtKids) all(kids gunim.Children) iter.Seq[gunim.Child] {
	return func(yield func(gunim.Child) bool) {
		for k := range kids.All {
			if !yield(k) {
				return
			}
		}
		for _, k := range b.kids {
			if kids.Of(k.Node()).Node() == nil && !yield(k) {
				return
			}
		}
	}
}
