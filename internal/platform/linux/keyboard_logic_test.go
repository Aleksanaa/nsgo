package linux

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestIBusKeyEvent(t *testing.T) {
	ev := ibusKeyEvent('A', 38, ibusShiftMask)
	if ev.Key != "a" || ev.Text != "A" || !ev.Modifiers.Shift || ev.Release {
		t.Fatalf("shifted letter = %+v", ev)
	}

	enter := ibusKeyEvent(0xFF0D, 36, 0)
	if enter.Key != "enter" || enter.Text != "" {
		t.Fatalf("enter = %+v", enter)
	}

	space := ibusKeyEvent(0x0020, 65, 0)
	if space.Key != "space" || space.Text != " " {
		t.Fatalf("space = %+v", space)
	}

	rel := ibusKeyEvent('a', 38, ibusReleaseMask)
	if !rel.Release || rel.Text != "" {
		t.Fatalf("release = %+v", rel)
	}

	uni := ibusKeyEvent(0x01000000|uint32('中'), 0, 0)
	if uni.Key != "中" || uni.Text != "中" {
		t.Fatalf("unicode = %+v", uni)
	}
}

func TestIBusPurposeToTraits(t *testing.T) {
	pw := ibusPurposeToTraits(8, 0)
	if !pw.Secure || !pw.HasFullAccess {
		t.Fatalf("password traits = %+v", pw)
	}
	pin := ibusPurposeToTraits(9, 0)
	if !pin.Secure || pin.Kind != driver.KeyboardInputNumberPad {
		t.Fatalf("pin traits = %+v", pin)
	}
	email := ibusPurposeToTraits(6, 0)
	if email.Kind != driver.KeyboardInputEmail || email.Secure {
		t.Fatalf("email traits = %+v", email)
	}
}

func TestSplitIBusSurrounding(t *testing.T) {
	ctx := splitIBusSurrounding("你好世界", 2, 3)
	if ctx.Before != "你好" || ctx.Selected != "世" || ctx.After != "界" || !ctx.HasText {
		t.Fatalf("surrounding = %+v", ctx)
	}
	rev := splitIBusSurrounding("hello", 4, 1)
	if rev.Before != "h" || rev.Selected != "ell" || rev.After != "o" {
		t.Fatalf("reversed surrounding = %+v", rev)
	}
}

func TestIBusBusName(t *testing.T) {
	if got := ibusBusName("dev.example.pinyin.keyboard"); got != "dev.example.pinyin.keyboard" {
		t.Fatalf("valid name = %q", got)
	}
	if got := ibusBusName("bad name"); got != "org.freedesktop.IBus.NSGoKeyboard" {
		t.Fatalf("fallback name = %q", got)
	}
}

func TestIBusAdjustCursorKeys(t *testing.T) {
	if got := ibusAdjustCursorKeys(0); len(got) != 0 {
		t.Fatalf("AdjustCursor(0) = %+v, want empty", got)
	}

	wantLeft := []ibusForwardKey{
		{keyval: 0xFF51, keycode: 0, state: 0},
		{keyval: 0xFF51, keycode: 0, state: 0},
	}
	if got := ibusAdjustCursorKeys(-2); !slices.Equal(got, wantLeft) {
		t.Fatalf("AdjustCursor(-2) = %+v, want %+v", got, wantLeft)
	}

	wantRight := []ibusForwardKey{
		{keyval: 0xFF53, keycode: 0, state: 0},
		{keyval: 0xFF53, keycode: 0, state: 0},
		{keyval: 0xFF53, keycode: 0, state: 0},
	}
	if got := ibusAdjustCursorKeys(3); !slices.Equal(got, wantRight) {
		t.Fatalf("AdjustCursor(3) = %+v, want %+v", got, wantRight)
	}
}

func TestIBusMarkedCursorPos(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		loc    int
		length int
		want   uint32
	}{
		{"emoji caret after emoji", "😀ni", 2, 0, 1},
		{"emoji negative places at rune end", "😀ni", -1, 0, 3},
		{"emoji start", "😀ni", 0, 0, 0},
		{"emoji mid surrogate rounds down", "😀ni", 1, 0, 0},
		{"emoji after n", "😀ni", 3, 0, 2},
		{"emoji utf16 end", "😀ni", 4, 0, 3},
		{"emoji past end", "😀ni", 99, 0, 3},
		{"ascii middle", "hello", 3, 0, 3},
		{"ascii end negative", "hello", -1, 0, 5},
		{"cjk bmp", "你好世界", 2, 0, 2},
		{"multi emoji middle", "😀🎉x", 4, 0, 2},
		{"multi emoji end negative", "😀🎉x", -1, 0, 3},
		{"empty zero", "", 0, 0, 0},
		{"empty negative", "", -1, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ibusMarkedCursorPos(tc.text, tc.loc, tc.length); got != tc.want {
				t.Fatalf("ibusMarkedCursorPos(%q, %d, %d) = %d, want %d", tc.text, tc.loc, tc.length, got, tc.want)
			}
		})
	}
}
