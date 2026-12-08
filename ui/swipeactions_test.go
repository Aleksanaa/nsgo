package ui_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestSwipeActionsStyledAndContextMenu(t *testing.T) {
	var items *core.Signal[[]string]
	var archived []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		items = core.NewSignalFunc(cx, []string{"invoice.pdf", "slides.key", "video.mp4"}, slices.Equal)
		group := ui.NewSwipeActionsGroup()
		colors := ui.ColorsOf(cx)
		return core.List{
			Style:         core.Style{Height: core.Pt(240)},
			EstimatedSize: 48,
			Count:         func() int { return len(items.Get()) },
			Key:           func(i int) any { return items.Get()[i] },
			Row: func(cx *core.Scope, row core.ListRow) core.Node {
				name := func() string {
					list := items.Get()
					if i := row.Index(); i >= 0 && i < len(list) {
						return list[i]
					}
					return ""
				}
				return ui.SwipeActions{
					Group:    group,
					ResetKey: func() any { return name() },
					LeadingFunc: func() []ui.SwipeAction {
						cur := name()
						if cur == "" {
							return nil
						}
						return []ui.SwipeAction{{
							Label:   "Archive",
							Icon:    lucide.Archive,
							Variant: ui.SwipeActionSuccess,
							OnPress: func() { archived = append(archived, cur) },
						}}
					},
					TrailingFunc: func() []ui.SwipeAction {
						cur := name()
						if cur == "" {
							return nil
						}
						return []ui.SwipeAction{{
							Label:   "Delete",
							Icon:    lucide.Trash,
							Variant: ui.SwipeActionDanger,
							OnPress: func() {
								items.Update(func(list []string) []string {
									return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == cur })
								})
							},
						}}
					},
					Child: core.View{
						Style:    core.Style{Height: core.Pt(48), Padding: core.Symmetric(0, 14), JustifyContent: core.JustifyCenter},
						Children: []core.Node{ui.Textf(name, 13, ui.Regular, colors.Text)},
					},
				}
			},
		}
	}, nsgotest.Idiom(core.IdiomDesktop))

	// Swipe right to archive invoice.pdf.
	app.SwipeAction("text:invoice.pdf", "Archive")
	if !slices.Equal(archived, []string{"invoice.pdf"}) {
		t.Fatalf("archived = %v, want [invoice.pdf]", archived)
	}

	// SwipeAction Delete removes slides.key.
	app.SwipeAction("text:slides.key", "Delete")
	if app.Exists("text:slides.key") {
		t.Fatal("slides.key still visible after SwipeAction Delete")
	}

	// Right-click opens styled context menu and deletes video.mp4.
	app.RightClick("text:video.mp4")
	app.Press("role:menuitem Delete")
	if app.Exists("text:video.mp4") {
		t.Fatal("video.mp4 still visible after context menu Delete")
	}
	if !slices.Equal(items.Get(), []string{"invoice.pdf"}) {
		t.Fatalf("remaining items = %v, want [invoice.pdf]", items.Get())
	}
}
