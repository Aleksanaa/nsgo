package core

import "slices"

// peerMarked reports whether n can supply sibling states through its classes.
func (n *node) peerMarked() bool {
	return n.cls != nil && len(n.cls.list.peers) > 0
}

// peerSeen holds one distinct (state bits, data attributes) combination observed on a preceding peer sibling, deduplicated during a parent walk so matching peer-* classes across N siblings stays O(N) instead of O(N^2).
type peerSeen struct {
	states uint16
	data   []string
}

type peerWalk struct {
	parent *node
	seen   map[string][]peerSeen
}

func (w *peerWalk) reset(p *node) {
	w.parent = p
	clear(w.seen)
}

func (w *peerWalk) record(t *Tree, k *node) {
	if !k.peerMarked() {
		return
	}
	shown := t.sharedStates(k)
	var states uint16
	for s, on := range shown.on {
		if on {
			states |= classStates[s]
		}
	}
	if w.seen == nil {
		w.seen = make(map[string][]peerSeen, 4)
	}
	for _, name := range k.cls.list.peers {
		entries := w.seen[name]
		dup := false
		for _, e := range entries {
			if e.states == states && slices.Equal(e.data, shown.data) {
				dup = true
				break
			}
		}
		if !dup {
			w.seen[name] = append(entries, peerSeen{states: states, data: shown.data})
		}
	}
}

func (w *peerWalk) matches(cond classPeer) bool {
	for _, e := range w.seen[cond.name] {
		if e.states&cond.states == cond.states && e.states&cond.notStates == 0 &&
			(cond.data == "" || slices.Contains(e.data, cond.data)) {
			return true
		}
	}
	return false
}

// matchesPeer follows CSS's subsequent-sibling combinator: any matching preceding sibling suffices, without looking inside it or past the parent.
func (t *Tree) matchesPeer(n *node, cond classPeer) bool {
	p := n.nativeParent()
	if p == nil {
		return false
	}
	if t.peerScan != nil && t.peerScan.parent == p {
		return t.peerScan.matches(cond)
	}
	kids := p.flatChildren()
	i := slices.Index(kids, n)
	if i < 0 {
		return false
	}
	for _, k := range kids[:i] {
		if !k.peerMarked() || !slices.Contains(k.cls.list.peers, cond.name) {
			continue
		}
		shown := t.sharedStates(k)
		var states uint16
		for s, on := range shown.on {
			if on {
				states |= classStates[s]
			}
		}
		if states&cond.states == cond.states && states&cond.notStates == 0 &&
			(cond.data == "" || slices.Contains(shown.data, cond.data)) {
			return true
		}
	}
	return false
}

func (t *Tree) queuePeerSiblings(n *node) {
	if n.peerMarked() {
		t.queuePeerParent(n.nativeParent())
	}
}

// queuePeerParent coalesces changes until the next resolve. A parent is visited once even when several peers change in the same reactive turn.
func (t *Tree) queuePeerParent(p *node) {
	if !t.peerStyled || p == nil || t.refreshingPeers {
		return
	}
	if t.peerParents == nil {
		t.peerParents = make(map[*node]struct{})
	}
	t.peerParents[p] = struct{}{}
	p.flags |= flagPeerQueued
	t.changed = true
}

func (t *Tree) updatePeerStyles() {
	if !tailwindEnabled || len(t.peerParents) == 0 {
		return
	}
	t.refreshingPeers = true
	var walk peerWalk
	t.peerScan = &walk
	defer func() {
		t.peerScan = nil
		t.refreshingPeers = false
	}()
	for p := range t.peerParents {
		delete(t.peerParents, p)
		p.flags &^= flagPeerQueued
		if p.deleted {
			continue
		}
		walk.reset(p)
		for _, k := range p.flatChildren() {
			if k.cls != nil && k.cls.list.peerDependent {
				t.resolveClasses(k)
				if t.restyle(k) {
					t.markLayout(k)
				}
			}
			if k.peerMarked() {
				walk.record(t, k)
			}
		}
	}
}
