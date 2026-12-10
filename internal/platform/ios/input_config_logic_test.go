package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInputConfigContentOnly(t *testing.T) {
	base := driver.InputConfig{
		Style: driver.TextStyle{
			Font:  driver.Font{Size: 15},
			Color: driver.RGB(0x111111),
		},
		Placeholder: "Message",
		Content:     driver.Bounds{Size: driver.Size{Width: 1, Height: 22}},
	}

	if inputConfigContentOnly(false, base, base) {
		t.Fatal("unconfigured input must run full configure")
	}

	resized := base
	resized.Content = driver.Bounds{Size: driver.Size{Width: 1, Height: 24}}
	if !inputConfigContentOnly(true, base, resized) {
		t.Fatal("content-only change should short-circuit full configure")
	}

	cases := []struct {
		name   string
		mutate func(*driver.InputConfig)
	}{
		{"multiline", func(c *driver.InputConfig) { c.Multiline = true }},
		{"readonly", func(c *driver.InputConfig) { c.Readonly = true }},
		{"disabled", func(c *driver.InputConfig) { c.Disabled = true }},
		{"masked", func(c *driver.InputConfig) { c.Masked = true }},
		{"placeholder", func(c *driver.InputConfig) { c.Placeholder = "Other" }},
		{"keyboardType", func(c *driver.InputConfig) { c.KeyboardType = driver.KeyboardEmail }},
		{"returnKey", func(c *driver.InputConfig) { c.ReturnKey = driver.ReturnKeySend }},
		{"noAutoCorrect", func(c *driver.InputConfig) { c.NoAutoCorrect = true }},
		{"padding", func(c *driver.InputConfig) { c.Padding = driver.All(4) }},
		{"fontSize", func(c *driver.InputConfig) { c.Style.Font.Size = 16 }},
		{"caretColor", func(c *driver.InputConfig) { c.CaretColor = driver.RGB(0x0066ff) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			next := resized
			tc.mutate(&next)
			if inputConfigContentOnly(true, base, next) {
				t.Fatalf("%s change must not short-circuit configure", tc.name)
			}
		})
	}
}

func TestInputTintColor(t *testing.T) {
	accent := driver.RGB(0x4e5397)
	custom := driver.RGB(0x1f6feb)
	clearWhite := driver.RGBA(0xffffff, 0)
	clearZero := driver.Color(0x00000100)

	cases := []struct {
		name string
		cfg  driver.InputConfig
		want driver.Color
	}{
		{
			name: "opaque caret preserved",
			cfg:  driver.InputConfig{CaretColor: accent, AccentColor: accent},
			want: accent,
		},
		{
			name: "translucent selection fallback opacified",
			cfg:  driver.InputConfig{SelectionColor: driver.RGBA(0x4e5397, 0.09), AccentColor: accent},
			want: accent,
		},
		{
			name: "translucent explicit caret preserved on normal input",
			cfg:  driver.InputConfig{CaretColor: driver.RGBA(0x1f6feb, 0.25), AccentColor: accent},
			want: driver.RGBA(0x1f6feb, 0.25),
		},
		{
			name: "core transparent explicit caret preserved on normal input",
			cfg:  driver.InputConfig{CaretColor: clearZero, AccentColor: accent},
			want: clearZero,
		},
		{
			name: "zero-alpha explicit caret preserved on normal input",
			cfg:  driver.InputConfig{CaretColor: clearWhite, AccentColor: accent},
			want: clearWhite,
		},
		{
			name: "zero-alpha selection falls back to accent",
			cfg:  driver.InputConfig{SelectionColor: clearWhite, AccentColor: accent},
			want: accent,
		},
		{
			name: "core transparent selection falls back to accent",
			cfg:  driver.InputConfig{SelectionColor: clearZero, AccentColor: accent},
			want: accent,
		},
		{
			name: "hidden caret with clear selection uses accent",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: clearWhite, AccentColor: accent},
			want: accent,
		},
		{
			name: "hidden caret ignores selection color in favor of accent",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: custom, AccentColor: accent},
			want: accent,
		},
		{
			name: "hidden caret honors explicit visible caret color",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: clearWhite, CaretColor: driver.RGBA(0x1f6feb, 0.4), AccentColor: accent},
			want: custom,
		},
		{
			name: "hidden caret with zero-alpha caret color falls back to accent",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: clearWhite, CaretColor: clearWhite, AccentColor: accent},
			want: accent,
		},
		{
			name: "translucent accent fallback opacified",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: clearWhite, AccentColor: driver.RGBA(0x4e5397, 0.5)},
			want: accent,
		},
		{
			name: "all unset or zero-alpha returns zero for UIKit default",
			cfg:  driver.InputConfig{HideCaret: true, SelectionColor: clearWhite},
			want: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := inputTintColor(tc.cfg); got != tc.want {
				t.Fatalf("inputTintColor(%+v) = %08x, want %08x", tc.cfg, uint32(got), uint32(tc.want))
			}
		})
	}
}
