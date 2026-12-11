package editor

import (
	"regexp"
	"sort"
	"sync/atomic"
)

const (
	// maxMatches is the most matches a search finds.
	maxMatches = 10_000
	// syncSearchLines is the largest line count searched synchronously on the
	// engine goroutine; larger files search incrementally or off-engine.
	syncSearchLines = 2000
)

// span is a range of the text.
type span struct{ from, to pos }

// compile is the expression of q: a plain query escaped, whole words
// bounded, case folded unless it matters.
func compile(q Search) (*regexp.Regexp, error) {
	expr := q.Query
	if !q.Regex {
		expr = regexp.QuoteMeta(expr)
	}
	if q.WholeWord {
		expr = `\b(?:` + expr + `)\b`
	}
	if !q.CaseSensitive {
		expr = `(?i)` + expr
	}
	return regexp.Compile(expr)
}

// findAll is the matches of re line by line, within scope when it is set.
func findAll(r *rope, re *regexp.Regexp, scope []span) []span {
	out, _ := findAllCancelable(r, re, scope, nil)
	return out
}

// findAllCancelable runs findAll while periodically checking cancel. It returns
// ok=false when canceled before completing.
func findAllCancelable(r *rope, re *regexp.Regexp, scope []span, cancel *atomic.Bool) ([]span, bool) {
	var out []span
	n := r.lines()
	for line := range n {
		if cancel != nil && line&255 == 0 && cancel.Load() {
			return nil, false
		}
		l := r.line(line)
		for _, m := range re.FindAllStringIndex(l, -1) {
			if m[0] == m[1] {
				continue
			}
			sp := span{pos{line, m[0]}, pos{line, m[1]}}
			if len(scope) > 0 && !inScope(sp, scope) {
				continue
			}
			out = append(out, sp)
			if len(out) >= maxMatches {
				return out, true
			}
		}
	}
	return out, true
}

// findLineMatchesAppend appends matches of re on line to out.
func findLineMatchesAppend(out []span, line int, text string, re *regexp.Regexp) []span {
	for _, m := range re.FindAllStringIndex(text, -1) {
		if m[0] == m[1] {
			continue
		}
		out = append(out, span{pos{line, m[0]}, pos{line, m[1]}})
	}
	return out
}

func inScope(sp span, scope []span) bool {
	for _, s := range scope {
		if !sp.from.less(s.from) && !s.to.less(sp.to) {
			return true
		}
	}
	return false
}

// matchAfter is the index of the first match at or after p, wrapping to 0.
func matchAfter(matches []span, p pos) int {
	i := sort.Search(len(matches), func(i int) bool { return !matches[i].from.less(p) })
	if i == len(matches) {
		return 0
	}
	return i
}

// matchBefore is the index of the last match before p, wrapping to the
// last.
func matchBefore(matches []span, p pos) int {
	i := sort.Search(len(matches), func(i int) bool { return !matches[i].from.less(p) }) - 1
	if i < 0 {
		return len(matches) - 1
	}
	return i
}

// expand is a replacement for match m of re in its line: $1 and ${name}
// expanded for expressions against the full line so zero-width assertions
// such as \b, \B and ^ see the same context as the original search.
func expand(re *regexp.Regexp, regex bool, line string, m span, with string) string {
	if !regex {
		return with
	}
	for _, idx := range re.FindAllStringSubmatchIndex(line, -1) {
		if idx[0] == m.from.col && idx[1] == m.to.col {
			return string(re.ExpandString(nil, with, line, idx))
		}
		if idx[0] > m.from.col {
			break
		}
	}
	return with
}
