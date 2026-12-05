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
