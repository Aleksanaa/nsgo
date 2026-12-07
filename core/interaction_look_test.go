package core

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInteractionLookVisualOnlyPatches(t *testing.T) {
	restBg := RGB(0xffffff)
	hoverBg := RGB(0xf0f0f0)
	activeBg := RGB(0xd0d0d0)
	hoverBorder := RGB(0x007aff)

	s := NewRoot(RootOptions{})
	tr := NewTree(s, nil)
	var ref Ref
	tr.Mount(func(cx *Scope) Node {
		return View{
			Ref:     &ref,
			OnPress: func(PressEvent) {},
			Style: Style{
				Width:       Pt(100),
				Height:      Pt(40),
				Background:  restBg,
				BorderWidth: 1,
				BorderColor: RGB(0xcccccc),
				Hover: &Style{
					Background:  hoverBg,
					BorderColor: hoverBorder,
				},
				Active: &Style{
					Background: activeBg,
					Opacity:    Alpha(0.85),
				},
			},
		}
	})
	tr.Resize(Size{Width: 300, Height: 200}, Geometry{})
	b := tr.Commit()
	vs := viewStyles(b)[ref.n.id]
	if vs == nil || vs.Interaction == nil {
		t.Fatalf("expected InteractionLook on ViewStyle, got %+v", vs)
	}
	look := vs.Interaction
	if look.Hover == nil || !look.Hover.HasBackground || look.Hover.Background != hoverBg || !look.Hover.HasBorderColor || look.Hover.BorderColor != hoverBorder {
		t.Fatalf("unexpected Hover patch: %+v", look.Hover)
	}
	if look.Active == nil || !look.Active.HasBackground || look.Active.Background != activeBg || !look.Active.HasOpacity || look.Active.Opacity != 0.85 {
		t.Fatalf("unexpected Active patch: %+v", look.Active)
	}
	if look.Rest == nil || look.Rest.Background != restBg || look.Rest.BorderColor != RGB(0xcccccc) || look.Rest.Opacity != 1 {
		t.Fatalf("unexpected Rest patch: %+v", look.Rest)
	}

	// Verify immediate main-thread transitions: rest -> hover -> active -> hover -> rest.
	hovered := look.Apply(*vs, true, false)
	if hovered.Background != hoverBg || hovered.BorderColor != hoverBorder || hovered.Opacity != 1 {
		t.Fatalf("hovered look = %+v", hovered)
	}
	active := look.Apply(*vs, true, true)
	if active.Background != activeBg || active.BorderColor != hoverBorder || active.Opacity != 0.85 {
		t.Fatalf("active look = %+v", active)
	}
	backToRest := look.Apply(active, false, false)
	if backToRest.Background != restBg || backToRest.BorderColor != RGB(0xcccccc) || backToRest.Opacity != 1 {
		t.Fatalf("rest look = %+v", backToRest)
	}

	// Engine receiving EventMouseEnter keeps Rest intact so main-thread leave restores rest immediately.
	tr.Dispatch(driver.Event{Kind: driver.EventMouseEnter, ID: ref.n.id})
	b2 := tr.Commit()
	vs2 := viewStyles(b2)[ref.n.id]
	if vs2 == nil || vs2.Interaction == nil || vs2.Interaction.Rest.Background != restBg {
		t.Fatalf("expected Rest background %v preserved while hovered, got %+v", restBg, vs2)
	}
	if vs2.Interaction != look {
		t.Fatalf("expected identical InteractionLook pointer reused across hover commit")
	}
}

func TestInteractionLookSkipsLayoutDisabledAndTransition(t *testing.T) {
	s := NewRoot(RootOptions{})
	tr := NewTree(s, nil)
	var layoutRef, disabledRef, transitionRef Ref
	tr.Mount(func(cx *Scope) Node {
		return Group{
			View{
				Ref: &layoutRef,
				Style: Style{
					Width:      Pt(100),
					Height:     Pt(40),
					Background: RGB(0xffffff),
					Hover: &Style{
						Background: RGB(0xeeeeee),
						Padding:    All(8), // layout change disqualifies local patch
					},
				},
			},
			View{
				Ref:      &disabledRef,
				Disabled: func() bool { return true },
				OnPress:  func(PressEvent) {},
				Style: Style{
					Width:      Pt(100),
					Height:     Pt(40),
					Background: RGB(0xffffff),
					Hover:      &Style{Background: RGB(0xeeeeee)},
				},
			},
			View{
				Ref: &transitionRef,
				Style: Style{
					Width:      Pt(100),
					Height:     Pt(40),
					Background: RGB(0xffffff),
					Transition: Transition{Duration: 150 * time.Millisecond},
					Hover:      &Style{Background: RGB(0xeeeeee)},
				},
			},
		}
	})
	tr.Resize(Size{Width: 300, Height: 200}, Geometry{})
	b := tr.Commit()
	styles := viewStyles(b)
	if vs := styles[layoutRef.n.id]; vs != nil && vs.Interaction != nil {
		t.Fatalf("layout-changing hover must not produce InteractionLook, got %+v", vs.Interaction)
	}
	if vs := styles[disabledRef.n.id]; vs != nil && vs.Interaction != nil {
		t.Fatalf("disabled view must not produce InteractionLook, got %+v", vs.Interaction)
	}
	if vs := styles[transitionRef.n.id]; vs != nil && vs.Interaction != nil {
		t.Fatalf("transitioning view must not produce InteractionLook, got %+v", vs.Interaction)
	}
}
