package core

import (
	"path"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// maxRan is how many of a commit's computations its causes name, the longest first.
const maxRan = 20

// causeDepth is how many callers of a signal's Set a write keeps, to find the app's line among them.
const causeDepth = 12

// causes are what the graph did since a tree last committed, recorded while driver.TraceCauses is set.
type causes struct {
	// writes count the writes by site, read as each write is made: a script's line is the one running then (RegisterScriptSite).
	writes                  map[string]int
	memos, renders, effects int
	layout                  time.Duration
}

// noteWrite records the line that called a signal's Set.
func (rt *runtime) noteWrite() {
	var pcs [causeDepth]uintptr
	// Skip runtime.Callers, noteWrite and Set.
	n := goruntime.Callers(3, pcs[:])
	if rt.causes.writes == nil {
		rt.causes.writes = map[string]int{}
	}
	rt.causes.writes[causeSite(pcs[:n])]++
}

// noteRun counts a computation's run by its kind.
func (rt *runtime) noteRun(k compKind) {
	switch k {
	case memoKind:
		rt.causes.memos++
	case renderEffect:
		rt.causes.renders++
	default:
		rt.causes.effects++
	}
}

// takeCauses returns what the graph did since it was last asked, its writes merged by their site, and forgets it.
func (rt *runtime) takeCauses() *driver.Causes {
	c := &driver.Causes{Memos: rt.causes.memos, Renders: rt.causes.renders, Effects: rt.causes.effects, Layout: rt.causes.layout}
	if rt.dev != nil {
		c.Ran = rt.dev.takeRan(maxRan)
	}
	c.Triggers = rt.takeCommitTriggers(maxRan)
	for site, n := range rt.causes.writes {
		c.Writes = append(c.Writes, driver.Write{Site: site, Count: n})
	}
	// Map order is random: sites sort by count, then name, so a trace reads the same each run.
	slices.SortFunc(c.Writes, func(a, b driver.Write) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Site, b.Site)
	})
	rt.causes = causes{}
	return c
}

// nsgoPackage is the prefix of NSGo's packages' import paths.
const nsgoPackage = "github.com/nsgo-dev/nsgo/"

// runsApps reports whether fn, a function's full name, is in core, NSGo's internal packages, nsgotest or the nsgo package, which run apps rather than being them.
func runsApps(fn string) bool {
	return strings.HasPrefix(fn, "github.com/nsgo-dev/nsgo.") || strings.HasPrefix(fn, nsgoPackage+"core.") ||
		strings.HasPrefix(fn, nsgoPackage+"internal/") || strings.HasPrefix(fn, nsgoPackage+"nsgotest.")
}

// causeSite is the first caller outside the packages that run apps (runsApps), as dir/file.go:line; with none, as an animation's write has, the outermost of NSGo's functions it saw.
func causeSite(pcs []uintptr) string { return appFrame(pcs, fileSite, scriptFileSite) }

// appFrame is the first of pcs outside the packages that run apps (runsApps), as goSite formats a Go frame's file and scriptSite a script's (RegisterScriptSite); with none, the outermost of NSGo's functions among them.
func appFrame(pcs []uintptr, goSite, scriptSite func(file string, line int) string) string {
	frames := goruntime.CallersFrames(pcs)
	last := ""
	for {
		f, more := frames.Next()
		if f.Function == "" {
			break
		}
		if !runsApps(f.Function) && !strings.HasPrefix(f.Function, "runtime.") {
			// A script runtime's Go runs a script: its line is the script's running now.
			if file, line, ok := scriptSiteOf(f.Function); ok {
				return scriptSite(file, line)
			}
			return goSite(f.File, f.Line)
		}
		if strings.HasPrefix(f.Function, "github.com/nsgo-dev/nsgo") {
			last = strings.TrimPrefix(strings.TrimPrefix(f.Function, nsgoPackage), "github.com/nsgo-dev/")
		}
		if !more {
			break
		}
	}
	if last == "" {
		return "unknown"
	}
	return last
}

// fileSite is a line of a Go file as traces name it: dir/file.go:line. The runtime names a file by its absolute path, or with -trimpath by its module's path and the file's path in it, so the site is the same either way.
func fileSite(file string, line int) string {
	file = filepath.ToSlash(file)
	site := path.Base(file)
	if dir := path.Dir(file); dir != "." && dir != "/" {
		site = path.Base(dir) + "/" + site
	}
	return site + ":" + strconv.Itoa(line)
}

// scriptFileSite is a line of a script as traces name it: its path as its runtime names it (RegisterScriptSite) when that is relative to the app already, else dir/file:line.
func scriptFileSite(file string, line int) string {
	if !filepath.IsAbs(file) {
		return file + ":" + strconv.Itoa(line)
	}
	return fileSite(file, line)
}

// scriptSite is a runtime that runs scripts in Go: the frames of its package, or of a package under it, are its scripts', at the line site returns.
type scriptSite struct {
	pkg  string
	site func() (file string, line int, ok bool)
}

var (
	scriptSitesMu sync.Mutex
	// scriptSites are the registered runtimes, read without a lock as sites are taken.
	scriptSites atomic.Pointer[[]scriptSite]
)

// RegisterScriptSite has DevTools and traces name the line of a script where they would name the Go that runs it: the Go of package pkg, or of a package under it, runs scripts, such as an interpreter's binding, and site returns the file and line of the one running now, ok false while none runs. Registering pkg again replaces its site; site may be called on any graph's goroutine. It reports whether the process records sites, as DevTools and traces do from before any graph starts: only then is site called, so a runtime that pays to follow its scripts' callers need do so only when it returns true.
func RegisterScriptSite(pkg string, site func() (file string, line int, ok bool)) bool {
	scriptSitesMu.Lock()
	defer scriptSitesMu.Unlock()
	var next []scriptSite
	if p := scriptSites.Load(); p != nil {
		next = slices.DeleteFunc(slices.Clone(*p), func(s scriptSite) bool { return s.pkg == pkg })
	}
	next = append(next, scriptSite{pkg, site})
	scriptSites.Store(&next)
	return devtools.Enabled || driver.TraceCauses
}

// scriptSiteOf returns the line of the script running now when fn, a frame's function, is a registered script runtime's (RegisterScriptSite).
func scriptSiteOf(fn string) (file string, line int, ok bool) {
	p := scriptSites.Load()
	if p == nil {
		return "", 0, false
	}
	for _, s := range *p {
		if rest, found := strings.CutPrefix(fn, s.pkg); found && rest != "" && (rest[0] == '.' || rest[0] == '/') {
			return s.site()
		}
	}
	return "", 0, false
}

// pathSite is a line of a file as DevTools send it, whole, so the page can open it in an editor.
func pathSite(file string, line int) string { return file + ":" + strconv.Itoa(line) }
