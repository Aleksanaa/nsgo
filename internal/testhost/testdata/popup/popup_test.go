package popup_test

import (
	"slices"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func requireDesktop(t *testing.T) {
	t.Helper()
	switch nsgotest.Target() {
	case "", "macos", "windows", "linux":
	default:
		t.Skip("requires native context menus")
	}
}

// trigger is a view named id whose press shows a context menu of one item, Pick, reporting what came of it to events.
func trigger(cx *core.Scope, id string, events chan<- string) core.Node {
	return core.View{TestID: id, Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) {
		desktop.PopupMenu(cx, []desktop.MenuItem{{Label: "Pick", OnSelect: func() { events <- id + " picked" }}},
			core.Point{X: 8, Y: 8}, func() { events <- id + " closed" })
	}}
}

// start opens a panel that shows a context menu, with, when window is set, a main window that shows one too.
func start(t *testing.T, window bool, events chan<- string) *nsgotest.App {
	t.Helper()
	opts := []nsgotest.Option{nsgotest.Size(320, 200)}
	if nsgotest.Target() == "" {
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	}
	return nsgotest.StartApp(t, func(cx *core.Scope) {
		if window {
			cx.SetMainView(func(cx *core.Scope) core.Node { return trigger(cx, "main", events) })
		} else {
			desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		}
		desktop.OpenPanel(cx, desktop.PanelOptions{Width: 300, Height: 120}, func(cx *core.Scope) core.Node {
			return trigger(cx, "panel", events)
		}).Show()
	}, opts...)
}

// expect waits for events to report want, in order, then nothing more at once.
func expect(t *testing.T, events <-chan string, want ...string) {
	t.Helper()
	var got []string
	for len(got) < len(want) {
		select {
		case e := <-events:
			got = append(got, e)
		case <-time.After(5 * time.Second):
			t.Fatalf("menu events = %q, want %q", got, want)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("menu events = %q, want %q", got, want)
	}
	select {
	case e := <-events:
		t.Fatalf("menu events = %q, want nothing after them, got %q", got, e)
	default:
	}
}

// A context menu shown by a panel is chosen from and closed in the panel's window, with and without a main window, whose own menu works beside it.
func TestPanelPopupMenu(t *testing.T) {
	requireDesktop(t)
	for name, window := range map[string]bool{"alone": false, "beside main window": true} {
		t.Run(name, func(t *testing.T) {
			events := make(chan string, 16)
			app := start(t, window, events)
			surfaces := []string{"panel"}
			if window {
				surfaces = []string{"panel", "main", "panel"}
			}
			for _, id := range surfaces {
				surface := app.Surface("id:" + id)
				surface.Press("id:" + id)
				app.ChoosePopup("Pick")
				expect(t, events, id+" picked", id+" closed")
				surface.Press("id:" + id)
				app.ClosePopup()
				expect(t, events, id+" closed")
			}
		})
	}
}

// A panel's context menu left open as a test ends is cancelled, so it neither tracks on nor takes the next test's input.
func TestPanelPopupMenuLeftOpen(t *testing.T) {
	requireDesktop(t)
	if nsgotest.Target() == "" {
		t.Skip("checks the platform's menu")
	}
	for name, window := range map[string]bool{"alone": false, "beside main window": true} {
		t.Run(name, func(t *testing.T) {
			left := make(chan string, 16)
			t.Run("left open", func(t *testing.T) {
				start(t, window, left).Surface("id:panel").Press("id:panel")
			})
			expect(t, left, "panel closed")
			t.Run("next", func(t *testing.T) {
				events := make(chan string, 16)
				app := start(t, window, events)
				app.Surface("id:panel").Press("id:panel")
				app.ChoosePopup("Pick")
				expect(t, events, "panel picked", "panel closed")
			})
		})
	}
}
