package core

import (
	"testing"
)

func TestViewScrollTargetResolvesTracksAndClears(t *testing.T) {
	first, second, plain := new(Ref), new(Ref), new(Ref)
	var target *Signal[*Ref]
	var showSecond *Signal[bool]
	var hideFirst *Signal[bool]
	h := newHost(t, Size{Width: 300, Height: 300}, func(cx *Scope) Node {
		target = NewSignal(cx, first)
		showSecond = NewSignal(cx, true)
		hideFirst = NewSignal(cx, false)
		return View{Children: []Node{
			Scroll{
				TestID: "first",
				Ref:    first,
				StyleFunc: func() Style {
					if hideFirst.Get() {
						return Style{Display: DisplayNone}
					}
					return Style{Height: Pt(100)}
				},
			},
			Show{
				When: showSecond.Get,
				Then: func(*Scope) Node {
					return Scroll{TestID: "second", Ref: second, Style: Style{Height: Pt(100)}}
				},
			},
			View{TestID: "plain", Ref: plain, Style: Style{Height: Pt(20)}},
			View{TestID: "overlay", ScrollTarget: target.Get, Style: Style{Height: Pt(40)}},
		}}
	})
	h.commit()
	overlay := h.find("overlay")
	if got, want := overlay.sent.props.ScrollTarget, first.n.id; got != want {
		t.Fatalf("initial ScrollTarget = %d, want %d", got, want)
	}

	// Hiding the target clears ScrollTarget so hidden scroll views cannot be driven.
	hideFirst.Set(true)
	h.commit()
	if got := overlay.sent.props.ScrollTarget; got != 0 {
		t.Fatalf("hidden target ScrollTarget = %d, want 0", got)
	}
	hideFirst.Set(false)
	h.commit()
	if got, want := overlay.sent.props.ScrollTarget, first.n.id; got != want {
		t.Fatalf("restored target ScrollTarget = %d, want %d", got, want)
	}

	// Switching the signal retargets the view.
	target.Set(second)
	h.commit()
	if got, want := overlay.sent.props.ScrollTarget, second.n.id; got != want {
		t.Fatalf("switched ScrollTarget = %d, want %d", got, want)
	}

	// Unmounting the target clears ScrollTarget.
	showSecond.Set(false)
	h.commit()
	if got := overlay.sent.props.ScrollTarget; got != 0 {
		t.Fatalf("unmounted target ScrollTarget = %d, want 0", got)
	}

	// Non-scroll views and nil clear ScrollTarget.
	target.Set(plain)
	h.commit()
	if got := overlay.sent.props.ScrollTarget; got != 0 {
		t.Fatalf("non-scroll ScrollTarget = %d, want 0", got)
	}
	target.Set(nil)
	h.commit()
	if got := overlay.sent.props.ScrollTarget; got != 0 {
		t.Fatalf("nil ScrollTarget = %d, want 0", got)
	}
}

func TestViewScrollTargetRespectsConfinementAndModal(t *testing.T) {
	scrollRef := new(Ref)
	foreign := new(Ref)
	other := newHost(t, Size{Width: 100, Height: 100}, func(*Scope) Node {
		return Scroll{Ref: foreign, Style: Style{Height: Pt(100)}}
	})
	other.commit()
	h := newHost(t, Size{Width: 300, Height: 300}, func(*Scope) Node {
		return View{Children: []Node{
			Scroll{TestID: "behind", Ref: scrollRef, Style: Style{Height: Pt(200)}},
			View{TestID: "foreign", ScrollTarget: func() *Ref { return foreign }, Style: Style{Height: Pt(40)}},
			Func(func(cx *Scope) Node {
				cx.Confine()
				return View{TestID: "confined", ScrollTarget: func() *Ref { return scrollRef }, Style: Style{Height: Pt(40)}}
			}),
			Modal{Children: []Node{
				View{TestID: "modal-overlay", ScrollTarget: func() *Ref { return scrollRef }, Style: Style{Height: Pt(40)}},
			}},
		}}
	})
	h.commit()
	if got := h.find("foreign").sent.props.ScrollTarget; got != 0 {
		t.Fatalf("foreign ScrollTarget crossed surfaces = %d, want 0", got)
	}
	if got := h.find("confined").sent.props.ScrollTarget; got != 0 {
		t.Fatalf("confined ScrollTarget crossed confinement = %d, want 0", got)
	}
	if got := h.find("modal-overlay").sent.props.ScrollTarget; got != 0 {
		t.Fatalf("modal ScrollTarget reached below modal = %d, want 0", got)
	}
}
