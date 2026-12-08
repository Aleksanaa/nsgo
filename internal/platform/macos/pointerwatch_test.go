//go:build darwin && !ios

package macos

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestMacScreenPointFlip(t *testing.T) {
	primary := apple.CGRect{
		Origin: apple.CGPoint{X: 0, Y: 0},
		Size:   apple.CGSize{Width: 1512, Height: 982},
	}
	got := macScreenPoint(primary, apple.CGPoint{X: 300, Y: 782})
	want := driver.Point{X: 300, Y: 200}
	if got != want {
		t.Fatalf("macScreenPoint = %+v, want %+v", got, want)
	}
}

func TestDecodeMacPointerEvent(t *testing.T) {
	pt := driver.Point{X: 120, Y: 340}
	cases := []struct {
		name      string
		typ       uint
		buttonNum int
		clicks    int
		delta     driver.Point
		ts        float64
		want      driver.PointerEvent
		ok        bool
	}{
		{
			name: "move",
			typ:  nsEventMouseMoved,
			ts:   12.5,
			want: driver.PointerEvent{Kind: driver.PointerMove, Point: pt, Time: 12500 * time.Millisecond},
			ok:   true,
		},
		{
			name:   "left down double click",
			typ:    nsEventLeftMouseDown,
			clicks: 2,
			ts:     42.25,
			want:   driver.PointerEvent{Kind: driver.PointerDown, Button: driver.MouseButtonLeft, Clicks: 2, Point: pt, Time: 42250 * time.Millisecond},
			ok:     true,
		},
		{
			name:   "right up",
			typ:    nsEventRightMouseUp,
			clicks: 1,
			ts:     43.0,
			want:   driver.PointerEvent{Kind: driver.PointerUp, Button: driver.MouseButtonRight, Clicks: 1, Point: pt, Time: 43 * time.Second},
			ok:     true,
		},
		{
			name:      "other middle drag",
			typ:       nsEventOtherMouseDragged,
			buttonNum: 2,
			ts:        44.5,
			want:      driver.PointerEvent{Kind: driver.PointerDrag, Button: driver.MouseButtonMiddle, Point: pt, Time: 44500 * time.Millisecond},
			ok:        true,
		},
		{
			name:      "other back down",
			typ:       nsEventOtherMouseDown,
			buttonNum: 3,
			clicks:    1,
			ts:        45.0,
			want:      driver.PointerEvent{Kind: driver.PointerDown, Button: driver.MouseButtonBack, Clicks: 1, Point: pt, Time: 45 * time.Second},
			ok:        true,
		},
		{
			name:  "scroll",
			typ:   nsEventScrollWheel,
			delta: driver.Point{X: 1.5, Y: -8},
			ts:    50.0,
			want:  driver.PointerEvent{Kind: driver.PointerScroll, Point: pt, Delta: driver.Point{X: 1.5, Y: -8}, Time: 50 * time.Second},
			ok:    true,
		},
		{
			name: "nan timestamp clamped to zero",
			typ:  nsEventMouseMoved,
			ts:   math.NaN(),
			want: driver.PointerEvent{Kind: driver.PointerMove, Point: pt, Time: 0},
			ok:   true,
		},
		{
			name: "unknown event ignored",
			typ:  99,
			ok:   false,
		},
	}
	for _, tc := range cases {
		got, ok := decodeMacPointerEvent(tc.typ, tc.buttonNum, tc.clicks, pt, tc.delta, tc.ts)
		if ok != tc.ok {
			t.Errorf("%s: ok = %v, want %v", tc.name, ok, tc.ok)
			continue
		}
		if ok && got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
