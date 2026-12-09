//go:build !(linux && !android) && !windows

package icu

// load reports no ICU: the other backends have a tokenizer of their own or
// none of ICU's C API to call.
func load() bool { return false }
