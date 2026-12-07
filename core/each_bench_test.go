package core

import (
	"fmt"
	"slices"
	"testing"
)

// BenchmarkEach is NSH's bench_dom_each on core: an Each of 10,000 keyed
// rows, one change and a commit per op.
func BenchmarkEach(b *testing.B) {
	const count = 10000
	type item struct{ key, value int }
	base := make([]item, count)
	for i := range base {
		base[i] = item{i, i}
	}
	ops := map[string]func(i int, cur []item) []item{
		"update_one": func(i int, cur []item) []item {
			n := slices.Clone(cur)
			n[count/2].value = -i - 1
			return n
		},
		"append_one": func(i int, cur []item) []item {
			if len(cur) > count {
				return slices.Clone(cur[:count])
			}
			return append(slices.Clone(cur), item{count + 1, 0})
		},
		"prepend_one": func(i int, cur []item) []item {
			if len(cur) > count {
				return slices.Clone(cur[1:])
			}
			return append([]item{{-1, 0}}, cur...)
		},
		"swap_mid": func(i int, cur []item) []item {
			n := slices.Clone(cur)
			n[1], n[count-2] = n[count-2], n[1]
			return n
		},
		"reverse": func(i int, cur []item) []item {
			n := slices.Clone(cur)
			slices.Reverse(n)
			return n
		},
		"clear": func(i int, cur []item) []item {
			if len(cur) == 0 {
				return base
			}
			return nil
		},
	}
	for _, name := range []string{"update_one", "append_one", "prepend_one", "swap_mid", "reverse", "clear"} {
		b.Run(name, func(b *testing.B) {
			var list *Signal[[]item]
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				list = NewSignalFunc(cx, base, nil)
				return View{Children: []Node{Each(list.Get, func(it item) int { return it.key },
					func(cx *Scope, it func() item, _ func() int) Node {
						return View{Style: Style{Height: Pt(1)}}
					})}}
			})
			commitEach(b, tree, func(i int) { list.Set(ops[name](i, list.GetUntracked())) })
		})
	}
}

// BenchmarkElementRemoveAll takes 10,000 elements out one by one, front
// first, then puts them back, as an imperative caller does.
func BenchmarkElementRemoveAll(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var parent *Element
			var kids []*Element
			tree := benchTree(b, Size{Width: 400, Height: 800}, func(cx *Scope) Node {
				parent = NewElement(cx, View{})
				for range count {
					k := NewElement(cx, View{Style: Style{Height: Pt(1)}})
					parent.Insert(k, nil)
					kids = append(kids, k)
				}
				return parent
			})
			commitEach(b, tree, func(i int) {
				if i%2 == 0 {
					for _, k := range kids {
						parent.Remove(k)
					}
				} else {
					for _, k := range kids {
						parent.Insert(k, nil)
					}
				}
			})
		})
	}
}
