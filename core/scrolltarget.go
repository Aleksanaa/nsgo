package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// bindScrollTarget registers n as handing scrolls to the scroll view returned
// by target, re-evaluating whenever signals target reads change and resolving
// the target Ref's live NodeID at every commit.
func (t *Tree) bindScrollTarget(cx *Scope, n *node, target func() *Ref) {
	t.scrollTargets = append(t.scrollTargets, n)
	cx.renderEffect(func() {
		n.ownExtra().scrollTarget = target()
		t.touch(n)
	})
}

// updateScrollTargets resolves each registered View.ScrollTarget Ref to the
// live visible scroll view's NodeID in the same surface and confinement scope.
func (t *Tree) updateScrollTargets() {
	if len(t.scrollTargets) == 0 {
		return
	}
	live := t.scrollTargets[:0]
	for _, n := range t.scrollTargets {
		if n.deleted {
			continue
		}
		live = append(live, n)
		var want driver.NodeID
		if ref := n.scrollTarget; ref != nil && ref.t == t && t.labelMounted(ref.n) &&
			ref.n.kind == driver.KindScroll && ref.n != n && !ref.n.hidden &&
			labelVisible(ref.n) && t.labelActive(ref.n) && confinement(n.owner) == confinement(ref.n.owner) {
			want = ref.n.id
		}
		if n.props.ScrollTarget != want {
			n.ownProps().ScrollTarget = want
			t.touch(n)
		}
	}
	clear(t.scrollTargets[len(live):])
	t.scrollTargets = live
}
