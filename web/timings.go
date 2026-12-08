package web

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/webload"
)

// Timings holds the browser loader's startup milestones, each measured from
// the page's time origin (core.ProcessStart). Fields are zero on non-web
// targets or when the loader did not record a mark.
type Timings struct {
	FetchStart  time.Duration
	ResponseEnd time.Duration
	CompileEnd  time.Duration
	MainStart   time.Duration
}

// LoadTimings returns the browser loader's startup milestones from the
// performance marks set while fetching, compiling and starting the WebAssembly
// module. It returns the zero value on non-web targets.
func LoadTimings() Timings {
	fetchStart, responseEnd, compileEnd, mainStart := webload.Read()
	return Timings{
		FetchStart:  fetchStart,
		ResponseEnd: responseEnd,
		CompileEnd:  compileEnd,
		MainStart:   mainStart,
	}
}
