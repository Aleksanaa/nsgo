//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest

package driver

// TraceCauses has commits record what they followed from in MountBatch.Causes: nsgo dev -trace and nsgo test -trace set it. While it is unset, a signal's write and a computation's run cost one check of it.
var TraceCauses bool

// DevToolsAvailable is true in dev and test builds and false in nsgo build releases (nsgo_release), letting Go's compiler eliminate DevTools hooks and geometry observers from release binaries.
const DevToolsAvailable = true
