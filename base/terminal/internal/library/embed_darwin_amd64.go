//go:build darwin && !ios && amd64 && !nsgo_ghosttyfile

package library

import _ "embed"

// name is the library's file name on the platform.
const name = "libghostty-vt.dylib"

//go:embed lib/darwin-amd64/libghostty-vt.dylib
var embedded []byte
