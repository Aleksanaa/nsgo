package moduletest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestApplePoolPushPopRequireLockedOSThread checks every non-test Go file in
// internal/platform/apple so that no function calls poolPush or poolPop without
// locking the OS thread in the same function scope (all other callers should
// use WithPool).
func TestApplePoolPushPopRequireLockedOSThread(t *testing.T) {
	dir := filepath.Join(moduleRoot, "internal", "platform", "apple")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	checkedCalls := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		checkScope := func(scopeName string, body *ast.BlockStmt) {
			if body == nil {
				return
			}
			var lockPos token.Pos
			var poolCalls []token.Pos
			ast.Inspect(body, func(n ast.Node) bool {
				if _, isLit := n.(*ast.FuncLit); isLit {
					// Nested closures have their own goroutine/call context and are checked separately.
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fn := call.Fun.(type) {
				case *ast.Ident:
					if fn.Name == "poolPush" || fn.Name == "poolPop" {
						poolCalls = append(poolCalls, call.Pos())
					}
				case *ast.SelectorExpr:
					if pkg, ok := fn.X.(*ast.Ident); ok && pkg.Name == "runtime" && fn.Sel.Name == "LockOSThread" {
						if !lockPos.IsValid() {
							lockPos = call.Pos()
						}
					}
				}
				return true
			})
			if len(poolCalls) == 0 {
				return
			}
			checkedCalls += len(poolCalls)
			if !lockPos.IsValid() {
				t.Errorf("%s (%s): calls poolPush/poolPop without runtime.LockOSThread in the same function; use WithPool instead",
					fset.Position(poolCalls[0]), scopeName)
				return
			}
			for _, p := range poolCalls {
				if p < lockPos {
					t.Errorf("%s (%s): calls poolPush/poolPop before runtime.LockOSThread at %s",
						fset.Position(p), scopeName, fset.Position(lockPos))
				}
			}
		}

		ast.Inspect(file, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				checkScope(fn.Name.Name, fn.Body)
			case *ast.FuncLit:
				checkScope("func literal", fn.Body)
			}
			return true
		})
	}
	if checkedCalls == 0 {
		t.Fatal("found no poolPush/poolPop calls in internal/platform/apple; test may be out of date")
	}
}
