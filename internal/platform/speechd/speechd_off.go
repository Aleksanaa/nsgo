//go:build nsgo_nospeak

package speechd

import "github.com/nsgo-dev/nsgo/internal/driver"

// Available reports false when speech synthesis is omitted (nsgo_nospeak).
func Available() bool { return false }

// Handle is inactive when speech synthesis is omitted (nsgo_nospeak).
func Handle(id uint32, r driver.SpeakRequest, dispatch func(driver.Event)) {
	if r.Command != driver.SpeakStop && dispatch != nil {
		dispatch(driver.Event{Kind: driver.EventSpeak, Count: id, Data: &driver.SpeakEvent{Error: driver.SpeakUnavailable}})
	}
}
