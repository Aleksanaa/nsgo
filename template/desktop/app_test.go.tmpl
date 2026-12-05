package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// start runs the app as on a desktop, headless as on a Mac, where it opens windows; under nsgo test -target it runs on that desktop. opts add to its options, such as the storage it starts with.
func start(t *testing.T, opts ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	if target := nsgotest.Target(); target != "" && target != "macos" && target != "windows" && target != "linux" {
		t.Skipf("opens desktop windows, which %s has not", target)
	}
	opts = append([]nsgotest.Option{nsgotest.Size(960, 640),
		nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "en-US"})}, opts...)
	return nsgotest.StartApp(t, App, opts...)
}

// TestSidebar selects an item, then hides the sidebar from the View menu and shows it again with its toggle.
func TestSidebar(t *testing.T) {
	app := start(t)
	app.Press("id:item-shortcuts")
	if got := app.Find("id:detail-title").Text; got != "Shortcuts" {
		t.Fatalf("the detail pane shows %q, want %q", got, "Shortcuts")
	}
	app.Screenshot("main")

	app.ChooseMenu("View", "Show Sidebar")
	app.Advance(time.Second)
	if app.Exists("id:item-shortcuts") {
		t.Fatal("the sidebar shows once hidden")
	}
	if got, _ := app.Storage().GetItem("sidebar.open"); got != hiddenSidebar {
		t.Fatalf("the storage keeps %q for the sidebar, want %q", got, hiddenSidebar)
	}
	app.Press("role:button Toggle Sidebar")
	app.Advance(time.Second)
	app.WaitFor("id:item-shortcuts", time.Second)
	if got := app.Find("id:detail-title").Text; got != "Shortcuts" {
		t.Fatalf("the detail pane shows %q after the sidebar came back, want %q", got, "Shortcuts")
	}
}

// hiddenSidebar is what the storage keeps for a sidebar the user hid.
const hiddenSidebar = `{"version":0,"value":false}`

// TestSidebarKept starts as the user left the app, with the sidebar hidden.
func TestSidebarKept(t *testing.T) {
	app := start(t, nsgotest.Storage(map[string]string{"sidebar.open": hiddenSidebar}))
	if app.Exists("id:item-shortcuts") {
		t.Fatal("the sidebar shows, though the user hid it before")
	}
	app.Press("role:button Toggle Sidebar")
	app.Advance(time.Second)
	app.WaitFor("id:item-shortcuts", time.Second)
}

// TestOpenInNewWindow opens the selected item in a window of its own, which opening it again brings forward rather than opening another.
func TestOpenInNewWindow(t *testing.T) {
	app := start(t)
	app.Press("id:item-windows")
	app.Press("id:open-window")
	window := app.Surface("title:Windows")
	if got := window.Find("id:detail-title").Text; got != "Windows" {
		t.Fatalf("the window shows %q, want %q", got, "Windows")
	}
	window.Screenshot("window")

	app.ChooseMenu("File", "Open in New Window")
	if n := len(app.Surfaces()); n != 2 {
		t.Fatalf("%d windows are open, want the main window and the item's", n)
	}
}
