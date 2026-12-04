//go:build windows

package windows

import "testing"

func TestCSSContentSize(t *testing.T) {
	size, err := cssContentSize(`{"cssContentSize":{"x":0,"y":0,"width":400,"height":4000},"contentSize":{"width":800,"height":8000}}`)
	if err != nil || size.Width != 400 || size.Height != 4000 {
		t.Errorf("cssContentSize = %v, %v; want 400x4000 CSS pixels", size, err)
	}
	if _, err := cssContentSize(`{"cssContentSize":{"width":0,"height":0}}`); err == nil {
		t.Error("an empty page measured")
	}
}
