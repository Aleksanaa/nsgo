//go:build !darwin || ios

package nsgotest

import "os"

func mainHeadless(run func() int) { os.Exit(run()) }
