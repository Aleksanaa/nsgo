package bundler

import "github.com/MoeForge/moejs/syntax"

// The bindings of a module, enough to resolve tags and refs as NSH's
// compiler does with Oxc's scopes: what a name means at a place is its
// innermost declaration around it.

// scopeRange is where a scope's names are visible.
type scopeRange struct {
	start, end int
	function   bool // a function's or the program's, where var declares
}

// declaration is one name a scope declares.
type declaration struct {
	scope scopeRange
	fixed bool // const, a function or a class: a ref cannot assign it
}

// bindings are a module's declarations by name.
type bindings struct {
	scopes []scopeRange
	names  map[string][]declaration
}

func newBindings(prog *syntax.Script, length int) *bindings {
	b := &bindings{names: map[string][]declaration{}}
	b.scopes = append(b.scopes, scopeRange{0, length, true})
	walk(prog, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Function:
			b.scopes = append(b.scopes, scopeRange{n.Pos, n.End, true})
		case *syntax.BlockStmt:
			b.scopes = append(b.scopes, scopeRange{n.Pos, n.End, false})
		}
		return true
	})
	walk(prog, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.VarDecl:
			for _, d := range n.Decls {
				b.pattern(d.Target, n.Pos, n.Kind == syntax.DeclVar, n.Kind == syntax.DeclConst)
			}
		case *syntax.FuncDecl:
			if id := n.Func.Name; id != nil {
				b.declare(id.Name, max(n.Pos-1, 0), false, true)
			}
		case *syntax.ClassDecl:
			if id := n.Class.Name; id != nil {
				b.declare(id.Name, max(n.Pos-1, 0), false, true)
			}
		case *syntax.Function:
			for _, p := range n.Params {
				b.pattern(p, n.Pos, true, false)
			}
			if n.Rest != nil {
				b.pattern(n.Rest, n.Pos, true, false)
			}
		case *syntax.TryStmt:
			if n.Param != nil && n.Handler != nil {
				b.pattern(n.Param, n.Handler.Pos, false, false)
			}
		}
		return true
	})
	return b
}

// pattern declares the names a binding target names.
func (b *bindings) pattern(target syntax.Pattern, at int, function, fixed bool) {
	for _, id := range syntax.BoundNames(target) {
		b.declare(id.Name, at, function, fixed)
	}
}

// declare declares name in the innermost scope around at: a function's
// for var and parameters, a block's otherwise.
func (b *bindings) declare(name string, at int, function, fixed bool) {
	best := b.scopes[0]
	for _, s := range b.scopes {
		if s.start <= at && at < s.end && (s.function || !function) && s.end-s.start < best.end-best.start {
			best = s
		}
	}
	b.names[name] = append(b.names[name], declaration{best, fixed})
}

// lookup returns the innermost declaration of name visible at at.
func (b *bindings) lookup(name string, at int) (declaration, bool) {
	var found declaration
	ok := false
	for _, d := range b.names[name] {
		if d.scope.start <= at && at < d.scope.end && (!ok || d.scope.end-d.scope.start < found.scope.end-found.scope.start) {
			found, ok = d, true
		}
	}
	return found, ok
}
