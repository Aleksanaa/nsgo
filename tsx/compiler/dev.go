//go:build nsgodev

package compiler

import (
	"bufio"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx"
	"github.com/nsgo-dev/nsgo/tsx/pkg"
)

// devServer is nsgo dev's server, set with -ldflags -X for targets that
// pass the app no environment, as nsgo's own; NSGO_DEV_SERVER overrides
// it, and on the web the page's origin is it.
var devServer = ""

// devLimits, set by the TSX plugin's limits under nsgo dev, has the app run sandboxed within
// them (tsx.ParseLimits), held to devCapabilities, the plugin's capabilities
// setting as base64url JSON, when it declares any.
var devLimits, devCapabilities string

// run runs bundle code under nsgo dev: each bundle the server compiles
// from a save replaces it, in a VM of its own, with no Go build.
func run(cx *core.Scope, entry, code string) core.Node {
	server := devServer
	if s := os.Getenv("NSGO_DEV_SERVER"); s != "" {
		server = s
	}
	if server == "" {
		server = pageOrigin()
	}
	if server == "" {
		return tsx.App(entry, code)(cx)
	}
	if devLimits != "" {
		s := devSandbox()
		current := core.NewSignal(cx, code)
		go followBundles(server, entry, func(next string) { cx.Post(func() { current.Set(next) }) })
		return core.Dynamic(func(cx *core.Scope) core.Node { return tsx.Sandboxed(entry, current.Get(), s)(cx) })
	}
	if hot(code) {
		// A hot bundle updates in place: what did not change keeps its
		// state.
		app, update := tsx.Hot(entry, code)
		go followBundles(server, entry, func(next string) { cx.Post(func() { update(next) }) })
		return app(cx)
	}
	current := core.NewSignal(cx, code)
	go followBundles(server, entry, func(next string) { cx.Post(func() { current.Set(next) }) })
	return core.Dynamic(func(cx *core.Scope) core.Node { return tsx.App(entry, current.Get())(cx) })
}

// devSandbox is the sandbox the TSX plugin's limits run the app in: what a
// host's View would give a package of it, but for every module.
func devSandbox() tsx.Sandbox {
	limits, err := tsx.ParseLimits(devLimits)
	if err != nil {
		panic(err)
	}
	s := tsx.Sandbox{Limits: &limits, Modules: []string{"*"}}
	if devCapabilities != "" {
		data, err := base64.RawURLEncoding.DecodeString(devCapabilities)
		if err != nil {
			panic(err)
		}
		caps, _, err := pkg.ParseCapabilities(data, false)
		if err != nil {
			panic(err)
		}
		s.Capabilities = &caps
	}
	return s
}

// hot reports whether a bundle was compiled for hot updates
// (CompileHot).
func hot(code string) bool { return strings.Contains(code[:min(len(code), 64)], "__nsgo_hot") }

// followBundles reads the server's events, reconnecting while it runs,
// and gives update each new bundle of entry.
func followBundles(server, entry string, update func(string)) {
	for {
		_, events, err := core.DevFetch(http.MethodGet, server+"/_nsgo/events", "", nil)
		if err == nil {
			sc := bufio.NewScanner(events)
			sc.Buffer(make([]byte, 1<<16), 16<<20)
			for sc.Scan() {
				data, ok := strings.CutPrefix(sc.Text(), "data: ")
				// The TSX plugin's event and file (tsx/cmd/nsgo-tsx).
				if !ok || data != "tsx "+entry {
					continue
				}
				if status, b, err := core.DevFetch(http.MethodGet, server+"/_nsgo/plugin/tsx/"+url.PathEscape(entry), "", nil); err == nil {
					code, err := io.ReadAll(b)
					b.Close()
					if err == nil && status == http.StatusOK {
						update(string(code))
					}
				}
			}
			events.Close()
		}
		time.Sleep(time.Second)
	}
}
