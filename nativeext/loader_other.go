//go:build !((darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64)))

package nativeext

// Supported reports whether the current build target supports loading
// in-process desktop native extensions.
const Supported = false
