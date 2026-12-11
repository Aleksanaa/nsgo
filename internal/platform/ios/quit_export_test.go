//go:build ios && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// EnterBackgroundForTest simulates the app entering the background through
// both the scene delegate's sceneDidEnterBackground: and UIKit's
// UIApplicationDidEnterBackgroundNotification, as UIKit delivers when the user
// leaves the app.
func EnterBackgroundForTest() {
	onMainSync(func() {
		if runner != nil && runner.window != 0 {
			scene := runner.window.Send(sel("windowScene"))
			if scene != 0 {
				delegate := scene.Send(sel("delegate"))
				if delegate != 0 && objc.Send[bool](delegate, sel("respondsToSelector:"), sel("sceneDidEnterBackground:")) {
					delegate.Send(sel("sceneDidEnterBackground:"), scene)
				}
			}
		}
		center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
		center.Send(sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationDidEnterBackgroundNotification"), app)
	})
}

// EnterForegroundForTest simulates the app returning to the foreground and
// becoming active again, re-arming background OnQuit handling.
func EnterForegroundForTest() {
	onMainSync(func() {
		if runner != nil && runner.window != 0 {
			scene := runner.window.Send(sel("windowScene"))
			if scene != 0 {
				delegate := scene.Send(sel("delegate"))
				if delegate != 0 && objc.Send[bool](delegate, sel("respondsToSelector:"), sel("sceneWillEnterForeground:")) {
					delegate.Send(sel("sceneWillEnterForeground:"), scene)
				}
			}
		}
		center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
		center.Send(sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationWillEnterForegroundNotification"), app)
		center.Send(sel("postNotificationName:object:"), apple.Global(uikitPath, "UIApplicationDidBecomeActiveNotification"), app)
	})
}
