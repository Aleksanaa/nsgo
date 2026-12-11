// Package commitgraph lays out and draws a Git history's revision graph:
// the lanes commits sit in and the lines joining them to their parents. It
// has no look: the app gives Graph its colors and builds the rows around it.
package commitgraph

import "math/bits"

// Commit is what the graph knows of a commit. A history lists its commits
// newest first with each after its children, as `git log --date-order` does.
type Commit struct {
	Hash string
	// Parents are the commit's parents' hashes, the first parent first.
	Parents []string
}

// Line is one line crossing a commit's row: it enters the row's top edge in
// column Top, passes the row's middle in Column and leaves the bottom edge
// in Bottom. -1 means the line does not touch that edge, so it ends at the
// commit (no Bottom) or starts from it (no Top). ID keeps its color.
type Line struct {
	ID, Top, Column, Bottom int
}

// Row is the graph of one commit: the lines crossing its row, the column of
// the commit itself and of the line it belongs to, -1 for a commit past
// MaxLines, which shows no node, and the number of columns the row draws in.
type Row struct {
	Lines                 []Line
	Column, Line, Columns int
}

// MaxLines bounds a graph's open lines, so a history with very many open
// branches cannot widen it without limit.
const MaxLines = 64

// A uint64 bitmask tracks active lane IDs in [0, MaxLines).
const _ uint64 = 1 << (MaxLines - 1)

// openLine waits for the commit it reaches next, descending from a child to
// its parent.
type openLine struct {
	next string
	id   int
}

// Layout lays out the revision graph of commits and returns a row per
// commit. It keeps a line open for each parent still to come and gives each
// new line the lowest unused ID, so a branch keeps a distinct color while
// open even as lanes compact, and a merge folds it back into its first parent.
func Layout(commits []Commit) []Row {
	rows := make([]Row, len(commits))
	var previous, current []openLine
	for i, commit := range commits {
		current = current[:0]
		var first string
		if len(commit.Parents) > 0 {
			first = commit.Parents[0]
		}
		column, id, found := -1, -1, false
		var used uint64
		var lines []Line
		for j, line := range previous {
			switch {
			case line.next != commit.Hash:
				// The line passes this commit: carry it down, compacted.
				lines = append(lines, Line{line.id, j, len(current), len(current)})
				current = append(current, line)
				used |= 1 << line.id
			case !found:
				// The commit's own line continues into its first parent, or
				// ends at a root commit.
				found, column, id = true, len(current), line.id
				if first == "" {
					lines = append(lines, Line{line.id, j, column, -1})
					continue
				}
				current = append(current, openLine{first, line.id})
				used |= 1 << line.id
				lines = append(lines, Line{line.id, j, column, column})
			default:
				// Another child's line to this commit ends at it.
				lines = append(lines, Line{line.id, j, column, -1})
			}
		}
		if !found && len(current) < MaxLines {
			// A branch tip opens a line in the next column with the lowest
			// unused ID so it never collides with compacted open lanes.
			column, id = len(current), bits.TrailingZeros64(^used)
			if first != "" {
				used |= 1 << id
				current = append(current, openLine{first, id})
				lines = append(lines, Line{id, -1, column, column})
			}
		}
		if column >= 0 {
			// A merge's later parents connect to the commit, joining the
			// line already waiting for that parent when there is one.
			for _, parent := range commit.Parents[min(1, len(commit.Parents)):] {
				joined := false
				for k, line := range current {
					if line.next == parent {
						lines = append(lines, Line{line.id, -1, column, k})
						joined = true
						break
					}
				}
				if !joined && len(current) < MaxLines {
					lineID := bits.TrailingZeros64(^used)
					used |= 1 << lineID
					lines = append(lines, Line{lineID, -1, column, len(current)})
					current = append(current, openLine{parent, lineID})
				}
			}
		}
		columns := column + 1
		for _, line := range lines {
			columns = max(columns, line.Top+1, line.Column+1, line.Bottom+1)
		}
		rows[i] = Row{Lines: lines, Column: column, Line: id, Columns: columns}
		previous, current = current, previous
	}
	return rows
}

// Fold returns the commits that each collapsed merge hides, mapped to that
// merge: those its later parents reach but its first parent does not. A
// commit stays shown when a shown commit other than the merge descends from
// it, so every shown line still reaches its parent.
func Fold(commits []Commit, collapsed map[string]bool) map[string]string {
	if len(collapsed) == 0 {
		return nil
	}
	hasCollapsedMerge := false
	for _, commit := range commits {
		if collapsed[commit.Hash] && len(commit.Parents) >= 2 {
			hasCollapsedMerge = true
			break
		}
	}
	if !hasCollapsedMerge {
		return map[string]string{}
	}
	index := make(map[string]int, len(commits))
	for i, commit := range commits {
		index[commit.Hash] = i
	}
	// shownChildren counts each commit's unhidden incoming parent edges.
	// When collapsing a merge, only its later-parent edges are temporarily
	// subtracted; its first-parent edge stays counted, so the first parent
	// and all of its ancestors remain shown. A reachable commit can be hidden
	// once its remaining count reaches zero, giving O(N + E) total work across
	// all collapsed merges with no per-merge allocations.
	shownChildren := make([]int, len(commits))
	for _, commit := range commits {
		for _, parent := range commit.Parents {
			if j, ok := index[parent]; ok {
				shownChildren[j]++
			}
		}
	}
	hidden := map[string]string{}
	isHidden := make([]bool, len(commits))
	var queue []int
	for m, merge := range commits {
		if !collapsed[merge.Hash] || len(merge.Parents) < 2 || isHidden[m] {
			continue
		}
		queue = queue[:0]
		for _, parent := range merge.Parents[1:] {
			if j, ok := index[parent]; ok && j > m {
				shownChildren[j]--
				if shownChildren[j] == 0 && !isHidden[j] {
					queue = append(queue, j)
				}
			}
		}
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			if isHidden[i] {
				continue
			}
			isHidden[i] = true
			hidden[commits[i].Hash] = merge.Hash
			for _, parent := range commits[i].Parents {
				if j, ok := index[parent]; ok && j > m {
					shownChildren[j]--
					if shownChildren[j] == 0 && !isHidden[j] {
						queue = append(queue, j)
					}
				}
			}
		}
		for _, parent := range merge.Parents[1:] {
			if j, ok := index[parent]; ok && j > m {
				shownChildren[j]++
			}
		}
	}
	return hidden
}
