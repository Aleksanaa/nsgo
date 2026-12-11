//go:build !nsgodev

package core

type devKeepState struct{}

type devWindowSnapshot struct{}

type devWindowTrack struct{}

func (*runtime) restoreDevWindowState(*WindowOptions, bool) (devWindowTrack, devWindowSnapshot) {
	return devWindowTrack{}, devWindowSnapshot{}
}

func (*Window) attachDevWindowState(devWindowTrack, devWindowSnapshot, bool) {}

func (*Window) releaseDevWindowState() {}

func (*Tree) recordDevWindowState(Environment) {}

// DevKeep preserves sig's value across nsgo dev restarts under key as JSON.
// Outside nsgo dev builds it does nothing.
func DevKeep[T any](*Scope, string, *Signal[T]) {}

// DevKeepFunc preserves state across nsgo dev restarts under key as JSON.
// Outside nsgo dev builds it does nothing.
func DevKeepFunc[T any](*Scope, string, func() T, func(T)) {}

// DevKeepNav is base.NewNav's dev-restart stack persistence.
// Outside nsgo dev builds it does nothing.
func DevKeepNav[R any](*Scope, func() []R, func([]R)) {}
