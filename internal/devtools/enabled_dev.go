//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest

package devtools

// Enabled has core record what DevTools show, and register its trees: nsgo's dev client sets it under nsgo dev -devtools, -automation and -trace, before any graph starts. While it is unset, core records nothing and pays one check where it would.
var Enabled bool

// Available is true in dev and test builds and false in nsgo build releases (nsgo_release), letting Go's compiler eliminate DevTools recording and surface registration from release binaries.
const Available = true
