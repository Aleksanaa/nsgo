package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSearchBarCollapsed(t *testing.T) {
	cases := []struct {
		name              string
		hideWhenScrolling bool
		editing           bool
		text              string
		scrolled          driver.Points
		barHeight         driver.Points
		want              bool
	}{
		{"disabled keeps expanded", false, false, "", 100, 52, false},
		{"near top keeps expanded", true, false, "", 10, 52, false},
		{"past half collapses", true, false, "", 30, 52, true},
		{"editing prevents collapse", true, true, "", 100, 52, false},
		{"non-empty text prevents collapse", true, false, "apple", 100, 52, false},
		{"zero height falls back to default", true, false, "", 30, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := searchBarCollapsed(tc.hideWhenScrolling, tc.editing, tc.text, tc.scrolled, tc.barHeight); got != tc.want {
				t.Fatalf("searchBarCollapsed = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestClampSearchScopeAndExpandedHeight(t *testing.T) {
	if got := clampSearchScope(0, nil); got != -1 {
		t.Fatalf("empty scopes = %d, want -1", got)
	}
	if got := clampSearchScope(-2, []string{"All", "Unread"}); got != 0 {
		t.Fatalf("negative index = %d, want 0", got)
	}
	if got := clampSearchScope(5, []string{"All", "Unread"}); got != 1 {
		t.Fatalf("overflow index = %d, want 1", got)
	}
	if got := searchExpandedHeight(false, false, 52); got != 0 {
		t.Fatalf("no search = %v, want 0", got)
	}
	if got := searchExpandedHeight(true, true, 52); got != 0 {
		t.Fatalf("hidden header = %v, want 0", got)
	}
	if got := searchExpandedHeight(true, false, 0); got != defaultSearchBarHeight {
		t.Fatalf("unmeasured = %v, want %v", got, defaultSearchBarHeight)
	}
	if got := searchExpandedHeight(true, false, 88); got != 88 {
		t.Fatalf("measured = %v, want 88", got)
	}
}
