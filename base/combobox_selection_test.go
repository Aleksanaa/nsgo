package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Typing on a focused combobox replaces its whole chosen title, also when
// the title holds characters outside the BMP.
func TestComboboxTypingReplacesTheWholeTitle(t *testing.T) {
	items := func() []base.SelectItem {
		return []base.SelectItem{{Value: "e", Title: "😀 Fruit"}}
	}
	var queried string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return base.Combobox{
			Items:        items,
			DefaultValue: []string{"e"},
			Label:        "Fruit",
			OnQueryChange: func(q string) {
				queried = q
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Type("label:Fruit", "x")
	if queried != "x" {
		t.Fatalf("query = %q, want x", queried)
	}
}
