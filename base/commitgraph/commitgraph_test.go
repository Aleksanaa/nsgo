package commitgraph

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func c(hash string, parents ...string) Commit { return Commit{Hash: hash, Parents: parents} }

func TestLayoutJoinsBranchesAndMerges(t *testing.T) {
	var got []string
	for _, row := range Layout([]Commit{c("m", "a", "b"), c("b", "r"), c("a", "r"), c("r"), c("x")}) {
		got = append(got, fmt.Sprintf("%d:%d/%d %v", row.Column, row.Line, row.Columns, row.Lines))
	}
	// The merge opens a line to its second parent, which ends at the root
	// beside the first parent's line. A later root needs only its own
	// column, and takes column 0's line ID and color.
	want := []string{
		"0:0/2 [{0 -1 0 0} {1 -1 0 1}]",
		"1:1/2 [{0 0 0 0} {1 1 1 1}]",
		"0:0/2 [{0 0 0 0} {1 1 1 1}]",
		"0:0/2 [{0 0 0 -1} {1 1 0 -1}]",
		"0:0/1 []",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("graph:\n%s", strings.Join(got, "\n"))
	}
}

func TestLayoutJoinsAMergeToAnOpenLine(t *testing.T) {
	rows := Layout([]Commit{c("t", "p"), c("m", "a", "p"), c("a"), c("p")})
	// The merge's second parent is the line t already opened: no new line.
	if got := fmt.Sprint(rows[1].Lines); got != "[{0 0 0 0} {1 -1 1 1} {0 -1 1 0}]" {
		t.Fatalf("merge: %s", got)
	}
}

func TestLayoutBoundsOpenLines(t *testing.T) {
	var commits []Commit
	for i := range MaxLines + 2 {
		commits = append(commits, c(fmt.Sprint("tip", i), "root"))
	}
	rows := Layout(commits)
	if last := rows[len(rows)-1]; last.Column != -1 || last.Columns != MaxLines {
		t.Fatalf("past the limit: column %d of %d", last.Column, last.Columns)
	}
}

func TestFoldHidesMergedCommits(t *testing.T) {
	commits := []Commit{c("m2", "m1", "t"), c("t", "s1"), c("m1", "a", "s2"), c("s2", "s1"), c("s1", "r"), c("a", "r"), c("r")}
	// m1 folds s2, but not s1, which t builds on outside the merge.
	if got := Fold(commits, map[string]bool{"m1": true}); fmt.Sprint(got) != "map[s2:m1]" {
		t.Fatalf("m1: %v", got)
	}
	// m2 folds only t: its first parent reaches s1 through m1.
	if got := Fold(commits, map[string]bool{"m2": true}); fmt.Sprint(got) != "map[t:m2]" {
		t.Fatalf("m2: %v", got)
	}
}

// TestGraphTogglesAMerge collapses a merge from its button: its commit goes,
// the choice moves to the merge and the graph lays out what is left.
func TestGraphTogglesAMerge(t *testing.T) {
	commits := []Commit{c("m", "a", "b"), c("b", "a"), c("a")}
	var history *History
	var selection *base.Selection
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selection = base.NewSelection(cx, false)
		selection.Set("b")
		history = NewHistory(cx, func() []Commit { return commits }, selection)
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			Graph{History: history, Item: func() Item { return history.At(0) }}}}
	}, nsgotest.Size(200, 100))
	app.Settle()
	app.Press("label:Collapse Merge")
	if got := fmt.Sprint(selection.Keys()); got != "[m]" {
		t.Fatalf("selection: %s", got)
	}
	if !app.Exists("label:Expand Merge") {
		t.Fatal(app.Dump())
	}
	if n := history.Len(); n != 2 {
		t.Fatalf("shown: %d", n)
	}
	if i := history.At(0); !i.Merge || i.Row.Columns != 1 {
		t.Fatalf("collapsed merge: %+v", i)
	}
	app.Press("label:Expand Merge")
	if n := history.Len(); n != 3 {
		t.Fatalf("shown: %d", n)
	}
}

// TestLayoutDistinctLineIDsAfterCompaction verifies that after lane 0 ends
// and lane 2 shifts left into column 1, newly opened branch tips and merge
// side parents pick an unused Line.ID rather than colliding with lane 2.
func TestLayoutDistinctLineIDsAfterCompaction(t *testing.T) {
	// Open 3 lanes: id=0 (a), id=1 (b), id=2 (c).
	// Then root commit a ends lane 0, compacting b (id=1) to col 0 and c (id=2)
	// to col 1. A new branch tip d opens at col 2 and must not reuse id=2.
	commits := []Commit{
		c("t0", "a"),
		c("t1", "b"),
		c("t2", "c"),
		c("a"),           // ends lane 0; b (id=1) -> col 0, c (id=2) -> col 1
		c("d", "p", "q"), // opens branch tip at col 2 and merge parent at col 3
		c("b"),
		c("c"),
		c("p"),
		c("q"),
	}
	rows := Layout(commits)
	rowD := rows[4]
	if rowD.Column != 2 {
		t.Fatalf("d column = %d, want 2", rowD.Column)
	}
	if rowD.Line == 2 {
		t.Fatalf("d Line.ID collided with compacted lane 2: %+v", rowD)
	}
	if rowD.Line != 0 {
		t.Fatalf("d Line.ID = %d, want lowest unused ID 0", rowD.Line)
	}
	// Check every row for distinct active outgoing lane IDs in [0, MaxLines).
	assertDistinctLaneIDs(t, rows)
}

// TestLayoutRepeatedCompactionsKeepDistinctIDs checks the distinct-ID and
// continuity invariants across repeated branch openings, merges, and endings.
func TestLayoutRepeatedCompactionsKeepDistinctIDs(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 7))
	commits := make([]Commit, 0, 200)
	for i := range 200 {
		hash := fmt.Sprintf("c%03d", i)
		var parents []string
		// Connect 0..3 later commits as parents so lanes repeatedly open and end.
		nParents := rng.IntN(4)
		for range nParents {
			target := i + 1 + rng.IntN(min(25, 200-i))
			if target < 200 {
				parents = append(parents, fmt.Sprintf("c%03d", target))
			}
		}
		commits = append(commits, Commit{Hash: hash, Parents: parents})
	}
	assertDistinctLaneIDs(t, Layout(commits))
}

func assertDistinctLaneIDs(t *testing.T, rows []Row) {
	t.Helper()
	var prevBottom map[int]int // bottom col -> line ID
	for r, row := range rows {
		if row.Columns > MaxLines {
			t.Fatalf("row %d: Columns %d exceeds MaxLines %d", r, row.Columns, MaxLines)
		}
		if row.Column >= MaxLines {
			t.Fatalf("row %d: Column %d exceeds MaxLines %d", r, row.Column, MaxLines)
		}
		seenID := map[int]int{}     // id -> bottom col
		nextBottom := map[int]int{} // bottom col -> id
		for _, line := range row.Lines {
			if line.Top >= MaxLines || line.Column >= MaxLines || line.Bottom >= MaxLines {
				t.Fatalf("row %d: line %+v exceeds MaxLines %d", r, line, MaxLines)
			}
			if line.Top >= 0 && prevBottom != nil {
				if prevID, ok := prevBottom[line.Top]; ok && prevID != line.ID {
					t.Fatalf("row %d: incoming col %d changed ID from %d to %d", r, line.Top, prevID, line.ID)
				}
			}
			if line.Bottom >= 0 {
				if line.ID < 0 || line.ID >= MaxLines {
					t.Fatalf("row %d: line ID %d out of [0, %d)", r, line.ID, MaxLines)
				}
				if prevCol, dup := seenID[line.ID]; dup && prevCol != line.Bottom {
					t.Fatalf("row %d: duplicate active Line.ID %d at columns %d and %d (lines=%v)", r, line.ID, prevCol, line.Bottom, row.Lines)
				}
				seenID[line.ID] = line.Bottom
				nextBottom[line.Bottom] = line.ID
			}
		}
		if len(nextBottom) > MaxLines {
			t.Fatalf("row %d: %d outgoing lanes exceeds MaxLines %d", r, len(nextBottom), MaxLines)
		}
		prevBottom = nextBottom
	}
}

// TestLayoutOctopusMergeAtMaxLines verifies that octopus merges at MaxLines-1
// (both continuing an open lane and opening a new branch tip) and at MaxLines
// never exceed MaxLines open lanes or columns.
func TestLayoutOctopusMergeAtMaxLines(t *testing.T) {
	t.Run("continuing lane at MaxLines-1", func(t *testing.T) {
		commits := make([]Commit, 0, MaxLines+2)
		// Open MaxLines-1 lanes pointing to distinct commits.
		for i := range MaxLines - 1 {
			commits = append(commits, c(fmt.Sprintf("tip%d", i), fmt.Sprintf("p%d", i)))
		}
		// Commit p0 continues lane 0 (keeping len(current) == MaxLines-1) and
		// performs a 5-parent octopus merge with 4 brand-new side parents.
		commits = append(commits, c("p0", "next0", "octo1", "octo2", "octo3", "octo4"))
		commits = append(commits, c("next0"))
		rows := Layout(commits)
		assertDistinctLaneIDs(t, rows)
		mergeRow := rows[MaxLines-1]
		if mergeRow.Columns != MaxLines {
			t.Fatalf("merge Columns = %d, want %d", mergeRow.Columns, MaxLines)
		}
		// Lane 0 continues plus at most 1 new side-parent lane (octo1) to reach MaxLines.
		if len(mergeRow.Lines) != MaxLines {
			t.Fatalf("merge line count = %d, want %d", len(mergeRow.Lines), MaxLines)
		}
	})

	t.Run("new branch tip at MaxLines-1", func(t *testing.T) {
		commits := make([]Commit, 0, MaxLines+1)
		for i := range MaxLines - 1 {
			commits = append(commits, c(fmt.Sprintf("tip%d", i), fmt.Sprintf("p%d", i)))
		}
		// New branch tip takes the last slot (col MaxLines-1); p1 is already open
		// so it may join, while octo1/octo2 must not open new lanes past MaxLines.
		commits = append(commits, c("octoTip", "next0", "p1", "octo1", "octo2"))
		commits = append(commits, c("next0"))
		rows := Layout(commits)
		assertDistinctLaneIDs(t, rows)
		mergeRow := rows[MaxLines-1]
		if mergeRow.Column != MaxLines-1 {
			t.Fatalf("octoTip Column = %d, want %d", mergeRow.Column, MaxLines-1)
		}
		if mergeRow.Columns != MaxLines {
			t.Fatalf("octoTip Columns = %d, want %d", mergeRow.Columns, MaxLines)
		}
	})

	t.Run("continuing lane at MaxLines joins existing parent without overflow", func(t *testing.T) {
		commits := make([]Commit, 0, MaxLines+2)
		for i := range MaxLines {
			commits = append(commits, c(fmt.Sprintf("tip%d", i), fmt.Sprintf("p%d", i)))
		}
		// p0 continues at len(current) == MaxLines; p1 is already open and joins,
		// while octo1 cannot open a 65th lane.
		commits = append(commits, c("p0", "next0", "p1", "octo1"))
		commits = append(commits, c("next0"))
		rows := Layout(commits)
		assertDistinctLaneIDs(t, rows)
		mergeRow := rows[MaxLines]
		if mergeRow.Columns != MaxLines {
			t.Fatalf("merge Columns = %d, want %d", mergeRow.Columns, MaxLines)
		}
	})
}

// buildTruncatedHistory constructs n commits containing k merges whose side
// branches do not rejoin the first-parent line within the slice (simulating
// git log -n N or long-lived unrelated histories).
func buildTruncatedHistory(n, k int) ([]Commit, map[string]bool) {
	commits := make([]Commit, 0, n)
	collapsed := make(map[string]bool, k)
	// Place k merges near the top, each merging a 2-commit side branch that
	// points to a shared long-lived commit near the bottom (or outside the slice),
	// followed by a long first-parent chain up to n commits.
	mainCount := n - 2*k
	for i := range k {
		mergeHash := fmt.Sprintf("m%d", i)
		side1 := fmt.Sprintf("s%d_1", i)
		side2 := fmt.Sprintf("s%d_2", i)
		var firstParent string
		if i+1 < k {
			firstParent = fmt.Sprintf("m%d", i+1)
		} else {
			firstParent = "c0"
		}
		commits = append(commits, c(mergeHash, firstParent, side1))
		commits = append(commits, c(side1, side2))
		// Alternate between a truncated parent outside the slice and the
		// oldest commit in the slice so both non-rejoining shapes are covered.
		if i%2 == 0 {
			commits = append(commits, c(side2, fmt.Sprintf("truncated_%d", i)))
		} else {
			commits = append(commits, c(side2, fmt.Sprintf("c%d", mainCount-1)))
		}
		collapsed[mergeHash] = true
	}
	for i := range mainCount {
		hash := fmt.Sprintf("c%d", i)
		if i+1 < mainCount {
			commits = append(commits, c(hash, fmt.Sprintf("c%d", i+1)))
		} else {
			commits = append(commits, c(hash))
		}
	}
	return commits, collapsed
}

// TestFoldTruncatedHistoryNoPerMergeAllocs verifies that folding 200 collapsed
// merges over 10,000 truncated commits hides the exact expected side commits
// without allocating a map per merge.
func TestFoldTruncatedHistoryNoPerMergeAllocs(t *testing.T) {
	const (
		n = 10_000
		k = 200
	)
	commits, collapsed := buildTruncatedHistory(n, k)
	hidden := Fold(commits, collapsed)
	if len(hidden) != 2*k {
		t.Fatalf("hidden count = %d, want %d", len(hidden), 2*k)
	}
	for i := range k {
		mergeHash := fmt.Sprintf("m%d", i)
		for _, side := range []string{fmt.Sprintf("s%d_1", i), fmt.Sprintf("s%d_2", i)} {
			if got := hidden[side]; got != mergeHash {
				t.Fatalf("hidden[%q] = %q, want %q", side, got, mergeHash)
			}
		}
	}
	// Verify allocation count does not scale with k (no per-merge maps).
	// Even with map growth for 10,000 index entries and 400 hidden entries,
	// total allocations stay well below k.
	allocs := testing.AllocsPerRun(5, func() {
		_ = Fold(commits, collapsed)
	})
	if allocs >= float64(k) {
		t.Fatalf("Fold allocated %.0f times for %d collapsed merges (expected O(1) allocs, far below %d)", allocs, k, k)
	}
}

// referenceFold is the straightforward O(K*N) specification of Fold used only
// to differentially verify the O(N+E) implementation across edge cases and
// random DAGs.
func referenceFold(commits []Commit, collapsed map[string]bool) map[string]string {
	if len(collapsed) == 0 {
		return nil
	}
	index := make(map[string]int, len(commits))
	children := make([][]int, len(commits))
	for i, commit := range commits {
		index[commit.Hash] = i
	}
	for i, commit := range commits {
		for _, parent := range commit.Parents {
			if j, ok := index[parent]; ok {
				children[j] = append(children[j], i)
			}
		}
	}
	hidden := map[string]string{}
	const (
		first = 1 << iota
		side
	)
	for m, merge := range commits {
		if !collapsed[merge.Hash] || len(merge.Parents) < 2 || hidden[merge.Hash] != "" {
			continue
		}
		marks, pending := map[int]int{}, 0
		mark := func(hash string, bit int) {
			if j, ok := index[hash]; ok && j > m {
				if bit == side && marks[j]&side == 0 {
					pending++
				}
				marks[j] |= bit
			}
		}
		mark(merge.Parents[0], first)
		for _, parent := range merge.Parents[1:] {
			mark(parent, side)
		}
		for i := m + 1; i < len(commits) && pending > 0; i++ {
			bits := marks[i]
			if bits&side != 0 {
				pending--
			}
			switch {
			case bits&first != 0:
				for _, parent := range commits[i].Parents {
					mark(parent, first)
				}
			case bits&side != 0:
				shown := false
				for _, child := range children[i] {
					if child != m && hidden[commits[child].Hash] == "" {
						shown = true
						break
					}
				}
				if !shown {
					hidden[commits[i].Hash] = merge.Hash
				}
				for _, parent := range commits[i].Parents {
					mark(parent, side)
				}
			}
		}
	}
	return hidden
}

// TestFoldMatchesReferenceOnEdgeCasesAndRandomDAGs differentially verifies Fold
// against the specification on tricky merge topologies and random DAGs.
func TestFoldMatchesReferenceOnEdgeCasesAndRandomDAGs(t *testing.T) {
	cases := []struct {
		name      string
		commits   []Commit
		collapsed map[string]bool
	}{
		{
			name:      "empty collapsed",
			commits:   []Commit{c("m", "a", "b"), c("b", "a"), c("a")},
			collapsed: nil,
		},
		{
			name:      "stale collapsed hash",
			commits:   []Commit{c("m", "a", "b"), c("b", "a"), c("a")},
			collapsed: map[string]bool{"missing": true},
		},
		{
			name:      "duplicate first and second parent",
			commits:   []Commit{c("m", "a", "a"), c("a")},
			collapsed: map[string]bool{"m": true},
		},
		{
			name:      "octopus with interdependent side parents",
			commits:   []Commit{c("m", "a", "b", "c"), c("c", "b"), c("b", "a"), c("a")},
			collapsed: map[string]bool{"m": true},
		},
		{
			name:      "nested collapsed merges",
			commits:   []Commit{c("m1", "a", "m2"), c("m2", "b", "c"), c("b", "d"), c("c", "d"), c("d", "a"), c("a")},
			collapsed: map[string]bool{"m1": true, "m2": true},
		},
		{
			name:      "shared side commit kept while both merges are shown",
			commits:   []Commit{c("m1", "a", "b"), c("m2", "c", "b"), c("b", "r"), c("a", "r"), c("c", "r"), c("r")},
			collapsed: map[string]bool{"m1": true, "m2": true},
		},
		{
			name:      "order-dependent chain across two collapsed merges",
			commits:   []Commit{c("m2", "a", "x"), c("x", "b"), c("m1", "a", "b"), c("b", "a"), c("a")},
			collapsed: map[string]bool{"m1": true, "m2": true},
		},
		{
			name:      "first parent descends from side parent",
			commits:   []Commit{c("m", "a", "b"), c("a", "b"), c("b", "r"), c("r")},
			collapsed: map[string]bool{"m": true},
		},
		{
			name:      "diamond inside side branch",
			commits:   []Commit{c("m", "a", "b"), c("b", "x", "y"), c("x", "d"), c("y", "d"), c("d", "a"), c("a")},
			collapsed: map[string]bool{"m": true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Fold(tc.commits, tc.collapsed)
			want := referenceFold(tc.commits, tc.collapsed)
			if !maps.Equal(got, want) || (got == nil) != (want == nil) {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}

	rng := rand.New(rand.NewPCG(12345, 67890))
	for trial := range 200 {
		n := 5 + rng.IntN(45)
		commits := make([]Commit, n)
		collapsed := map[string]bool{}
		for i := range n {
			hash := fmt.Sprintf("c%d", i)
			var parents []string
			maxParents := min(4, n-1-i)
			if maxParents > 0 {
				numParents := rng.IntN(maxParents + 1)
				for range numParents {
					// Occasionally include a truncated parent hash not in commits.
					if rng.IntN(10) == 0 {
						parents = append(parents, fmt.Sprintf("ext%d", rng.IntN(5)))
					} else {
						p := i + 1 + rng.IntN(n-1-i)
						parents = append(parents, fmt.Sprintf("c%d", p))
					}
				}
			}
			commits[i] = Commit{Hash: hash, Parents: parents}
			if len(parents) >= 2 && rng.IntN(2) == 0 {
				collapsed[hash] = true
			}
		}
		got := Fold(commits, collapsed)
		want := referenceFold(commits, collapsed)
		if !maps.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("trial %d: got %v, want %v\ncommits=%v\ncollapsed=%v", trial, got, want, commits, collapsed)
		}
	}
}

// TestHistoryTogglePrunesStaleCollapsedHashes verifies that replacing commits
// and toggling a new merge drops stale merge hashes from earlier histories.
func TestHistoryTogglePrunesStaleCollapsedHashes(t *testing.T) {
	var list *core.Signal[[]Commit]
	var history *History
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		list = core.NewSignalFunc(cx, []Commit{c("m1", "a", "b"), c("b", "a"), c("a")}, func(_, _ []Commit) bool { return false })
		history = NewHistory(cx, list.Get, nil)
		return core.View{}
	}, nsgotest.Size(100, 100))
	app.Settle()

	history.Toggle("m1")
	if !history.Collapsed("m1") {
		t.Fatal("expected m1 to be collapsed")
	}

	// Replace with an unrelated commit history and toggle a merge in it.
	list.Set([]Commit{c("m2", "x", "y"), c("y", "x"), c("x")})
	history.Toggle("m2")
	if history.Collapsed("m1") {
		t.Fatal("expected stale hash m1 to be pruned after commit replacement and Toggle")
	}
	if !history.Collapsed("m2") {
		t.Fatal("expected m2 to be collapsed")
	}
	if history.Len() != 2 {
		t.Fatalf("shown = %d, want 2", history.Len())
	}
}

func BenchmarkFoldTruncated(b *testing.B) {
	for _, k := range []int{1, 20, 200} {
		b.Run(fmt.Sprintf("N=10000/K=%d", k), func(b *testing.B) {
			commits, collapsed := buildTruncatedHistory(10_000, k)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				hidden := Fold(commits, collapsed)
				if len(hidden) != 2*k {
					b.Fatalf("hidden = %d, want %d", len(hidden), 2*k)
				}
			}
		})
	}
}
