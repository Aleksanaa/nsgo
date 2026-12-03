//go:build !unix

package main

import "errors"

// replaceProcess cannot replace nsgo here: runWasmExec runs program as a child instead.
func replaceProcess(string, []string, []string) error { return errors.ErrUnsupported }
