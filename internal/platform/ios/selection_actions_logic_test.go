package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestResolveSelectionActionID(t *testing.T) {
	actions := []driver.SelectionAction{
		{ID: "quote", Title: "Quote"},
		{ID: "copy-markdown", Title: "Copy as Markdown"},
		{ID: "untitled", Title: ""},
		{ID: "", Title: "NoID"},
	}
	if got := resolveSelectionActionID(actions, "quote"); got != "quote" {
		t.Fatalf("resolveSelectionActionID(quote) = %q, want quote", got)
	}
	if got := resolveSelectionActionID(actions, "copy-markdown"); got != "copy-markdown" {
		t.Fatalf("resolveSelectionActionID(copy-markdown) = %q, want copy-markdown", got)
	}
	for _, reject := range []string{"", "unknown", "untitled"} {
		if got := resolveSelectionActionID(actions, reject); got != "" {
			t.Fatalf("resolveSelectionActionID(%q) = %q, want empty", reject, got)
		}
	}
}
