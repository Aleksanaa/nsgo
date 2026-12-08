//go:build ios && nsgotest

package ios_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTabBarBadgesNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	var change func(mobile.TabBadge)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		badge := core.NewSignal(cx, mobile.TabBadge{Text: "5"})
		change = badge.Set
		return mobile.TabBar{TestID: "bar", ItemsFunc: func() []mobile.TabBarItem {
			return []mobile.TabBarItem{{Title: "Inbox", Icon: "envelope", Badge: badge.Get()}}
		}}
	})
	app.WaitFor("id:bar", 5*time.Second)
	var item uintptr
	for _, step := range []struct {
		badge       mobile.TabBadge
		text, value string
	}{{mobile.TabBadge{Text: "5"}, "5", "5"}, {mobile.TabBadge{Dot: true}, " ", "New"}, {}} {
		app.Post(func() { change(step.badge) })
		app.WaitUntil(5*time.Second, func() bool {
			id, badge, value := ios.TabBadgeForTest(0)
			if id == 0 || badge != step.text || value != step.value || app.Find("id:bar").TabBadge(0) != step.badge {
				return false
			}
			if item != 0 && item != id {
				t.Fatalf("badge update recreated the UITabBarItem: %x to %x", item, id)
			}
			item = id
			return true
		})
	}
}

func TestTabBarRetitleAccessibilityLabelNative(t *testing.T) {
	if nsgotest.Target() == "tvos_simulator" {
		t.Skip("requires the iOS tab bar")
	}
	var setTitles func([2]string)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		titles := core.NewSignal(cx, [2]string{"ホーム", "設定"})
		selected := core.NewSignal(cx, 1)
		setTitles = titles.Set
		return mobile.TabBar{
			TestID:   "bar",
			Selected: selected.Get,
			ItemsFunc: func() []mobile.TabBarItem {
				ts := titles.Get()
				return []mobile.TabBarItem{
					{Title: ts[0], Icon: "house"},
					{Title: ts[1], Icon: "gear"},
				}
			},
		}
	})
	app.WaitFor("id:bar", 5*time.Second)
	var items [2]uintptr
	for _, want := range [][2]string{{"ホーム", "設定"}, {"首页", "设置"}, {"Home", "Settings"}} {
		app.Post(func() { setTitles(want) })
		app.WaitUntil(5*time.Second, func() bool {
			for i, title := range want {
				id, gotTitle, gotLabel, selected := ios.TabItemForTest(i)
				if id == 0 || gotTitle != title || gotLabel != title || selected != (i == 1) {
					return false
				}
				if items[i] != 0 && items[i] != id {
					t.Fatalf("title update recreated UITabBarItem %d: %x to %x", i, items[i], id)
				}
				items[i] = id
			}
			return true
		})
	}
}
