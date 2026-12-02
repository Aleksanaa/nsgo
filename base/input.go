package base

import "github.com/nsgo-dev/nsgo/core"

// Input is the platform's text field, a single line unless Multiline: a
// control the core mounts natively. With Value it is controlled: the app
// updates the value in OnChange. It has Hooks' fields itself, ClassFunc,
// PartStates, OnFocus, OnBlur and OnKeyDown, rather than embedding them.
type Input = core.Input
