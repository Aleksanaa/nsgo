//go:build ios && !tvos && nsgotest

package ios

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestNativeHeaderTitleAttributes(t *testing.T) {
	onMainSync(func() {
		if attrs := headerTitleAttributes(0, driver.Font{}, false); attrs != 0 {
			t.Error("unset title style replaced UIKit defaults")
		}
		for _, large := range []bool{false, true} {
			attrs := headerTitleAttributes(driver.Color(0x224466ff), driver.Font{
				Family: "Georgia", Size: 24, Weight: driver.FontWeightBold, Italic: true,
			}, large)
			font := attrs.Send(sel("objectForKey:"), apple.Global(uikitPath, "NSFontAttributeName"))
			color := attrs.Send(sel("objectForKey:"), apple.Global(uikitPath, "NSForegroundColorAttributeName"))
			if font == 0 || color == 0 {
				t.Fatalf("large=%t: font %v, color %v", large, font, color)
			}
			if family := apple.GoString(font.Send(sel("familyName"))); family != "Georgia" {
				t.Errorf("large=%t family %q", large, family)
			}
			name := apple.GoString(font.Send(sel("fontName")))
			if !strings.Contains(name, "Bold") || !strings.Contains(name, "Italic") {
				t.Errorf("large=%t lost weight/slant: %q", large, name)
			}
			style, base := "UIFontTextStyleHeadline", float64(17)
			if large {
				style, base = "UIFontTextStyleLargeTitle", 34
			}
			preferred := objc.ID(apple.Class("UIFont")).Send(sel("preferredFontForTextStyle:"), apple.Global(uikitPath, style))
			want := 24 * objc.Send[float64](preferred, sel("pointSize")) / base
			if size := objc.Send[float64](font, sel("pointSize")); math.Abs(size-want) > .01 {
				t.Errorf("large=%t size %.2f, want %.2f", large, size, want)
			}
		}
	})
}

func TestSpareNavBarPrewarmAndConsume(t *testing.T) {
	onMainSync(func() {
		app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
		window := objc.Send[objc.ID](app, sel("keyWindow"))
		if window == 0 {
			t.Fatal("no keyWindow")
		}
		host := objc.ID(apple.Class("UIView")).Send(selNew)
		host.Send(selSetFrame, apple.Rect(0, 0, 393, 852))
		window.Send(selAddSubview, host)
		defer func() {
			host.Send(selRemoveFromSuperview)
			host.Send(selRelease)
		}()

		s := &surface{native: host, headers: headerHeights(), embedded: true}
		defer s.releaseSpareBar()

		s.warmNavBar()
		if s.spareBar == nil {
			t.Fatal("warmNavBar did not create spareBar")
		}
		spare := s.spareBar
		if spare.bar.Send(selSuperview) != 0 {
			t.Error("spareBar remained attached to superview after warming")
		}
		if objc.Send[bool](spare.bar, sel("isHidden")) {
			t.Error("spareBar remained hidden after warming")
		}
		if !spare.styled || spare.itemsSet {
			t.Errorf("spareBar state styled=%t itemsSet=%t, want true/false", spare.styled, spare.itemsSet)
		}

		// Direction changes reach the detached spare bar.
		s.rtl, s.directed = true, true
		s.applyDirection()
		if attr := objc.Send[int](spare.bar, sel("semanticContentAttribute")); attr != semanticRTL {
			t.Errorf("spareBar semanticContentAttribute = %d, want %d (RTL)", attr, semanticRTL)
		}

		// configureScreen consumes the spare bar and applies the real screen's items and style.
		screen := objc.ID(apple.Class("UIView")).Send(selNew)
		screen.Send(selSetFrame, apple.Rect(0, 0, 393, 852))
		defer func() {
			if spare.bar != 0 {
				delete(bars, spare.bar)
				spare.bar.Send(selRemoveFromSuperview)
				spare.bar.Send(selRelease)
				spare.item.Send(selRelease)
				spare.back.Send(selRelease)
			}
			screen.Send(selRelease)
		}()

		v := &view{surface: s, id: 1, native: screen}
		cfg := &driver.ScreenConfig{
			Title:        "Details",
			BackTitle:    "Home",
			CanGoBack:    true,
			HeaderHeight: 98,
			Background:   driver.RGB(0x112233),
		}
		s.configureScreen(v, cfg)
		if s.spareBar != nil {
			t.Error("configureScreen did not consume spareBar")
		}
		if s.warmBarTimer == nil {
			t.Error("configureScreen did not schedule a refill after consuming spareBar")
		}
		if v.bar != spare {
			t.Error("configureScreen did not reuse the pre-warmed spareBar")
		}
		if !v.bar.itemsSet {
			t.Error("configureScreen did not set navigation items on consumed spareBar")
		}
		if got := apple.GoString(v.bar.item.Send(sel("title"))); got != "Details" {
			t.Errorf("title = %q, want Details", got)
		}
		if got := apple.GoString(v.bar.back.Send(sel("title"))); got != "Home" {
			t.Errorf("back title = %q, want Home", got)
		}

		// releaseSpareBar cancels a pending refill and releases any warmed bar.
		s.releaseSpareBar()
		if s.warmBarTimer != nil {
			t.Error("releaseSpareBar did not cancel warmBarTimer")
		}
		s.warmNavBar()
		if s.spareBar == nil {
			t.Fatal("second warmNavBar did not create spareBar")
		}
		s.releaseSpareBar()
		if s.spareBar != nil {
			t.Error("releaseSpareBar did not clear spareBar")
		}
	})
}

func TestScheduleWarmNavBarDelayedAndSkipsActiveSlide(t *testing.T) {
	var host objc.ID
	var s *surface
	var hasWindow bool
	onMainSync(func() {
		app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
		window := objc.Send[objc.ID](app, sel("keyWindow"))
		if window == 0 {
			return
		}
		hasWindow = true
		host = objc.ID(apple.Class("UIView")).Send(selNew)
		host.Send(selSetFrame, apple.Rect(0, 0, 393, 852))
		window.Send(selAddSubview, host)
		s = &surface{native: host, headers: headerHeights(), embedded: true, slides: map[*view]*slide{}}
	})
	if !hasWindow {
		t.Fatal("no keyWindow")
	}
	defer onMainSync(func() {
		s.releaseSpareBar()
		host.Send(selRemoveFromSuperview)
		host.Send(selRelease)
	})

	pollMain := func(timeout time.Duration, cond func() bool) bool {
		deadline := time.Now().Add(timeout)
		for {
			var ok bool
			onMainSync(func() {
				ok = cond()
			})
			if ok {
				return true
			}
			if time.Now().After(deadline) {
				return false
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	// While a slide is active, the delayed timer fires and skips warming.
	onMainSync(func() {
		stack := &view{id: 1}
		s.slides[stack] = &slide{stack: stack}
		s.scheduleWarmNavBar()
		if s.spareBar != nil {
			t.Error("scheduleWarmNavBar warmed synchronously on the same main-thread turn")
		}
		if s.warmBarTimer == nil {
			t.Error("scheduleWarmNavBar did not arm warmBarTimer")
		}
	})
	if !pollMain(time.Second, func() bool { return s.warmBarTimer == nil }) {
		t.Fatal("warmBarTimer did not fire while a slide was active")
	}
	onMainSync(func() {
		if s.spareBar != nil {
			t.Error("scheduleWarmNavBar warmed while a slide was active")
		}
		clear(s.slides)
		s.scheduleWarmNavBar()
		if s.spareBar != nil {
			t.Error("scheduleWarmNavBar warmed synchronously before delay elapsed")
		}
		if s.warmBarTimer == nil {
			t.Error("scheduleWarmNavBar did not re-arm warmBarTimer after slide cleared")
		}
	})
	if !pollMain(time.Second, func() bool { return s.spareBar != nil }) {
		t.Fatal("scheduleWarmNavBar did not warm spareBar after delay when idle")
	}
}
