package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A negative count removes nothing, as "up to" a negative number of
// routes is none.
func TestNavPopNegativeCountLeavesRoutes(t *testing.T) {
	var nav *base.Nav[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		nav = base.NewNav(cx, "a", "b", "c")
		return core.View{}
	})
	var routes []string
	app.Post(func() {
		nav.Pop(-1)
		routes = nav.Routes()
	})
	app.Settle()
	if want := []string{"a", "b", "c"}; !slices.Equal(routes, want) {
		t.Fatalf("routes = %v, want %v", routes, want)
	}
}
