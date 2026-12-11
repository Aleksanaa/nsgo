package chat

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base"
)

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

func toBaseToken(t Token) base.InlineToken {
	return base.InlineToken{ID: t.ID, Label: t.Label, Kind: t.Kind}
}

func fromBaseToken(t base.InlineToken) Token {
	return Token{ID: t.ID, Label: t.Label, Kind: t.Kind}
}

func toBaseRun(r Run) base.TokenRun {
	if r.Token != nil {
		t := toBaseToken(*r.Token)
		return base.TokenRun{Token: &t}
	}
	return base.TokenRun{Text: r.Text}
}

func toBaseDraft(d Draft) base.TokenDraft {
	if len(d.Runs) == 0 {
		return base.TokenDraft{}
	}
	runs := make([]base.TokenRun, len(d.Runs))
	for i, r := range d.Runs {
		runs[i] = toBaseRun(r)
	}
	return base.TokenDraft{Runs: runs}
}

func fromBaseDraft(d base.TokenDraft) Draft {
	if len(d.Runs) == 0 {
		return Draft{}
	}
	runs := make([]Run, len(d.Runs))
	for i, r := range d.Runs {
		if r.Token != nil {
			t := fromBaseToken(*r.Token)
			runs[i] = Run{Token: &t}
		} else {
			runs[i] = Run{Text: r.Text}
		}
	}
	return Draft{Runs: runs}
}
