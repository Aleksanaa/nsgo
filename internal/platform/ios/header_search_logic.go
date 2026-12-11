package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// defaultSearchBarHeight is the fallback height of a UISearchBar when UIKit
// reports zero from sizeThatFits:, matching iOS's standard 52 pt search bar.
const defaultSearchBarHeight driver.Points = 52

// searchBarCollapsed reports whether an iOS navigation header search bar should
// collapse while scrolling: only when HideWhenScrolling is set, the user is not
// actively editing, the query is empty, and scroll content has moved past half
// the bar's height.
func searchBarCollapsed(hideWhenScrolling, editing bool, text string, scrolled, barHeight driver.Points) bool {
	if !hideWhenScrolling || editing || text != "" {
		return false
	}
	if barHeight <= 0 {
		barHeight = defaultSearchBarHeight
	}
	return scrolled > barHeight/2
}

// clampSearchScope clamps idx to a valid scope button index in scopes, or
// returns -1 when scopes is empty.
func clampSearchScope(idx int, scopes []string) int {
	if len(scopes) == 0 {
		return -1
	}
	if idx < 0 {
		return 0
	}
	if idx >= len(scopes) {
		return len(scopes) - 1
	}
	return idx
}

// searchExpandedHeight returns the height added to a screen's navigation header
// by a visible search bar.
func searchExpandedHeight(hasSearch, headerHidden bool, measured driver.Points) driver.Points {
	if !hasSearch || headerHidden {
		return 0
	}
	if measured > 0 {
		return measured
	}
	return defaultSearchBarHeight
}
