package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// inputConfigContentOnly reports whether next differs from prev only in Content
// (the layout rect inside the input view), so an already-configured native
// editor only needs its frame laid out again without re-applying text
// attributes or keyboard traits that could disturb an active IME or dictation
// session.
func inputConfigContentOnly(configured bool, prev, next driver.InputConfig) bool {
	if !configured {
		return false
	}
	prev.Content = next.Content
	return prev.Equal(next)
}
