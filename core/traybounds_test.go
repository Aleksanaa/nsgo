package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTrayClickReportsCurrentBoundsWithoutChangingCallbacks(t *testing.T) {
	var tray *Tray
	var got Bounds
	var available bool
	var clicks int
	var panel *Window
	w := newWindows(t, func(cx *Scope) {
		panel = cx.OpenPanel(PanelOptions{}, func(*Scope) Node { return Text{Content: "popup"} })
		tray = cx.NewTray(TrayOptions{OnClick: func() {
			clicks++
			got, available = tray.ClickBounds()
			if available {
				if err := panel.ShowAt(got, PlaceBottom); err != nil {
					t.Fatal(err)
				}
			}
		}})
	})
	if _, ok := tray.ClickBounds(); ok {
		t.Fatal("a new tray has bounds before a native click")
	}
	want := Bounds{Origin: Point{X: -200, Y: 8}, Size: Size{Width: 62, Height: 24}}
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: tray.cfg.ID, Data: want})
	if clicks != 1 || !available || got != want {
		t.Fatalf("clicks%d bounds%+v available%v", clicks, got, available)
	}
	if commands := w.take(panel.t.id, driver.ItemWindow); len(commands) != 1 ||
		commands[0].Window().AnchorBounds != want || commands[0].Window().Placement != driver.WindowPlaceBottom ||
		commands[0].Window().Anchor != 0 || commands[0].Window().BlurTray != tray.cfg.ID {
		t.Fatalf("popup did not receive the click's screen bounds and blur guard: %+v", commands)
	}
	// A later click with unavailable geometry must not reuse stale bounds.
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: tray.cfg.ID})
	if clicks != 2 || available || got != (Bounds{}) {
		t.Fatalf("unavailable click: clicks%d bounds%+v available%v", clicks, got, available)
	}
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: tray.cfg.ID, Data: want})
	tray.Remove()
	if _, ok := tray.ClickBounds(); ok {
		t.Fatal("a removed tray retained available bounds")
	}
	var none *Tray
	if _, ok := none.ClickBounds(); ok {
		t.Fatal("a nil tray reported bounds")
	}
}

func TestTrayMenuReceivesItsOwnClickBounds(t *testing.T) {
	var first, second *Tray
	var got Bounds
	var available bool
	w := newWindows(t, func(cx *Scope) {
		first = cx.NewTray(TrayOptions{})
		second = cx.NewTray(TrayOptions{Menu: func() []MenuItem {
			got, available = second.ClickBounds()
			return nil
		}})
	})
	want := Bounds{Origin: Point{X: 900, Y: 700}, Size: Size{Width: 32, Height: 32}}
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: second.cfg.ID, Index: 1, Data: want})
	if !available || got != want {
		t.Fatalf("secondary menu bounds%+v available%v", got, available)
	}
	if _, ok := first.ClickBounds(); ok {
		t.Fatal("a different tray received the click's bounds")
	}
}

func TestTrayVisibleFollowsThePlatform(t *testing.T) {
	var first, second *Tray
	var seen []bool
	w := newWindows(t, func(cx *Scope) {
		first = cx.NewTray(TrayOptions{})
		second = cx.NewTray(TrayOptions{})
		cx.Effect(func() { seen = append(seen, first.Visible()) })
	})
	if !first.Visible() || !second.Visible() {
		t.Fatal("a new tray is not visible before the platform reports otherwise")
	}
	w.dispatch(0, driver.Event{Kind: driver.EventTrayVisible, Count: first.cfg.ID, Finished: false})
	if first.Visible() || !second.Visible() {
		t.Fatalf("hidden report: first %v second %v", first.Visible(), second.Visible())
	}
	w.dispatch(0, driver.Event{Kind: driver.EventTrayVisible, Count: first.cfg.ID, Finished: true})
	if !first.Visible() {
		t.Fatal("tray did not become visible again")
	}
	first.Remove()
	if first.Visible() {
		t.Fatal("a removed tray is visible")
	}
	// A report for a removed icon changes nothing.
	w.dispatch(0, driver.Event{Kind: driver.EventTrayVisible, Count: first.cfg.ID, Finished: true})
	if first.Visible() {
		t.Fatal("a removed tray became visible")
	}
	if want := []bool{true, false, true, false}; !slices.Equal(seen, want) {
		t.Fatalf("effect saw %v, want %v", seen, want)
	}
	var none *Tray
	if none.Visible() {
		t.Fatal("a nil tray is visible")
	}
}

func TestTrayClickMarksPanelsForBlurGuard(t *testing.T) {
	var (
		showAtPanel, showPanel, togglePanel, effectPanel, dockedPanel, menuPanel *Window
		openEffect                                                               *Signal[bool]
		action                                                                   string
		onClickTray, dockedTray, menuTray                                        *Tray
	)
	bounds := Bounds{Origin: Point{X: 120, Y: 24}, Size: Size{Width: 28, Height: 22}}
	w := newWindows(t, func(cx *Scope) {
		openEffect = NewSignal(cx, false)
		showAtPanel = cx.OpenPanel(PanelOptions{HideOnBlur: true}, func(*Scope) Node { return Text{Content: "showAt"} })
		showPanel = cx.OpenPanel(PanelOptions{HideOnBlur: true}, func(*Scope) Node { return Text{Content: "show"} })
		togglePanel = cx.OpenPanel(PanelOptions{HideOnBlur: true}, func(*Scope) Node { return Text{Content: "toggle"} })
		effectPanel = cx.OpenPanel(PanelOptions{HideOnBlur: true}, func(*Scope) Node { return Text{Content: "effect"} })
		dockedPanel = cx.OpenPanel(PanelOptions{HideOnBlur: true, Dock: PanelDock{Edge: PlaceTop}}, func(*Scope) Node { return Text{Content: "docked"} })
		menuPanel = cx.OpenPanel(PanelOptions{HideOnBlur: true}, func(*Scope) Node { return Text{Content: "menu"} })
		cx.Effect(func() {
			if openEffect.Get() {
				_ = effectPanel.ShowAt(bounds, PlaceBottom)
			}
		})
		onClickTray = cx.NewTray(TrayOptions{OnClick: func() {
			switch action {
			case "showAt":
				b, _ := onClickTray.ClickBounds()
				_ = showAtPanel.ShowAt(b, PlaceBottom)
			case "show":
				showPanel.Show()
			case "toggle":
				togglePanel.Toggle()
			case "effect":
				openEffect.Set(true)
			}
		}})
		dockedTray = cx.NewTray(TrayOptions{Panel: dockedPanel})
		menuTray = cx.NewTray(TrayOptions{Menu: func() []MenuItem {
			menuPanel.Show()
			return nil
		}})
	})
	checkCmd := func(name string, p *Window, wantAction driver.WindowAction, wantAnchor, wantBlurTray uint32) {
		t.Helper()
		cmds := w.take(p.t.id, driver.ItemWindow)
		if len(cmds) != 1 {
			t.Fatalf("%s: got %d commands (%+v), want 1", name, len(cmds), cmds)
		}
		c := cmds[0].Window()
		if c.Action != wantAction || c.Anchor != wantAnchor || c.BlurTray != wantBlurTray {
			t.Fatalf("%s: got action=%v anchor=%d blurTray=%d; want action=%v anchor=%d blurTray=%d",
				name, c.Action, c.Anchor, c.BlurTray, wantAction, wantAnchor, wantBlurTray)
		}
	}

	action = "showAt"
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: onClickTray.cfg.ID, Data: bounds})
	checkCmd("OnClick ShowAt", showAtPanel, driver.WindowShow, 0, onClickTray.cfg.ID)

	action = "show"
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: onClickTray.cfg.ID})
	checkCmd("OnClick Show", showPanel, driver.WindowShow, 0, onClickTray.cfg.ID)

	action = "toggle"
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: onClickTray.cfg.ID})
	checkCmd("OnClick Toggle", togglePanel, driver.WindowOrderFront, 0, onClickTray.cfg.ID)

	action = "effect"
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: onClickTray.cfg.ID})
	checkCmd("OnClick synchronous effect", effectPanel, driver.WindowShow, 0, onClickTray.cfg.ID)

	// An edge-docked panel in TrayOptions.Panel keeps Anchor 0 while carrying BlurTray.
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: dockedTray.cfg.ID})
	checkCmd("TrayOptions.Panel docked", dockedPanel, driver.WindowShow, 0, dockedTray.cfg.ID)

	// A secondary click does not guard panels against primary clicks.
	w.dispatch(0, driver.Event{Kind: driver.EventTray, Count: menuTray.cfg.ID, Index: 1})
	checkCmd("secondary click Menu", menuPanel, driver.WindowShow, 0, 0)

	// Showing outside a tray click clears BlurTray so the tray click is not suppressed.
	if err := showAtPanel.ShowAt(bounds, PlaceBottom); err != nil {
		t.Fatal(err)
	}
	w.commit()
	checkCmd("outside ShowAt", showAtPanel, driver.WindowShow, 0, 0)

	togglePanel.Focus()
	w.commit()
	checkCmd("outside Focus", togglePanel, driver.WindowOrderFront, 0, 0)
}
