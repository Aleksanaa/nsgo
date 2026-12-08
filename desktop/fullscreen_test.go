package desktop_test

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCanFullScreenAndErrors(t *testing.T) {
	var (
		can    bool
		gotErr error
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		desktop.OnFullScreenError(cx, func(err error) { gotErr = err })
		cx.Effect(func() {
			can = desktop.CanFullScreen(cx)
		})
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSWeb, CanFullScreen: false}))

	if can {
		t.Fatal("CanFullScreen = true, want false")
	}
	app.SetEnvironment(core.Environment{OS: core.OSWeb, CanFullScreen: true})
	if !can {
		t.Fatal("CanFullScreen = false after update, want true")
	}
	if !errors.Is(desktop.ErrFullScreenUnsupported, errors.ErrUnsupported) {
		t.Fatalf("ErrFullScreenUnsupported = %v, want errors.ErrUnsupported", desktop.ErrFullScreenUnsupported)
	}
	if gotErr != nil {
		t.Fatalf("unexpected initial error: %v", gotErr)
	}
}
