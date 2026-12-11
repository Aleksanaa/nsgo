package nsgotest_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestBackendSDKMinimalReferencePassesContract verifies that a minimal external-style
// reference configuration using only public packages (core and nsgotest, with zero
// internal/ imports) passes the full shared backend contract suite under restricted
// capability profiles, and exercises public host/clock contract hooks.
func TestBackendSDKMinimalReferencePassesContract(t *testing.T) {
	// Restricted minimal capability profiles mirror a lightweight headless or
	// embedded third-party backend without WebView, GPU, RenderDrawing, or
	// platform sign-in services.
	t.Run("minimal_headless_touch", func(t *testing.T) {
		nsgotest.RunBackendContract(t,
			nsgotest.Environment(core.Environment{
				OS:                core.OSLinux,
				Idiom:             core.IdiomPhone,
				HasWebView:        false,
				CanRenderDrawings: false,
				SignInWithApple:   false,
			}),
			nsgotest.NoGPU(),
		)
	})

	t.Run("minimal_headless_desktop", func(t *testing.T) {
		nsgotest.RunBackendContract(t,
			nsgotest.Environment(core.Environment{
				OS:                core.OSLinux,
				Idiom:             core.IdiomDesktop,
				HardwareKeyboard:  true,
				HasWebView:        false,
				CanRenderDrawings: false,
				SignInWithApple:   false,
			}),
			nsgotest.NoGPU(),
		)
	})

	t.Run("public_host_and_manual_clock_hooks", func(t *testing.T) {
		clk := core.NewManualClock(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
		host := core.NewHost()
		host.Handle("backend.ping", func(call *core.HostCall) {
			call.Resolve(map[string]any{"ok": true})
		})

		var (
			scope    *core.Scope
			replySig *core.Signal[string]
		)
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			scope = cx
			replySig = core.NewSignal(cx, "idle")
			return core.View{
				Style: core.Style{Width: core.Pt(240), Height: core.Pt(80)},
				Children: []core.Node{
					core.Text{TestID: "status", ContentFunc: replySig.Get},
				},
			}
		}, nsgotest.Size(240, 80), nsgotest.Clock(clk), nsgotest.Host(host), nsgotest.NoGPU())

		app.Post(func() {
			scope.CallHost("backend.ping", nil, func(res any, err error) {
				if err != nil {
					replySig.Set("err:" + err.Error())
					return
				}
				if m, ok := res.(map[string]any); ok {
					if okVal, _ := m["ok"].(bool); okVal {
						replySig.Set("pong")
					}
				}
			})
		})
		app.Settle()

		if got := app.Find("id:status").Text; got != "pong" {
			t.Fatalf("host call status = %q, want %q", got, "pong")
		}
		if app.Clock != clk {
			t.Fatal("app.Clock did not bind the caller-supplied ManualClock")
		}
	})
}

// TestBackendSDKBoundaryDecoupledFromNativeExt verifies that the app-level
// desktop nativeext C ABI package stays strictly decoupled from NSGo's internal
// backend, driver, engine, and testhost packages across all source files.
func TestBackendSDKBoundaryDecoupledFromNativeExt(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("host source tree is not mounted in js/wasm sandbox")
	}

	const modulePrefix = "github.com/nsgo-dev/nsgo/"
	forbiddenPrefixes := []string{
		modulePrefix + "internal/driver",
		modulePrefix + "internal/engine",
		modulePrefix + "internal/backend",
		modulePrefix + "internal/testhost",
		modulePrefix + "internal/platform/",
	}

	nativeextDir := filepath.Join("..", "nativeext")
	entries, err := os.ReadDir(nativeextDir)
	if err != nil {
		t.Fatalf("read nativeext directory: %v", err)
	}

	fset := token.NewFileSet()
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(nativeextDir, name)
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse imports of %s: %v", path, err)
		}
		checked++
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("unquote import %s in %s: %v", spec.Path.Value, path, err)
			}
			for _, bad := range forbiddenPrefixes {
				if imp == bad || strings.HasPrefix(imp, bad) {
					t.Errorf("nativeext/%s imports backend/protocol package %q; nativeext must stay strictly separate from the Backend SDK boundary", name, imp)
				}
			}
			if strings.HasPrefix(imp, modulePrefix) && imp != modulePrefix+"core" {
				t.Errorf("nativeext/%s imports unexpected module package %q; expected only core", name, imp)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no non-test Go files found in nativeext/")
	}

	// Verify that this boundary test itself imports no internal/ packages,
	// demonstrating external-module conformance with only public imports.
	selfPath := "backend_sdk_boundary_test.go"
	selfFile, err := parser.ParseFile(fset, selfPath, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse imports of %s: %v", selfPath, err)
	}
	for _, spec := range selfFile.Imports {
		imp, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("unquote import %s in %s: %v", spec.Path.Value, selfPath, err)
		}
		if strings.HasPrefix(imp, modulePrefix+"internal/") {
			t.Errorf("%s imports internal package %q; Backend SDK contract reference must use public packages only", selfPath, imp)
		}
	}
}
