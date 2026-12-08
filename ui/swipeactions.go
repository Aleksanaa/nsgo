package ui

import (
	"cmp"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// SwipeSide is base.SwipeSide, which side of a SwipeActions row is revealed.
type SwipeSide = base.SwipeSide

const (
	SwipeClosed   = base.SwipeClosed
	SwipeLeading  = base.SwipeLeading
	SwipeTrailing = base.SwipeTrailing
)

// SwipeActionsGroup is base.SwipeActionsGroup, coordinating rows so at most
// one stays revealed at a time.
type SwipeActionsGroup = base.SwipeActionsGroup

// NewSwipeActionsGroup returns a group that keeps at most one SwipeActions row
// open at a time.
func NewSwipeActionsGroup() *SwipeActionsGroup { return base.NewSwipeActionsGroup() }

// SwipeActionVariant is a swipe action's look.
type SwipeActionVariant uint8

const (
	// SwipeActionNeutral is a quiet surface fill with text foreground. It is the default.
	SwipeActionNeutral SwipeActionVariant = iota
	// SwipeActionAccent fills with the accent color.
	SwipeActionAccent
	// SwipeActionSuccess fills with the success color.
	SwipeActionSuccess
	// SwipeActionWarn fills with the warning color.
	SwipeActionWarn
	// SwipeActionDanger fills with the danger color and marks the action
	// destructive so a full swipe runs it when it is first on its side.
	SwipeActionDanger
)

// SwipeAction is one action revealed behind a ui.SwipeActions row.
type SwipeAction struct {
	// Name is the stable identifier exposed to assistive technology and
	// nsgotest; Label (or LabelFunc) is used when empty.
	Name      string
	Label     string
	LabelFunc func() string
	// Icon is an optional glyph shown above Label on the revealed button
	// and before Label in the context menu.
	Icon     func() *core.SVG
	Variant  SwipeActionVariant
	Disabled bool
	// KeepOpen leaves the row revealed after pressing this action.
	KeepOpen bool
	OnPress  func()
	TestID   string
}

func (v SwipeActionVariant) colors(c Colors) (bg, fg func() core.Color) {
	switch v {
	case SwipeActionAccent:
		return c.AccentFill, c.OnAccent
	case SwipeActionSuccess:
		return c.Up, c.Background
	case SwipeActionWarn:
		return c.Warn, c.Background
	case SwipeActionDanger:
		return c.Danger, c.Background
	default:
		return c.Inset, c.Text
	}
}

// SwipeActions is base.SwipeActions in ui's look: themed action tiles with
// optional icons and labels behind a surface-backed row, full swipe for
// SwipeActionDanger (or FullSwipeLeading / FullSwipeTrailing), accessibility
// actions for VoiceOver and TalkBack, and a styled context menu on secondary
// click or long press unless NoContextMenu is set.
type SwipeActions struct {
	Leading           []SwipeAction
	LeadingFunc       func() []SwipeAction
	Trailing          []SwipeAction
	TrailingFunc      func() []SwipeAction
	Child             core.Node
	FullSwipeLeading  bool
	FullSwipeTrailing bool
	FullSwipeDisabled bool
	ActionWidth       core.Points
	Disabled          func() bool
	Open              func() SwipeSide
	OnOpenChange      func(SwipeSide)
	Group             *SwipeActionsGroup
	ResetKey          func() any
	NoContextMenu     bool
	Label             string
	LabelFunc         func() string
	TestID            string
	Style             core.Style
	// ContentStyle and ContentStyleFunc merge over the foreground row's
	// surface background.
	ContentStyle     core.Style
	ContentStyleFunc func() core.Style
}

// Render implements core.Node.
func (s SwipeActions) Render(cx *core.Scope) core.Node { return compactForms(cx, s.render) }

func (s SwipeActions) render(cx *core.Scope, compact bool) core.Node {
	colors := ColorsOf(cx)
	present := presentation(compact)
	sheet := present == base.PresentSheet
	popup, backdrop := menuSurface(cx, sheet)
	var end core.Style
	if !sheet {
		end = popupFaded
	}

	convert := func(list []SwipeAction) []base.SwipeAction {
		if len(list) == 0 {
			return nil
		}
		out := make([]base.SwipeAction, len(list))
		for i, a := range list {
			role := base.SwipeActionDefault
			if a.Variant == SwipeActionDanger {
				role = base.SwipeActionDestructive
			}
			bg, fg := a.Variant.colors(colors)
			var svg *core.SVG
			if a.Icon != nil {
				svg = a.Icon()
			}
			var kids []core.Node
			if a.Icon != nil {
				kids = append(kids, IconOf(a.Icon, 16, fg))
			}
			if a.LabelFunc != nil {
				t := Textf(a.LabelFunc, 11, Medium, fg)
				t.MaxLines = 1
				kids = append(kids, t)
			} else if a.Label != "" {
				t := Text(a.Label, 11, Medium, fg)
				t.MaxLines = 1
				kids = append(kids, t)
			}
			out[i] = base.SwipeAction{
				Name:      a.Name,
				Label:     a.Label,
				LabelFunc: a.LabelFunc,
				Icon:      svg,
				Role:      role,
				Disabled:  a.Disabled,
				KeepOpen:  a.KeepOpen,
				OnPress:   a.OnPress,
				TestID:    a.TestID,
				Content: core.View{
					Style: core.Style{
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Gap:            4,
						Padding:        core.Symmetric(0, 8),
					},
					Children: kids,
				},
				StyleFunc: func() core.Style {
					fill := bg()
					hover := Mix(fill, Black(1), 0.10)
					pressed := Mix(fill, Black(1), 0.20)
					return core.Style{
						Background:   fill,
						Hover:        &core.Style{Background: hover},
						Active:       &core.Style{Background: pressed},
						FocusVisible: FocusRing(cx, -2),
					}
				},
			}
		}
		return out
	}

	var lead, trail []base.SwipeAction
	var leadFn, trailFn func() []base.SwipeAction
	if s.LeadingFunc != nil {
		leadFn = func() []base.SwipeAction { return convert(s.LeadingFunc()) }
	} else {
		lead = convert(s.Leading)
	}
	if s.TrailingFunc != nil {
		trailFn = func() []base.SwipeAction { return convert(s.TrailingFunc()) }
	} else {
		trail = convert(s.Trailing)
	}

	contentStyleFn := func() core.Style {
		st := core.Style{Background: colors.Surface()}.Merge(s.ContentStyle)
		if s.ContentStyleFunc != nil {
			st = st.Merge(s.ContentStyleFunc())
		}
		return st
	}

	return base.SwipeActions{
		Leading:            lead,
		LeadingFunc:        leadFn,
		Trailing:           trail,
		TrailingFunc:       trailFn,
		Child:              s.Child,
		FullSwipeLeading:   s.FullSwipeLeading,
		FullSwipeTrailing:  s.FullSwipeTrailing,
		FullSwipeDisabled:  s.FullSwipeDisabled,
		ActionWidth:        s.ActionWidth,
		Disabled:           s.Disabled,
		Open:               s.Open,
		OnOpenChange:       s.OnOpenChange,
		Group:              s.Group,
		ResetKey:           s.ResetKey,
		NoContextMenu:      s.NoContextMenu,
		MenuPresentation:   present,
		MenuPopupStyleFunc: popup,
		MenuBackdropStyle:  backdrop,
		MenuEndingStyle:    end,
		RenderMenuItem: func(_ *core.Scope, _ base.SwipeSide, act base.SwipeAction) core.Node {
			variant := MenuItemDefault
			if act.Role == base.SwipeActionDestructive {
				variant = MenuItemDanger
			}
			var iconFn func() *core.SVG
			if act.Icon != nil {
				svg := act.Icon
				iconFn = func() *core.SVG { return svg }
			}
			return MenuItem{
				Text:     cmp.Or(act.Label, act.Name),
				TextFunc: act.LabelFunc,
				Icon:     iconFn,
				Variant:  variant,
				OnSelect: act.OnPress,
			}
		},
		Label:            s.Label,
		LabelFunc:        s.LabelFunc,
		TestID:           s.TestID,
		Style:            s.Style,
		ContentStyleFunc: contentStyleFn,
	}
}
