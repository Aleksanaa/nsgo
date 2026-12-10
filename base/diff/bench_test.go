package diff

import (
	"fmt"
	"testing"
)

func BenchmarkPair(b *testing.B) {
	old := make([]string, 64)
	newLines := make([]string, 64)
	for i := range old {
		old[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name) } // note %d", i, i, i, i)
		newLines[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name2) } // note %d", i, i, i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := pair(old, newLines, 0, 0); len(got) != 64 {
			b.Fatalf("pairs %d", len(got))
		}
	}
}
