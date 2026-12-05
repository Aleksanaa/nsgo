package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

func resolveSelectionActionID(actions []driver.SelectionAction, id string) string {
	if id == "" {
		return ""
	}
	for _, a := range actions {
		if a.ID != "" && a.Title != "" && a.ID == id {
			return id
		}
	}
	return ""
}
