package bundler

import "github.com/MoeForge/moejs/syntax"

// walk calls fn for n and the nodes under it, depth first; fn returning
// false skips a node's children.
func walk(n syntax.Node, fn func(syntax.Node) bool) { syntax.Inspect(n, fn) }

// parse parses src, a module after esbuild's transform, as a script.
func parse(name, src string) (*syntax.Script, error) {
	return syntax.ParseScript(name, src, syntax.Options{})
}

// span0 and span1 are where a node starts and ends in its source.
func span0(n syntax.Node) int { p, _ := n.Range(); return p }
func span1(n syntax.Node) int { _, e := n.Range(); return e }
