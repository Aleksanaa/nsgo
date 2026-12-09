//go:build !windows && !unix

package main

func enableVT() bool   { return true }
func stderrWidth() int { return 0 }
