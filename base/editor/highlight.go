package editor

import (
	"slices"
	"sort"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
)

const (
	// hlChunkLines is the target number of lines per highlighter chunk.
	hlChunkLines = 512
	// jobLines is the most lines a job lexes.
	jobLines = 2000
	// lookBack is the farthest a job starts before the line it is for,
	// looking for a line that starts at column 0.
	lookBack = 200
	// converged is how many lines past the dirty ones must come out as
	// before for a job to stop early.
	converged = 3
	// ahead is how far past the rows in view jobs go before they rest.
	ahead = 1000
)

type tok = syntax.Tok

// hlChunk stores tokens and freshness flags for a contiguous range of lines.
// Untouched chunks keep tokens and fresh nil until populated so opening large
// files allocates O(N/hlChunkLines) instead of O(N).
type hlChunk struct {
	lines  int
	tokens [][]tok
	fresh  []bool
	dirty  int
}

func (c *hlChunk) ensure() {
	if c.tokens == nil {
		c.tokens = make([][]tok, c.lines)
	}
	if c.fresh == nil {
		c.fresh = make([]bool, c.lines)
	}
}

// highlighter colors the text with chroma, off the engine goroutine.
// Tokens stay on the engine goroutine by line in chunks of hlChunkLines: a job
// lexes a snapshot of the lines from a safe start (a line at column 0 before
// the first line needing tokens, the lexer's root state likely there) and stops
// where its tokens meet the ones the lines had, so typing in a function lexes
// a few lines. An edit shifts the tokens it moves with the text and marks
// the lines it touched until a job gives them theirs again, so colors do
// not flicker.
type highlighter struct {
	lexer chroma.Lexer
	// app is the app's highlighter, in place of the lexer.
	app    syntax.Highlighter
	chunks []hlChunk
	starts []int // len == len(chunks)+1; starts[len(chunks)] == total lines
	dirty  int
}

func newHighlighterWith(lexer chroma.Lexer, app syntax.Highlighter, lines int) *highlighter {
	h := &highlighter{lexer: lexer, app: app}
	lines = max(lines, 1)
	numChunks := (lines + hlChunkLines - 1) / hlChunkLines
	h.chunks = make([]hlChunk, 0, numChunks)
	h.starts = make([]int, numChunks+1)
	for rem := lines; rem > 0; {
		sz := min(rem, hlChunkLines)
		h.chunks = append(h.chunks, hlChunk{lines: sz, dirty: sz})
		rem -= sz
	}
	h.dirty = lines
	h.reindex(0)
	return h
}

func newHighlighter(lang *language, lines int) *highlighter {
	if lang.lexer == "" {
		return nil
	}
	l := lexers.Get(lang.lexer)
	if l == nil {
		return nil
	}
	return newHighlighterWith(chroma.Coalesce(l), nil, lines)
}

func (h *highlighter) reindex(from int) {
	if len(h.starts) != len(h.chunks)+1 {
		h.starts = make([]int, len(h.chunks)+1)
		from = 0
	}
	n := 0
	if from > 0 {
		n = h.starts[from]
	}
	for i := from; i < len(h.chunks); i++ {
		h.starts[i] = n
		n += h.chunks[i].lines
	}
	h.starts[len(h.chunks)] = n
}

func (h *highlighter) lineCount() int {
	if h == nil || len(h.starts) == 0 {
		return 0
	}
	return h.starts[len(h.chunks)]
}

func (h *highlighter) chunkOf(i int) int {
	return sort.Search(len(h.chunks), func(c int) bool { return h.starts[c+1] > i })
}

func (h *highlighter) isFresh(i int) bool {
	if i < 0 || i >= h.lineCount() {
		return false
	}
	ci := h.chunkOf(i)
	ch := &h.chunks[ci]
	if ch.fresh == nil {
		return false
	}
	return ch.fresh[i-h.starts[ci]]
}

// edited moves tokens with changes: the lines a change replaced become
// the new ones, the first keeping its tokens before the change, and
// marked for a job.
func (h *highlighter) edited(changes []change) {
	for _, c := range changes {
		n := h.lineCount()
		if n == 0 {
			continue
		}
		old := c.oldEnd.line - c.from.line + 1
		added := c.newEnd.line - c.from.line + 1

		// Fast path: single-line edit updates one line in place without shifting slices.
		if old == 1 && added == 1 {
			if c.from.line < 0 || c.from.line >= n {
				continue
			}
			ci := h.chunkOf(c.from.line)
			ch := &h.chunks[ci]
			if ch.tokens == nil && ch.fresh == nil {
				continue // already dirty with nil tokens
			}
			off := c.from.line - h.starts[ci]
			var first []tok
			if ch.tokens != nil {
				first = ch.tokens[off]
			}
			shift := c.newEnd.col - c.oldEnd.col
			var kept []tok
			if len(first) > 0 {
				kept = make([]tok, 0, len(first))
				for _, t := range first {
					switch {
					case t.End <= c.from.col:
						kept = append(kept, t)
					case t.Start >= c.oldEnd.col:
						kept = append(kept, tok{Start: t.Start + shift, End: t.End + shift, Kind: t.Kind})
					case t.Start <= c.from.col && c.oldEnd.col <= t.End:
						kept = append(kept, tok{Start: t.Start, End: t.End + shift, Kind: t.Kind})
					}
				}
			}
			if ch.tokens != nil {
				ch.tokens[off] = kept
			}
			if ch.fresh != nil && ch.fresh[off] {
				ch.fresh[off] = false
				ch.dirty++
				h.dirty++
			}
			continue
		}

		// Multi-line edit: splice only the touched chunk(s).
		from := min(max(c.from.line, 0), n-1)
		to := min(max(c.oldEnd.line+1, from), n)
		firstChunk := h.chunkOf(from)
		lastChunk := max(firstChunk, h.chunkOf(min(max(to-1, from), n-1)))

		// Fast path: untouched chunk staying within chunk bounds.
		if firstChunk == lastChunk && h.chunks[firstChunk].tokens == nil && h.chunks[firstChunk].fresh == nil {
			delta := added - (to - from)
			nextLines := h.chunks[firstChunk].lines + delta
			if nextLines > 0 && nextLines <= 2*hlChunkLines {
				h.chunks[firstChunk].lines = nextLines
				h.chunks[firstChunk].dirty = nextLines
				h.dirty += delta
				h.reindex(firstChunk)
				continue
			}
		}

		var kept []tok
		if first := h.line(from); len(first) > 0 {
			for _, t := range first {
				if t.End <= c.from.col {
					kept = append(kept, t)
				}
			}
		}

		base := h.starts[firstChunk]
		end := h.starts[lastChunk+1]
		prefix := from - base
		suffixStart := to - base
		totalNew := (end - base) - (to - from) + added

		oldDirty := 0
		for ci := firstChunk; ci <= lastChunk; ci++ {
			oldDirty += h.chunks[ci].dirty
		}

		newTokens := make([][]tok, 0, totalNew)
		newFresh := make([]bool, 0, totalNew)
		appendRange := func(ci, lo, hi int) {
			ch := &h.chunks[ci]
			cnt := hi - lo
			if cnt <= 0 {
				return
			}
			if ch.tokens == nil {
				newTokens = append(newTokens, make([][]tok, cnt)...)
			} else {
				newTokens = append(newTokens, ch.tokens[lo:hi]...)
			}
			if ch.fresh == nil {
				newFresh = append(newFresh, make([]bool, cnt)...)
			} else {
				newFresh = append(newFresh, ch.fresh[lo:hi]...)
			}
		}

		// Copy prefix.
		rem := prefix
		for ci := firstChunk; ci <= lastChunk && rem > 0; ci++ {
			take := min(rem, h.chunks[ci].lines)
			appendRange(ci, 0, take)
			rem -= take
		}
		// Insert new dirty lines (line 0 keeps tokens before c.from.col).
		if added > 0 {
			newTokens = append(newTokens, kept)
			newFresh = append(newFresh, false)
			for range added - 1 {
				newTokens = append(newTokens, nil)
				newFresh = append(newFresh, false)
			}
		}
		// Copy suffix.
		pos := 0
		for ci := firstChunk; ci <= lastChunk; ci++ {
			cnt := h.chunks[ci].lines
			if pos+cnt > suffixStart {
				lo := max(suffixStart-pos, 0)
				appendRange(ci, lo, cnt)
			}
			pos += cnt
		}

		var parts []hlChunk
		newDirty := 0
		if totalNew > 0 {
			numParts := (totalNew + hlChunkLines - 1) / hlChunkLines
			baseSize := totalNew / numParts
			remSz := totalNew % numParts
			p := 0
			parts = make([]hlChunk, 0, numParts)
			for i := range numParts {
				sz := baseSize
				if i < remSz {
					sz++
				}
				ts := newTokens[p : p+sz : p+sz]
				fs := newFresh[p : p+sz : p+sz]
				d := 0
				anyPopulated := false
				for k := range sz {
					if !fs[k] {
						d++
					} else {
						anyPopulated = true
					}
					if ts[k] != nil {
						anyPopulated = true
					}
				}
				if !anyPopulated {
					parts = append(parts, hlChunk{lines: sz, dirty: sz})
				} else {
					parts = append(parts, hlChunk{lines: sz, tokens: ts, fresh: fs, dirty: d})
				}
				newDirty += d
				p += sz
			}
		}
		h.chunks = slices.Replace(h.chunks, firstChunk, lastChunk+1, parts...)
		h.dirty += newDirty - oldDirty
		h.reindex(firstChunk)
	}
}

// findDirty returns the first !fresh line in [lo, hi), or -1 if none.
func (h *highlighter) findDirty(lo, hi int) int {
	if lo >= hi || h.dirty == 0 || len(h.chunks) == 0 {
		return -1
	}
	ci := h.chunkOf(lo)
	for ci < len(h.chunks) && h.starts[ci] < hi {
		ch := &h.chunks[ci]
		if ch.dirty == 0 {
			ci++
			continue
		}
		cStart := max(lo, h.starts[ci])
		cEnd := min(hi, h.starts[ci+1])
		if ch.fresh == nil {
			return cStart
		}
		base := h.starts[ci]
		for i := cStart; i < cEnd; i++ {
			if !ch.fresh[i-base] {
				return i
			}
		}
		ci++
	}
	return -1
}

// next is the job to run for rows in view from to to: the first line
// needing tokens in view or within ahead of it, else above it, from a
// safe start; ok is false when none needs one.
func (h *highlighter) next(r *rope, from, to int) (start, end int, ok bool) {
	if h.dirty == 0 {
		return 0, 0, false
	}
	n := h.lineCount()
	target := h.findDirty(max(from-40, 0), min(to+ahead, n))
	if target < 0 {
		target = h.findDirty(0, min(from, n))
	}
	if target < 0 {
		return 0, 0, false
	}
	start = target
	for back := 0; start > 0 && back < lookBack; back++ {
		l := r.line(start)
		if l != "" && l[0] != ' ' && l[0] != '\t' && h.isFresh(max(start-1, 0)) {
			break
		}
		start--
	}
	return start, min(start+jobLines, n), true
}

// take keeps a job's tokens for lines from start, until they meet the
// lines' own again past the lines needing them.
func (h *highlighter) take(start int, lines [][]tok) {
	n := h.lineCount()
	if start >= n || len(lines) == 0 {
		return
	}
	same, passed := 0, false
	ci := h.chunkOf(start)
	for i, ts := range lines {
		at := start + i
		if at >= n {
			break
		}
		for ci < len(h.chunks) && h.starts[ci+1] <= at {
			ci++
		}
		ch := &h.chunks[ci]
		off := at - h.starts[ci]
		wasFresh := ch.fresh != nil && ch.fresh[off]
		var prev []tok
		if ch.tokens != nil {
			prev = ch.tokens[off]
		}
		if wasFresh && slices.Equal(prev, ts) {
			same++
			if passed && same >= converged {
				return
			}
			continue
		}
		passed = passed || !wasFresh
		same = 0
		ch.ensure()
		ch.tokens[off] = ts
		if !ch.fresh[off] {
			ch.fresh[off] = true
			ch.dirty--
			h.dirty--
		}
	}
}

// line is the tokens of line i.
func (h *highlighter) line(i int) []tok {
	if h == nil || i < 0 || i >= h.lineCount() {
		return nil
	}
	ci := h.chunkOf(i)
	ch := &h.chunks[ci]
	if ch.tokens == nil {
		return nil
	}
	return ch.tokens[i-h.starts[ci]]
}
