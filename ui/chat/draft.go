package chat

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

// tokenRune is the single UTF-16 object replacement placeholder used by core.Text
// for each inline attachment span, so document positions and core.Text UTF-16
// offsets align 1:1.
const tokenRune = '\uFFFC'

// Token is an atomic inline reference inside a Composer's draft, such as a
// file, agent, mention or quoted selection. The editor renders it as a
// non-editable chip that moves with surrounding text, steps over with arrow
// keys, deletes whole, copies as Label, and announces itself to assistive
// technology as Label with Kind.
type Token struct {
	ID    string
	Label string
	Kind  string
}

// AccessibleLabel returns how assistive technology reads the token: Label with
// Kind when both are set.
func (t Token) AccessibleLabel() string {
	switch {
	case t.Label != "" && t.Kind != "":
		return t.Label + ", " + t.Kind
	case t.Label != "":
		return t.Label
	default:
		return t.Kind
	}
}

// Run is one segment of a Draft: either plain Text or an atomic inline Token.
// When Token is non-nil, Text is ignored.
type Run struct {
	Text  string
	Token *Token
}

// TextRun returns a plain-text Run.
func TextRun(text string) Run { return Run{Text: text} }

// TokenRun returns a token Run carrying a copy of token.
func TokenRun(token Token) Run {
	t := token
	return Run{Token: &t}
}

// Draft is a token-aware composer draft: an ordered sequence of text runs and
// atomic inline tokens.
type Draft struct {
	Runs []Run
}

// DraftText returns a Draft holding plain text, or an empty Draft when text is
// empty.
func DraftText(text string) Draft {
	if text == "" {
		return Draft{}
	}
	return Draft{Runs: []Run{{Text: text}}}
}

// Normalized returns an equivalent Draft with empty text runs dropped, adjacent
// text runs merged and token pointers cloned.
func (d Draft) Normalized() Draft {
	var out []Run
	for _, r := range d.Runs {
		if r.Token != nil {
			t := *r.Token
			out = append(out, Run{Token: &t})
			continue
		}
		if r.Text == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Token == nil {
			out[n-1].Text += r.Text
		} else {
			out = append(out, Run{Text: r.Text})
		}
	}
	return Draft{Runs: out}
}

// Text returns the draft as plain text with each inline token replaced by its
// Label.
func (d Draft) Text() string {
	var b strings.Builder
	for _, r := range d.Runs {
		if r.Token != nil {
			b.WriteString(r.Token.Label)
		} else {
			b.WriteString(r.Text)
		}
	}
	return b.String()
}

// Tokens returns the draft's inline tokens in order.
func (d Draft) Tokens() []Token {
	var out []Token
	for _, r := range d.Runs {
		if r.Token != nil {
			out = append(out, *r.Token)
		}
	}
	return out
}

// Empty reports whether the draft holds no tokens and no text.
func (d Draft) Empty() bool {
	for _, r := range d.Runs {
		if r.Token != nil || r.Text != "" {
			return false
		}
	}
	return true
}

// Blank reports whether the draft holds no tokens and only whitespace text.
func (d Draft) Blank() bool {
	for _, r := range d.Runs {
		if r.Token != nil || strings.TrimSpace(r.Text) != "" {
			return false
		}
	}
	return true
}

// Equal reports whether d and other normalize to the same sequence of runs.
func (d Draft) Equal(other Draft) bool {
	a, b := d.Normalized().Runs, other.Normalized().Runs
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if (a[i].Token == nil) != (b[i].Token == nil) {
			return false
		}
		if a[i].Token != nil {
			if *a[i].Token != *b[i].Token {
				return false
			}
		} else if a[i].Text != b[i].Text {
			return false
		}
	}
	return true
}

// docRun is an internal run of the inline token editor; each token occurrence
// gets a monotonic seq so core.Text keeps its mounted chip view across edits.
type docRun struct {
	text  string
	token *Token
	seq   int
}

type tokenDoc struct {
	runs    []docRun
	nextSeq int
}

func (d *tokenDoc) allocSeq() int {
	d.nextSeq++
	return d.nextSeq
}

func (d *tokenDoc) draft() Draft {
	if len(d.runs) == 0 {
		return Draft{}
	}
	runs := make([]Run, len(d.runs))
	for i, r := range d.runs {
		if r.token != nil {
			t := *r.token
			runs[i] = Run{Token: &t}
		} else {
			runs[i] = Run{Text: r.text}
		}
	}
	return Draft{Runs: runs}
}

// setDraft replaces the document with next while reusing existing token seqs
// greedily in order so unchanged chips keep their mounted scopes.
func (d *tokenDoc) setDraft(next Draft) {
	norm := next.Normalized()
	reused := make([]bool, len(d.runs))
	out := make([]docRun, 0, len(norm.Runs))
	for _, r := range norm.Runs {
		if r.Token == nil {
			out = append(out, docRun{text: r.Text})
			continue
		}
		tok := *r.Token
		seq := 0
		for i, old := range d.runs {
			if !reused[i] && old.token != nil && *old.token == tok {
				reused[i] = true
				seq = old.seq
				break
			}
		}
		if seq == 0 {
			seq = d.allocSeq()
		}
		out = append(out, docRun{token: &tok, seq: seq})
	}
	d.runs = out
}

// len returns the document's length in UTF-16 units (1 per token).
func (d *tokenDoc) len() int {
	n := 0
	for _, r := range d.runs {
		if r.token != nil {
			n++
		} else {
			n += core.UTF16Len(r.text)
		}
	}
	return n
}

// suggestString projects the document to a string with tokenRune in each
// token's place, matching UTF-16 offsets 1:1.
func (d *tokenDoc) suggestString() string {
	var b strings.Builder
	for _, r := range d.runs {
		if r.token != nil {
			b.WriteRune(tokenRune)
		} else {
			b.WriteString(r.text)
		}
	}
	return b.String()
}

// sliceText returns the plain text for UTF-16 range [from, to), replacing each
// token inside the range with its Label.
func (d *tokenDoc) sliceText(from, to int) string {
	if from >= to {
		return ""
	}
	var b strings.Builder
	at := 0
	for _, r := range d.runs {
		if r.token != nil {
			if at >= from && at+1 <= to {
				b.WriteString(r.token.Label)
			}
			at++
			continue
		}
		n := core.UTF16Len(r.text)
		lo := max(from, at) - at
		hi := min(to, at+n) - at
		if lo < hi {
			b.WriteString(r.text[core.UTF16Offset(r.text, lo):core.UTF16Offset(r.text, hi)])
		}
		at += n
	}
	return b.String()
}

// posOfSeq returns the UTF-16 start offset of the token with seq, or -1.
func (d *tokenDoc) posOfSeq(seq int) int {
	at := 0
	for _, r := range d.runs {
		if r.token != nil {
			if r.seq == seq {
				return at
			}
			at++
		} else {
			at += core.UTF16Len(r.text)
		}
	}
	return -1
}

// tokenAt returns the token covering [pos, pos+1), if any.
func (d *tokenDoc) tokenAt(pos int) (Token, bool) {
	at := 0
	for _, r := range d.runs {
		if r.token != nil {
			if at == pos {
				return *r.token, true
			}
			at++
		} else {
			at += core.UTF16Len(r.text)
		}
	}
	return Token{}, false
}

// prevPos returns the previous caret boundary before pos (stepping whole over
// a token or surrogate-pair rune).
func (d *tokenDoc) prevPos(pos int) int {
	if pos <= 0 {
		return 0
	}
	at := 0
	for _, r := range d.runs {
		if r.token != nil {
			if pos == at+1 {
				return at
			}
			at++
			continue
		}
		n := core.UTF16Len(r.text)
		if pos <= at+n {
			b := core.UTF16Offset(r.text, pos-at)
			_, size := utf8.DecodeLastRuneInString(r.text[:b])
			return at + core.UTF16Len(r.text[:b-size])
		}
		at += n
	}
	return d.len()
}

// nextPos returns the next caret boundary after pos (stepping whole over a
// token or surrogate-pair rune).
func (d *tokenDoc) nextPos(pos int) int {
	total := d.len()
	if pos >= total {
		return total
	}
	at := 0
	for _, r := range d.runs {
		if r.token != nil {
			if pos == at {
				return at + 1
			}
			at++
			continue
		}
		n := core.UTF16Len(r.text)
		if pos < at+n {
			b := core.UTF16Offset(r.text, pos-at)
			_, size := utf8.DecodeRuneInString(r.text[b:])
			return at + core.UTF16Len(r.text[:b+size])
		}
		at += n
	}
	return total
}

// prevWord returns the previous word boundary before pos, treating each inline
// token as an atomic word.
func (d *tokenDoc) prevWord(cx *core.Scope, pos int) int {
	if pos <= 0 {
		return 0
	}
	if _, ok := d.tokenAt(pos - 1); ok {
		return pos - 1
	}
	s := d.suggestString()
	next := cx.NextWord(s, pos, -1)
	if next >= pos {
		return d.prevPos(pos)
	}
	return next
}

// nextWord returns the next word boundary after pos, treating each inline token
// as an atomic word.
func (d *tokenDoc) nextWord(cx *core.Scope, pos int) int {
	total := d.len()
	if pos >= total {
		return total
	}
	if _, ok := d.tokenAt(pos); ok {
		return pos + 1
	}
	s := d.suggestString()
	next := cx.NextWord(s, pos, 1)
	if next <= pos {
		return d.nextPos(pos)
	}
	return next
}

// wordRange returns the [start, end) range of the word or token at pos.
func (d *tokenDoc) wordRange(cx *core.Scope, pos int) (int, int) {
	total := d.len()
	if total == 0 {
		return 0, 0
	}
	if pos < total {
		if _, ok := d.tokenAt(pos); ok {
			return pos, pos + 1
		}
	}
	if pos > 0 && pos == total {
		if _, ok := d.tokenAt(pos - 1); ok {
			return pos - 1, pos
		}
	}
	return cx.WordRange(d.suggestString(), min(pos, total))
}

// replace replaces UTF-16 range [from, to) with insert, normalizes adjacent
// text runs, preserves seqs on untouched tokens, and returns the UTF-16 offset
// immediately after the inserted runs.
func (d *tokenDoc) replace(from, to int, insert ...Run) int {
	total := d.len()
	from = max(0, min(from, total))
	to = max(from, min(to, total))

	var out []docRun
	appendRun := func(r docRun) {
		if r.token == nil {
			if r.text == "" {
				return
			}
			if n := len(out); n > 0 && out[n-1].token == nil {
				out[n-1].text += r.text
				return
			}
		}
		out = append(out, r)
	}

	at := 0
	inserted := false
	emitInsert := func() int {
		added := 0
		for _, r := range insert {
			if r.Token != nil {
				t := *r.Token
				appendRun(docRun{token: &t, seq: d.allocSeq()})
				added++
			} else if r.Text != "" {
				appendRun(docRun{text: r.Text})
				added += core.UTF16Len(r.Text)
			}
		}
		return added
	}

	added := 0
	for _, r := range d.runs {
		if r.token != nil {
			if !inserted && from == at {
				added = emitInsert()
				inserted = true
			}
			if at+1 <= from || at >= to {
				appendRun(r)
			}
			at++
			continue
		}
		n := core.UTF16Len(r.text)
		end := at + n
		if end <= from {
			appendRun(r)
		} else if at >= to {
			if !inserted {
				added = emitInsert()
				inserted = true
			}
			appendRun(r)
		} else {
			if from > at {
				b := core.UTF16Offset(r.text, from-at)
				appendRun(docRun{text: r.text[:b]})
			}
			if !inserted {
				added = emitInsert()
				inserted = true
			}
			if to < end {
				b := core.UTF16Offset(r.text, to-at)
				appendRun(docRun{text: r.text[b:]})
			}
		}
		at = end
	}
	if !inserted {
		added = emitInsert()
	}
	d.runs = slices.Clip(out)
	return from + added
}
