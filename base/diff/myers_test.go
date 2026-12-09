package diff

import (
	"math/rand"
	"slices"
	"testing"
)

// Every edit script rebuilds both sides from the other.
func TestMyersEditsRebuildBothSides(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 300; trial++ {
		a := make([]int, rng.Intn(40))
		b := make([]int, rng.Intn(40))
		for i := range a {
			a[i] = rng.Intn(5)
		}
		for i := range b {
			b[i] = rng.Intn(5)
		}
		ops := myers(a, b, 1<<20)
		var ra, rb []int
		i, j := 0, 0
		for _, o := range ops {
			switch o {
			case opEqual:
				if i >= len(a) || j >= len(b) || a[i] != b[j] {
					t.Fatalf("equal step %d, %d does not pair", i, j)
				}
				ra, rb = append(ra, a[i]), append(rb, b[j])
				i, j = i+1, j+1
			case opDelete:
				if i >= len(a) {
					t.Fatal("delete past a")
				}
				ra = append(ra, a[i])
				i++
			case opInsert:
				if j >= len(b) {
					t.Fatal("insert past b")
				}
				rb = append(rb, b[j])
				j++
			}
		}
		if i != len(a) || j != len(b) || !slices.Equal(ra, a) || !slices.Equal(rb, b) {
			t.Fatalf("a %v b %v: rebuilt %v %v after %v", a, b, ra, rb, ops)
		}
	}
}

func TestTraceMaxDBoundsTheTrace(t *testing.T) {
	d := traceMaxD()
	if d <= 0 || (d+1)*(d+4) > traceCellLimit {
		t.Fatalf("traceMaxD = %d keeps %d cells, over %d", d, (d+1)*(d+4), traceCellLimit)
	}
	if (d+2)*(d+5) <= traceCellLimit {
		t.Fatalf("traceMaxD = %d leaves room for another distance", d)
	}
}

// Past the trace's cell limit the search stops and reports one change.
func TestMyersFallsBackPastTheTraceLimit(t *testing.T) {
	n := traceMaxD() + 1
	a, b := make([]int, n), make([]int, n)
	for i := range a {
		a[i] = i
		b[i] = n + i
	}
	ops := myers(a, b, 1<<20)
	if len(ops) != 2*n {
		t.Fatalf("ops = %d, want %d (all deleted then inserted)", len(ops), 2*n)
	}
	for i, o := range ops {
		if want := opDelete; i >= n {
			want = opInsert
		} else if o != want {
			t.Fatalf("op %d = %v, want %v", i, o, want)
		}
	}
}
