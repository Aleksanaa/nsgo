package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScreenHeaderSearch(t *testing.T) {
	var (
		query       *Signal[string]
		placeholder *Signal[string]
		scopes      *Signal[[]string]
		scopeIdx    *Signal[int]
		changes     []string
		submits     []string
		cancels     int
		scopeEvents []int
	)
	h := newPhone(t, phone, func(cx *Scope) Node {
		query = NewSignal(cx, "")
		placeholder = NewSignal(cx, "Search mail")
		scopes = NewSignalFunc(cx, []string{"All", "Unread"}, nil)
		scopeIdx = NewSignal(cx, 0)
		return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
			Screen{
				Title:            "Inbox",
				TestID:           "inbox",
				HeaderLargeTitle: true,
				Search: &HeaderSearch{
					TextFunc:          query.Get,
					PlaceholderFunc:   placeholder.Get,
					HideWhenScrolling: true,
					ScopesFunc:        scopes.Get,
					SelectedScopeFunc: scopeIdx.Get,
					TestID:            "inbox-search",
					OnChange: func(s string) {
						changes = append(changes, s)
						query.Set(s)
					},
					OnSubmit: func(s string) {
						submits = append(submits, s)
					},
					OnCancel: func() {
						cancels++
					},
					OnScopeChange: func(i int) {
						scopeEvents = append(scopeEvents, i)
						scopeIdx.Set(i)
					},
				},
				Children: []Node{View{Style: Style{FlexGrow: 1}}},
			},
		}}
	})

	b := h.commit()
	inbox := h.find("inbox")
	cfg, ok := screenItems(b)[inbox.id]
	if !ok || cfg.Search == nil {
		t.Fatalf("ItemScreen missing Search: %+v", cfg)
	}
	if cfg.Search.Placeholder != "Search mail" || !cfg.Search.HideWhenScrolling ||
		!slices.Equal(cfg.Search.Scopes, []string{"All", "Unread"}) || cfg.Search.SelectedScope != 0 ||
		cfg.Search.TestID != "inbox-search" {
		t.Fatalf("initial Search = %+v", cfg.Search)
	}

	// Typing dispatches ScreenSearchChange -> OnChange -> re-emits updated ItemScreen.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScreenSearch, ID: inbox.id, Index: driver.ScreenSearchChange, Text: "invoice"})
	b = h.commit()
	if !slices.Equal(changes, []string{"invoice"}) || query.GetUntracked() != "invoice" {
		t.Fatalf("changes = %v, query = %q", changes, query.GetUntracked())
	}
	if got := screenItems(b)[inbox.id].Search; got == nil || got.Text != "invoice" {
		t.Fatalf("after change, Search = %+v", got)
	}

	// Submit dispatches ScreenSearchSubmit -> OnSubmit.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScreenSearch, ID: inbox.id, Index: driver.ScreenSearchSubmit, Text: "invoice"})
	h.commit()
	if !slices.Equal(submits, []string{"invoice"}) {
		t.Fatalf("submits = %v, want [invoice]", submits)
	}

	// Scope switch dispatches ScreenSearchScope -> OnScopeChange; out-of-range is ignored.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScreenSearch, ID: inbox.id, Index: driver.ScreenSearchScope, Count: 99})
	h.tree.Dispatch(driver.Event{Kind: driver.EventScreenSearch, ID: inbox.id, Index: driver.ScreenSearchScope, Count: 1})
	b = h.commit()
	if !slices.Equal(scopeEvents, []int{1}) || scopeIdx.GetUntracked() != 1 {
		t.Fatalf("scopeEvents = %v, scopeIdx = %d", scopeEvents, scopeIdx.GetUntracked())
	}
	if got := screenItems(b)[inbox.id].Search; got == nil || got.SelectedScope != 1 {
		t.Fatalf("after scope switch, Search = %+v", got)
	}

	// Cancel clears non-empty text via OnChange("") and calls OnCancel.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScreenSearch, ID: inbox.id, Index: driver.ScreenSearchCancel})
	b = h.commit()
	if cancels != 1 || query.GetUntracked() != "" || !slices.Equal(changes, []string{"invoice", ""}) {
		t.Fatalf("after cancel: cancels=%d query=%q changes=%v", cancels, query.GetUntracked(), changes)
	}
	if got := screenItems(b)[inbox.id].Search; got == nil || got.Text != "" {
		t.Fatalf("after cancel, Search = %+v", got)
	}

	// Reactive placeholder and scopes updates re-emit ItemScreen.
	placeholder.Set("Filter messages")
	scopes.Set([]string{"All", "Unread", "Flagged"})
	b = h.commit()
	if got := screenItems(b)[inbox.id].Search; got == nil || got.Placeholder != "Filter messages" ||
		!slices.Equal(got.Scopes, []string{"All", "Unread", "Flagged"}) {
		t.Fatalf("after reactive updates, Search = %+v", got)
	}
}

func TestScreenHeaderSearchEmitsOnDesktopWithoutMobileBar(t *testing.T) {
	h := newHost(t, Size{Width: 400, Height: 300}, func(cx *Scope) Node {
		return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
			Screen{
				Title:  "Docs",
				TestID: "docs",
				Header: View{TestID: "bar", Style: Style{Height: Pt(44)}},
				Search: &HeaderSearch{Placeholder: "Find doc"},
				Children: []Node{
					View{TestID: "body", Style: Style{FlexGrow: 1}},
				},
			},
		}}
	})
	b := h.commit()
	docs := h.find("docs")
	cfg, ok := screenItems(b)[docs.id]
	if !ok || cfg.Search == nil || cfg.Search.Placeholder != "Find doc" {
		t.Fatalf("desktop Screen with Search did not emit ItemScreen: %+v", cfg)
	}
	// Non-native layout still places body directly under Header without mobile overlay padding.
	if got := h.find("body").frame.Origin.Y; got != 44 {
		t.Fatalf("body Y = %v, want 44", got)
	}
}
