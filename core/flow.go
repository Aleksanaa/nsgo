package core

import "reflect"

// Regions are spans of their parent's children that change: each owns
// the scope its nodes were built under and disposes it when they go.

// Dynamic builds its nodes again whenever what fn read changes. The nodes it built before go first, so their bindings never run against what replaced them.
type Dynamic func(cx *Scope) Node

// Render implements Node.
func (d Dynamic) Render(*Scope) Node { return d }

// Show builds Then while When is true and Else otherwise. Each branch is built only when When changes, and goes before its bindings can run again, so a binding in Then never runs once When has turned false.
type Show struct {
	When func() bool
	Then func(cx *Scope) Node
	Else func(cx *Scope) Node
}

// Render implements Node.
func (s Show) Render(*Scope) Node { return s }

// Catch builds Try and, when it or anything under it panics, Fallback instead, disposing what failed before its bindings can run again. Calling reset builds Try again.
//
// Catch isolates the failed subtree and disposes its scope (running its
// cleanups), but does not roll back Signal.Set calls already made to signals
// outside Try before the panic. Keep boundary-local state inside Try so
// disposal discards it on failure, or reset shared signals in Fallback before
// calling reset.
type Catch struct {
	Try      func(cx *Scope) Node
	Fallback func(cx *Scope, err error, reset func()) Node
}

// Render implements Node.
func (c Catch) Render(*Scope) Node { return c }

// Each builds a row per item, matched to items by key: a row whose key
// stays is kept and moved, its item and index updated; rows are built for
// new keys and disposed for keys gone. An item of plain values (numbers,
// strings, and arrays and structs of them) updates its row only when it
// changes; any other item, which may point at what changed, every time
// the items are read again. Go methods cannot take type
// parameters, so Each is a function.
func Each[T any, K comparable](items func() []T, key func(T) K,
	row func(cx *Scope, item func() T, index func() int) Node) Node {
	return &each[T, K]{items: items, key: key, row: row}
}

// AfterEachRow returns a copy of node, an Each, that builds after's node after each of its rows, from the node the row built and under the row's scope, so it moves and goes with its row. For any other node it returns node and false. WrapRegion builds a node in place of each row instead.
func AfterEachRow(node Node, after func(cx *Scope, row Node) Node) (Node, bool) {
	if e, ok := node.(afterRows); ok {
		return e.withAfter(after), true
	}
	return node, false
}

type afterRows interface {
	withAfter(func(cx *Scope, row Node) Node) Node
}

// WrapRegion returns a copy of node, a region that builds its nodes as it runs (Show, Dynamic, Catch, Deferred, Presence, PresenceOf, Suspense or Each), that builds wrap's node in place of each node it builds: a branch, a fallback or a row, under the scope that node is built in, so what wrap adds comes, goes and moves with it. For any other node, Group included, it returns node and false. ui.FormSection hangs a hairline below each row the regions among its children render with it, and none for a branch that renders nothing.
func WrapRegion(node Node, wrap func(cx *Scope, built Node) Node) (Node, bool) {
	if r, ok := node.(wrapsBuilt); ok {
		return r.wrapBuilt(wrap), true
	}
	return node, false
}

type wrapsBuilt interface {
	wrapBuilt(wrap func(cx *Scope, built Node) Node) Node
}

// wrapBuild is build with wrap applied to what it builds, nil for nil.
func wrapBuild(build func(cx *Scope) Node, wrap func(cx *Scope, built Node) Node) func(cx *Scope) Node {
	if build == nil {
		return nil
	}
	return func(cx *Scope) Node { return wrap(cx, build(cx)) }
}

func (d Dynamic) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	return Dynamic(wrapBuild(d, wrap))
}

func (s Show) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	s.Then, s.Else = wrapBuild(s.Then, wrap), wrapBuild(s.Else, wrap)
	return s
}

func (c Catch) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	c.Try = wrapBuild(c.Try, wrap)
	if fallback := c.Fallback; fallback != nil {
		c.Fallback = func(cx *Scope, err error, reset func()) Node { return wrap(cx, fallback(cx, err, reset)) }
	}
	return c
}

func (p Presence) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	p.Then, p.Else = wrapBuild(p.Then, wrap), wrapBuild(p.Else, wrap)
	return p
}

func (p PresenceOf[K]) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	if content := p.Content; content != nil {
		p.Content = func(cx *Scope, key K) Node { return wrap(cx, content(cx, key)) }
	}
	return p
}

func (s Suspense) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	s.Content, s.Fallback = wrapBuild(s.Content, wrap), wrapBuild(s.Fallback, wrap)
	return s
}

// wrapBuilt wraps each row; AfterEachRow's after still receives the node the row built, before wrap.
func (e *each[T, K]) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	c := *e
	if prev := e.wrap; prev != nil {
		c.wrap = func(cx *Scope, row Node) Node { return wrap(cx, prev(cx, row)) }
	} else {
		c.wrap = wrap
	}
	return &c
}

type each[T any, K comparable] struct {
	items func() []T
	key   func(T) K
	row   func(cx *Scope, item func() T, index func() int) Node
	// after builds what follows each row (AfterEachRow).
	after func(cx *Scope, row Node) Node
	// wrap builds what is mounted in place of each row (WrapRegion).
	wrap func(cx *Scope, row Node) Node
}

func (e *each[T, K]) withAfter(after func(cx *Scope, row Node) Node) Node {
	c := *e
	if prev := e.after; prev != nil {
		c.after = func(cx *Scope, row Node) Node { return Group{prev(cx, row), after(cx, row)} }
	} else {
		c.after = after
	}
	return &c
}

func (e *each[T, K]) Render(*Scope) Node { return e }

// eachRow is one row of an Each.
type eachRow[T any] struct {
	scope *Scope
	item  *Signal[T]
	index *Signal[int]
	node  *node // the row's region
	gen   uint64
}

// mount implements regionMounter: one render effect matches rows to keys.
// Rows belong to owner, not to the effect, so they outlive its runs.
func (e *each[T, K]) mount(t *Tree, region *node, owner *Scope) {
	var same func(a, b T) bool
	if plainValue(reflect.TypeFor[T]()) {
		same = func(a, b T) bool { return any(a) == any(b) }
	}
	rows := map[K]*eachRow[T]{}
	var extra []*eachRow[T] // rows of duplicate keys, built again each run
	var order []*node
	var gen uint64
	owner.renderEffect(func() {
		items := e.items()
		owner.Untrack(func() {
			gen++
			var nextExtra []*eachRow[T]
			if len(items) == 0 {
				for _, r := range rows {
					r.scope.Dispose()
					t.discard(r.node)
				}
				if len(rows) > 64 {
					rows = map[K]*eachRow[T]{}
				} else {
					clear(rows)
				}
				for _, r := range extra {
					r.scope.Dispose()
					t.discard(r.node)
				}
				extra = nil
				t.setChildren(region, nil)
				if cap(order) > 64 {
					order = nil
				}
				return
			}
			if cap(order) < len(items) {
				order = make([]*node, 0, len(items))
			} else {
				order = order[:0]
			}
			unique := 0
			for i, it := range items {
				k := e.key(it)
				r, exists := rows[k]
				if exists && r.gen != gen {
					r.gen = gen
					unique++
					r.item.Set(it)
					r.index.Set(i)
				} else {
					dup := exists // already claimed in this generation
					r = &eachRow[T]{scope: &Scope{}, gen: gen}
					owner.adopt(r.scope)
					r.item = NewSignalFunc(r.scope, it, same)
					r.index = NewSignal(r.scope, i)
					r.node = t.newRegion(region, r.scope)
					item, index := r.item.Get, r.index.Get
					t.within(r.scope, func() {
						row := e.row(r.scope, item, index)
						mounted := row
						if e.wrap != nil {
							mounted = e.wrap(r.scope, row)
						}
						t.mount(r.scope, r.node, mounted)
						if e.after != nil {
							t.mount(r.scope, r.node, e.after(r.scope, row))
						}
					})
					if dup {
						nextExtra = append(nextExtra, r)
					} else {
						rows[k] = r
						unique++
					}
				}
				order = append(order, r.node)
			}
			if len(rows) > unique {
				for k, r := range rows {
					if r.gen != gen {
						delete(rows, k)
						r.scope.Dispose()
						t.discard(r.node)
					}
				}
			}
			for _, r := range extra {
				r.scope.Dispose()
				t.discard(r.node)
			}
			extra = nextExtra
			t.setChildren(region, order)
			clear(order)
			order = order[:0]
		})
	})
}

// plainValue reports whether values of t are all of what they hold, so ==
// tells whether one changed: no pointers, interfaces, slices, maps,
// functions or channels.
func plainValue(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Array:
		return plainValue(t.Elem())
	case reflect.Struct:
		for field := range t.Fields() {
			if !plainValue(field.Type) {
				return false
			}
		}
		return true
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8,
		reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64,
		reflect.Complex128, reflect.String:
		return true
	}
	return false
}
