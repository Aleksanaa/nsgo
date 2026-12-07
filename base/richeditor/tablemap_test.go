package richeditor

import (
	"runtime"
	"testing"
	"weak"
)

func TestTableMapCacheReleasesClosedTables(t *testing.T) {
	makeTable := func() *Node {
		s, err := NewSession(SessionConfig{
			Extensions: append(StarterKit(StarterOptions{}), TableKit(TableOptions{})),
			Markdown:   "| A | B |\n| --- | --- |\n| 1 | 2 |\n",
		})
		if err != nil {
			t.Fatal(err)
		}
		var tbl *Node
		s.State().Doc.Descendants(func(n *Node, _ int, _ *Node, _ int) bool {
			if n.Type.Name == "table" {
				tbl = n
				return false
			}
			return true
		})
		if tbl == nil {
			t.Fatal("expected table node in parsed markdown")
		}
		return tbl
	}

	// Cache hits while the table node stays live.
	live := makeTable()
	m1 := TableMapOf(live)
	m2 := TableMapOf(live)
	if m1 != m2 {
		t.Fatal("TableMapOf did not hit cache for the same live table node")
	}

	// Once unreachable, the weak cache must not pin the table node.
	var wp weak.Pointer[Node]
	func() {
		gone := makeTable()
		wp = weak.Make(gone)
		if TableMapOf(gone) == nil {
			t.Fatal("TableMapOf returned nil")
		}
	}()
	for range 5 {
		runtime.GC()
		if wp.Value() == nil {
			break
		}
	}
	if wp.Value() != nil {
		t.Fatal("TableMapOf retained an unreachable table node after GC")
	}
	runtime.KeepAlive(live)
}
