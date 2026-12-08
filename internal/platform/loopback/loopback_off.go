//go:build nsgo_noauthsession

package loopback

import "github.com/nsgo-dev/nsgo/internal/driver"

// Sessions is inactive in release builds that omit auth sessions (nsgo_noauthsession).
type Sessions struct{}

// Has reports false when auth sessions are omitted.
func (*Sessions) Has(uint32) bool { return false }

// Handle reports failure when auth sessions are omitted.
func (*Sessions) Handle(id uint32, r driver.AuthRequest, _ func(string, func(bool)), _ string, dispatch func(driver.Event)) {
	if r.Command == driver.AuthStart && dispatch != nil {
		dispatch(driver.AuthEnd(id, driver.AuthFailed, "auth sessions disabled"))
	}
}

// Close is a no-op when auth sessions are omitted.
func (*Sessions) Close() {}
