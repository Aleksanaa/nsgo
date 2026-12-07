//go:build ios && !tvos && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// ViewAccessibilityForTest reads a view's native label and reports whether the
// view is an accessibility element that none of its ancestors flatten or hide.
func ViewAccessibilityForTest(testID string) (label string, exposed, ok bool) {
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.viewProps().TestID != testID {
				continue
			}
			ok = true
			label = apple.GoString(v.native.Send(sel("accessibilityLabel")))
			if !objc.Send[bool](v.native, sel("isAccessibilityElement")) {
				return
			}
			for p := v.native; p != 0; p = p.Send(selSuperview) {
				if objc.Send[bool](p, sel("accessibilityElementsHidden")) ||
					(p != v.native && objc.Send[bool](p, sel("isAccessibilityElement"))) {
					return
				}
			}
			exposed = true
			return
		}
	})
	return
}
