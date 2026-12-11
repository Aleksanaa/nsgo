//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestActiveScreenSearchSelection(t *testing.T) {
	hiddenStyle := driver.DefaultViewStyle
	hiddenStyle.Hidden = true

	root := &view{id: 1}
	inbox := &view{
		id:           2,
		up:           root,
		hasScreen:    true,
		screenSearch: &driver.ScreenSearchConfig{Placeholder: "Search inbox", Scopes: []string{"All", "Unread"}},
	}
	detail := &view{
		id:        3,
		up:        root,
		hasScreen: true,
	}
	views := []*view{nil, root, inbox, detail}

	// Both visible: inbox carries search, detail does not -> inbox is active.
	if id, cfg := activeScreenSearch(views); id != 2 || cfg == nil || cfg.Placeholder != "Search inbox" {
		t.Fatalf("visible inbox: got (%d, %+v), want (2, Search inbox)", id, cfg)
	}

	// Pushing detail hides inbox -> no visible screen has search.
	inbox.style = &hiddenStyle
	if id, cfg := activeScreenSearch(views); id != 0 || cfg != nil {
		t.Fatalf("hidden inbox: got (%d, %+v), want (0, nil)", id, cfg)
	}

	// Popping detail unhides inbox; HeaderHidden suppresses search.
	inbox.style = nil
	inbox.screenHeaderHidden = true
	if id, cfg := activeScreenSearch(views); id != 0 || cfg != nil {
		t.Fatalf("HeaderHidden inbox: got (%d, %+v), want (0, nil)", id, cfg)
	}

	// Topmost visible screen with search wins over a visible lower one.
	inbox.screenHeaderHidden = false
	detail.screenSearch = &driver.ScreenSearchConfig{Placeholder: "Search detail"}
	if id, cfg := activeScreenSearch(views); id != 3 || cfg == nil || cfg.Placeholder != "Search detail" {
		t.Fatalf("two visible search screens: got (%d, %+v), want (3, Search detail)", id, cfg)
	}

	if got := clampMacSearchScope(-1, []string{"A", "B"}); got != 0 {
		t.Fatalf("clampMacSearchScope(-1) = %d, want 0", got)
	}
	if got := clampMacSearchScope(5, []string{"A", "B"}); got != 1 {
		t.Fatalf("clampMacSearchScope(5) = %d, want 1", got)
	}
	if got := clampMacSearchScope(0, nil); got != -1 {
		t.Fatalf("clampMacSearchScope(nil) = %d, want -1", got)
	}
}
