package ios

import "sync"

// quitLifecycle tracks whether OnQuit handlers have already run for the
// current stay in the background, so duplicate background signals
// (sceneDidEnterBackground: followed by UIApplicationDidEnterBackgroundNotification)
// and an immediate applicationWillTerminate: do not double-run OnQuit, while
// returning to the foreground re-arms it for the next background transition.
type quitLifecycle struct {
	mu     sync.Mutex
	hidden bool
}

// enterBackground runs hide once when transitioning into the background and
// marks the current background stay as hidden. Repeated calls before
// enterForeground return false without running hide again.
func (q *quitLifecycle) enterBackground(hide func()) bool {
	q.mu.Lock()
	if q.hidden {
		q.mu.Unlock()
		return false
	}
	q.hidden = true
	q.mu.Unlock()
	if hide != nil {
		hide()
	}
	return true
}

// enterForeground re-arms background quit handling when the app returns to the
// foreground or becomes active again.
func (q *quitLifecycle) enterForeground() {
	q.mu.Lock()
	q.hidden = false
	q.mu.Unlock()
}

// terminate shuts the engine down on termination. If OnQuit already ran during
// the current background stay without returning to the foreground, it calls
// closeAfterHide so OnQuit does not run a second time; otherwise it calls
// closeNormal so OnQuit runs as usual.
func (q *quitLifecycle) terminate(closeNormal, closeAfterHide func()) {
	q.mu.Lock()
	alreadyHidden := q.hidden
	q.hidden = false
	q.mu.Unlock()
	if alreadyHidden {
		if closeAfterHide != nil {
			closeAfterHide()
		}
		return
	}
	if closeNormal != nil {
		closeNormal()
	}
}
