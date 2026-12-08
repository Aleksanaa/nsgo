//go:build darwin

package apple

import "sync"

const gameKitPath = "/System/Library/Frameworks/GameKit.framework/GameKit"

// GameServicesAvailable is Environment.CanUseGameServices: whether GameKit
// loads on this macOS, iOS or tvOS device and exposes GKLocalPlayer.
var (
	GameServicesAvailableOnce sync.Once
	GameServicesAvailableVal  bool
)

func GameServicesAvailable() bool {
	GameServicesAvailableOnce.Do(func() {
		GameServicesAvailableVal = func() bool {
			if _, err := loadOptional(gameKitPath); err != nil {
				return false
			}
			return Class("GKLocalPlayer") != 0
		}()
	})
	return GameServicesAvailableVal
}
