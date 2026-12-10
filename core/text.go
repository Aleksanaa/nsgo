package core

import (
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Text is laid out once: the engine prepares it with the platform's
// TextEngine, measures it at the widths layout asks for and lays it out
// at its final size. The main thread only draws the result.

// AttachmentLayout is a TextLayout of text with attachments. The engine
// asks it where each went after laying the text out.
type AttachmentLayout interface {
	// Attachment returns the box of attachment i in the content box, or
	// false when the line limit cut it off.
	Attachment(i int) (Bounds, bool)
}

// LineLayout is a TextLayout that reports its lines. The core asks it
// only when the text has an OnTextLayout handler, on the engine side,
// before the layout goes to the main thread; the core fills Text in.
type LineLayout interface {
	TextLines() []TextLine
}

// ApproxTextEngine measures text without a platform: every character is
// 0.6 of the font size wide, lines are 1.2 of it tall, and lines wrap at
// spaces. Its font's ascent is the line, its descent 0 and its x height
// half the font size. Headless tests use it.
type ApproxTextEngine struct{}

var (
	approxTextPool   = sync.Pool{New: func() any { return &approxText{} }}
	approxLayoutPool = sync.Pool{New: func() any { return &ApproxLayout{} }}
)

// Prepare implements TextEngine.
func (ApproxTextEngine) Prepare(t *driver.AttributedText) driver.PreparedText {
	a := approxTextPool.Get().(*approxText)
	a.t = *t
	return a
}

type approxText struct{ t driver.AttributedText }

// ApproxLayout is the TextLayout of ApproxTextEngine: the text's lines.
type ApproxLayout struct {
	Lines []string
	Size  Size
	// lines are the lines' boxes and offsets, for TextLines.
	lines []TextLine
	// attachments are the boxes of the text's attachments, cut off
	// unless shown.
	attachments []approxBox
	// carets hit-tests the lines, computed lazily on first caret query.
	carets      driver.CaretLayout
	caretsReady bool
	srcText     string
	srcCW       Points
	srcAtts     []driver.TextAttachment
	rawLines    []approxLine
	rawSingle   approxLine
	hasSingle   bool
	// inline single-line backing arrays avoid heap slices for the common case.
	lineTextBuf [1]string
	lineBoxBuf  [1]TextLine
	// pooled marks a layout handed out by approxText.Layout so Release
	// returns it to approxLayoutPool at most once.
	pooled bool
}

type approxBox struct {
	box   Bounds
	shown bool
}

// Release implements TextLayout.
func (l *ApproxLayout) Release() {
	if l == nil || !l.pooled {
		return
	}
	l.pooled = false
	l.Size = Size{}
	l.carets = nil
	l.caretsReady = false
	l.srcText = ""
	l.srcCW = 0
	l.srcAtts = nil
	l.rawSingle = approxLine{}
	l.hasSingle = false
	l.lineTextBuf[0] = ""
	l.lineBoxBuf[0] = TextLine{}

	const maxPooledCap = 16
	if cap(l.rawLines) <= maxPooledCap {
		clear(l.rawLines)
		l.rawLines = l.rawLines[:0]
	} else {
		l.rawLines = nil
	}
	if cap(l.Lines) > 1 && cap(l.Lines) <= maxPooledCap {
		clear(l.Lines)
		l.Lines = l.Lines[:0]
	} else {
		l.Lines = nil
	}
	if cap(l.lines) > 1 && cap(l.lines) <= maxPooledCap {
		clear(l.lines)
		l.lines = l.lines[:0]
	} else {
		l.lines = nil
	}
	if cap(l.attachments) <= maxPooledCap {
		clear(l.attachments)
		l.attachments = l.attachments[:0]
	} else {
		l.attachments = nil
	}
	approxLayoutPool.Put(l)
}

// TextLines implements LineLayout.
func (l *ApproxLayout) TextLines() []TextLine { return l.lines }

func (l *ApproxLayout) ensureCarets() {
	if l.caretsReady {
		return
	}
	l.caretsReady = true
	lines := l.rawLines
	if l.hasSingle {
		lines = []approxLine{l.rawSingle}
	}
	l.carets = buildApproxCarets(l.srcText, l.srcCW, l.srcAtts, lines, l.lines)
}

// HitTest returns the caret nearest p in the layout's content box.
func (l *ApproxLayout) HitTest(p Point) Caret {
	l.ensureCarets()
	return l.carets.HitTest(p)
}

// CaretRect returns the caret at c, as high as its line.
func (l *ApproxLayout) CaretRect(c Caret) (Bounds, bool) {
	l.ensureCarets()
	return l.carets.CaretRect(c)
}

// RangeRects appends to out the boxes covering UTF-16 offsets start to
// end.
func (l *ApproxLayout) RangeRects(start, end int, out []Bounds) []Bounds {
	l.ensureCarets()
	return l.carets.RangeRects(start, end, out)
}

// Attachment implements AttachmentLayout.
func (l *ApproxLayout) Attachment(i int) (Bounds, bool) {
	if i < 0 || i >= len(l.attachments) {
		return Bounds{}, false
	}
	return l.attachments[i].box, l.attachments[i].shown
}

func (a approxText) charWidth() Points { return a.t.Style.Font.Size*0.6 + a.t.Style.LetterSpacing }
func (a approxText) lineHeight() Points {
	if h := a.t.Style.LineHeight; h > 0 {
		return h
	}
	return a.t.Style.Font.Size * 1.2
}

// fontMetrics splits the line height into ascent above the baseline and descent below it,
// distributing extra explicit LineHeight as half-leading so middle- or descent-aligned inline
// attachments do not add their entire below-baseline extent on top of lineHeight.
func (a approxText) fontMetrics() (font driver.FontExtent, baseAscent, baseDescent Points) {
	fs := a.t.Style.Font.Size
	lh := a.lineHeight()
	nat := fs * 1.2
	fontDescent := fs * 0.25
	font = driver.FontExtent{
		Ascent:  nat - fontDescent,
		Descent: fontDescent,
		XHeight: fs / 2,
	}
	if lh >= nat {
		lead := (lh - nat) / 2
		baseAscent = font.Ascent + lead
		return font, baseAscent, lh - baseAscent
	}
	if nat > 0 {
		baseAscent = lh * (font.Ascent / nat)
		return font, baseAscent, lh - baseAscent
	}
	return font, 0, 0
}

// approxLine is a line of approxText: its words joined by single spaces,
// and where its attachments sit.
type approxLine struct {
	text           string
	start, end     int // byte offsets of its first and last words
	width          Points
	ascent, height Points
	atts           []approxAtt
}

type approxAtt struct {
	index int    // in the text's attachments
	x     Points // from the line's start
}

// attachmentAt returns the index of the attachment at byte offset i.
func (a approxText) attachmentAt(i int) int {
	for k, at := range a.t.Attachments {
		if at.Offset == i {
			return k
		}
	}
	return -1
}

// wordWidth is the width of word, which starts at byte offset at.
func (a approxText) wordWidth(word string, at int) Points {
	var w Points
	for i, r := range word {
		if k := a.attachmentAt(at + i); r == driver.AttachmentRune && k >= 0 {
			w += a.t.Attachments[k].Size.Width
		} else {
			w += a.charWidth()
		}
	}
	return w
}

func (a approxText) appendLines(out []approxLine, maxWidth Points) []approxLine {
	cw := a.charWidth()
	font, baseAscent, baseDescent := a.fontMetrics()
	var line approxLine
	started := false
	contiguous := false
	start := 0 // the paragraph's byte offset
	flush := func() {
		line.ascent = baseAscent
		below := baseDescent
		if !started {
			line.start, line.end = start, start
		}
		for _, at := range line.atts {
			above, b := a.t.Attachments[at.index].Extent(font)
			line.ascent = max(line.ascent, above)
			below = max(below, b)
		}
		line.height = line.ascent + below
		out = append(out, line)
		line, started, contiguous = approxLine{}, false, false
	}
	place := func(word string, at int) {
		if started {
			line.width += cw
			if contiguous && at == line.end+1 {
				line.end = at + len(word)
				line.text = a.t.Text[line.start:line.end]
			} else {
				contiguous = false
				line.text += " " + word
				line.end = at + len(word)
			}
		} else {
			line.start = at
			line.end = at + len(word)
			line.text = word
			contiguous = true
		}
		for i, r := range word {
			if k := a.attachmentAt(at + i); r == driver.AttachmentRune && k >= 0 {
				line.atts = append(line.atts, approxAtt{index: k, x: line.width})
				line.width += a.t.Attachments[k].Size.Width
			} else {
				line.width += cw
			}
		}
		started = true
	}
	for para := range strings.SplitSeq(a.t.Text, "\n") {
		for i := 0; i < len(para); {
			if para[i] == ' ' {
				i++
				continue
			}
			j := i
			for j < len(para) && para[j] != ' ' {
				j++
			}
			word, at := para[i:j], start+i
			i = j
			if maxWidth.IsAuto() || cw <= 0 {
				place(word, at)
				continue
			}
			ww := a.wordWidth(word, at)
			if started && line.width+cw+ww > maxWidth+0.01 {
				flush()
			}
			// A word wider than the line breaks between its characters.
			for ww > maxWidth+0.01 && utf8.RuneCountInString(word) > 1 {
				fit, w := 0, Points(0)
				for k, r := range word {
					rw := cw
					if n := a.attachmentAt(at + k); r == driver.AttachmentRune && n >= 0 {
						rw = a.t.Attachments[n].Size.Width
					}
					if k > 0 && w+rw > maxWidth+0.01 {
						break
					}
					w += rw
					fit = k + utf8.RuneLen(r)
				}
				if fit >= len(word) {
					break
				}
				place(word[:fit], at)
				flush()
				word, at = word[fit:], at+fit
				ww = a.wordWidth(word, at)
			}
			place(word, at)
		}
		flush()
		start += len(para) + 1
	}
	if n := a.t.MaxLines; n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

func (a approxText) size(lines []approxLine) Size {
	var s Size
	for _, l := range lines {
		s.Width = max(s.Width, l.width)
		s.Height += l.height
	}
	return s
}

// singleLine handles the common case: a single paragraph without attachments,
// leading/trailing spaces, or collapsed double spaces that fits within maxWidth.
func (a *approxText) singleLine(maxWidth Points) (approxLine, bool) {
	if len(a.t.Attachments) > 0 {
		return approxLine{}, false
	}
	s := a.t.Text
	if s == "" {
		_, baseAscent, baseDescent := a.fontMetrics()
		return approxLine{ascent: baseAscent, height: baseAscent + baseDescent}, true
	}
	if s[0] == ' ' || s[len(s)-1] == ' ' {
		return approxLine{}, false
	}
	var runes int
	prevSpace := false
	for i := 0; i < len(s); {
		b := s[i]
		if b < utf8.RuneSelf {
			if b == '\n' {
				return approxLine{}, false
			}
			if b == ' ' {
				if prevSpace {
					return approxLine{}, false
				}
				prevSpace = true
			} else {
				prevSpace = false
			}
			runes++
			i++
		} else {
			prevSpace = false
			_, sz := utf8.DecodeRuneInString(s[i:])
			runes++
			i += sz
		}
	}
	cw := a.charWidth()
	w := Points(runes) * cw
	if !maxWidth.IsAuto() && cw > 0 && w > maxWidth+0.01 {
		return approxLine{}, false
	}
	_, baseAscent, baseDescent := a.fontMetrics()
	return approxLine{text: s, start: 0, end: len(s), width: w, ascent: baseAscent, height: baseAscent + baseDescent}, true
}

func (a *approxText) measureLines(maxWidth Points) Size {
	var total Size
	cw := a.charWidth()
	font, baseAscent, baseDescent := a.fontMetrics()
	maxLines := a.t.MaxLines
	lineCount := 0
	var lineW, lineAscent, lineBelow Points
	started := false
	start := 0
	flush := func() bool {
		ascent := max(baseAscent, lineAscent)
		below := max(baseDescent, lineBelow)
		h := ascent + below
		total.Width = max(total.Width, lineW)
		total.Height += h
		lineCount++
		lineW, lineAscent, lineBelow = 0, 0, 0
		started = false
		return maxLines > 0 && lineCount >= maxLines
	}
	place := func(word string, at int) {
		if started {
			lineW += cw
		}
		if len(a.t.Attachments) == 0 {
			lineW += Points(utf8.RuneCountInString(word)) * cw
		} else {
			for i, r := range word {
				if k := a.attachmentAt(at + i); r == driver.AttachmentRune && k >= 0 {
					att := a.t.Attachments[k]
					lineW += att.Size.Width
					above, below := att.Extent(font)
					lineAscent = max(lineAscent, above)
					lineBelow = max(lineBelow, below)
				} else {
					lineW += cw
				}
			}
		}
		started = true
	}
	for para := range strings.SplitSeq(a.t.Text, "\n") {
		for i := 0; i < len(para); {
			if para[i] == ' ' {
				i++
				continue
			}
			j := i
			for j < len(para) && para[j] != ' ' {
				j++
			}
			word, at := para[i:j], start+i
			i = j
			if maxWidth.IsAuto() || cw <= 0 {
				place(word, at)
				continue
			}
			ww := a.wordWidth(word, at)
			if started && lineW+cw+ww > maxWidth+0.01 {
				if flush() {
					return total
				}
			}
			for ww > maxWidth+0.01 && utf8.RuneCountInString(word) > 1 {
				fit, w := 0, Points(0)
				for k, r := range word {
					rw := cw
					if n := a.attachmentAt(at + k); r == driver.AttachmentRune && n >= 0 {
						rw = a.t.Attachments[n].Size.Width
					}
					if k > 0 && w+rw > maxWidth+0.01 {
						break
					}
					w += rw
					fit = k + utf8.RuneLen(r)
				}
				if fit >= len(word) {
					break
				}
				place(word[:fit], at)
				if flush() {
					return total
				}
				word, at = word[fit:], at+fit
				ww = a.wordWidth(word, at)
			}
			place(word, at)
		}
		if flush() {
			return total
		}
		start += len(para) + 1
	}
	return total
}

func (a *approxText) Measure(maxWidth Points) Size {
	if line, ok := a.singleLine(maxWidth); ok {
		return Size{Width: line.width, Height: line.height}
	}
	return a.measureLines(maxWidth)
}

func (a *approxText) Layout(size Size) driver.TextLayout {
	l := approxLayoutPool.Get().(*ApproxLayout)
	l.pooled = true
	if line, ok := a.singleLine(size.Width + 0.01); ok {
		l.Size = size
		l.srcText = a.t.Text
		l.srcCW = a.charWidth()
		l.rawSingle = line
		l.hasSingle = true
		fs := a.t.Style.Font.Size
		l.lineTextBuf[0] = line.text
		l.Lines = l.lineTextBuf[:1]
		l.lineBoxBuf[0] = TextLine{Start: line.start, End: line.end,
			Bounds:   Bounds{Origin: Point{X: 0, Y: 0}, Size: Size{Width: line.width, Height: line.height}},
			Ascender: line.ascent, Descender: line.height - line.ascent, CapHeight: fs * 0.7, XHeight: fs / 2}
		l.lines = l.lineBoxBuf[:1]
		return l
	}
	lines := a.appendLines(l.rawLines[:0], size.Width+0.01)
	l.Size = size
	l.srcText = a.t.Text
	l.srcCW = a.charWidth()
	l.srcAtts = a.t.Attachments
	l.rawLines = lines
	if n := len(a.t.Attachments); n > 0 {
		if cap(l.attachments) >= n {
			l.attachments = l.attachments[:n]
			clear(l.attachments)
		} else {
			l.attachments = make([]approxBox, n)
		}
	} else {
		l.attachments = l.attachments[:0]
	}
	if len(lines) <= 1 {
		l.Lines = l.lineTextBuf[:0]
		l.lines = l.lineBoxBuf[:0]
	} else {
		if cap(l.Lines) >= len(lines) {
			l.Lines = l.Lines[:0]
		} else {
			l.Lines = make([]string, 0, len(lines))
		}
		if cap(l.lines) >= len(lines) {
			l.lines = l.lines[:0]
		} else {
			l.lines = make([]TextLine, 0, len(lines))
		}
	}
	var y Points
	fs := a.t.Style.Font.Size
	font, _, _ := a.fontMetrics()
	for _, line := range lines {
		l.Lines = append(l.Lines, line.text)
		l.lines = append(l.lines, TextLine{Start: line.start, End: line.end,
			Bounds:   Bounds{Origin: Point{X: 0, Y: y}, Size: Size{Width: line.width, Height: line.height}},
			Ascender: line.ascent, Descender: line.height - line.ascent, CapHeight: fs * 0.7, XHeight: fs / 2})
		for _, at := range line.atts {
			att := a.t.Attachments[at.index]
			top := y + line.ascent - att.Ascent(font)
			l.attachments[at.index] = approxBox{box: Bounds{Origin: Point{X: at.x, Y: top}, Size: att.Size}, shown: true}
		}
		y += line.height
	}
	return l
}

// buildApproxCarets reads the caret lines of lines, laid out at boxes: each
// character is a cluster as wide as it measures, the spaces between two
// words one character together.
func buildApproxCarets(text string, cw Points, atts []driver.TextAttachment, lines []approxLine, boxes []TextLine) driver.CaretLayout {
	units := func(byteOffset int) int { return driver.UTF16Len(text[:min(byteOffset, len(text))]) }
	out := make(driver.CaretLayout, len(lines))
	for i, line := range lines {
		end := len(text)
		if i+1 < len(lines) {
			end = lines[i+1].start
		}
		cl := driver.CaretLine{Start: units(line.start), End: units(end), Box: boxes[i].Bounds}
		if i == 0 {
			cl.Start = 0
		}
		x, unit, space := Points(0), cl.Start, false
		if i == 0 {
			unit = units(line.start)
		}
		for k, r := range text[line.start:line.end] {
			w := cw
			if r == driver.AttachmentRune {
				for idx, at := range atts {
					if at.Offset == line.start+k {
						w = atts[idx].Size.Width
						break
					}
				}
			} else if r == ' ' && space {
				w = 0 // spaces collapse into one
			}
			space = r == ' '
			n := len(utf16.Encode([]rune{r}))
			cl.Clusters = append(cl.Clusters, driver.CaretCluster{Start: unit, End: unit + n, Left: x, Right: x + w})
			x += w
			unit += n
		}
		out[i] = cl
	}
	return out
}

func (a *approxText) Release() {
	a.t = driver.AttributedText{}
	approxTextPool.Put(a)
}

// TextCaretAt returns the caret nearest p, a point in the text's frame, after
// the last commit: its UTF-16 offset, and upstream when it stays at the end
// of a wrapped line. False while the text is not laid out.
func (r *Ref) TextCaretAt(p Point) (offset int, upstream, ok bool) {
	tn := r.laidOut()
	if tn == nil {
		return 0, false, false
	}
	c := driver.HitTest(tn.layout, Point{X: p.X - tn.shownBox.Origin.X, Y: p.Y - tn.shownBox.Origin.Y})
	return c.Offset, c.Affinity == driver.Upstream, true
}

// TextCaretBox returns the caret's box at UTF-16 offset, a box of no width
// as tall as its line, in the text's frame; upstream takes the earlier line
// where one offset is at both.
func (r *Ref) TextCaretBox(offset int, upstream bool) (Bounds, bool) {
	tn := r.laidOut()
	if tn == nil {
		return Bounds{}, false
	}
	affinity := driver.Downstream
	if upstream {
		affinity = driver.Upstream
	}
	b, ok := driver.CaretRect(tn.layout, driver.Caret{Offset: offset, Affinity: affinity})
	b.Origin.X += tn.shownBox.Origin.X
	b.Origin.Y += tn.shownBox.Origin.Y
	return b, ok
}

// TextRangeBoxes returns the line-high boxes of the UTF-16 range from start
// to end, in the text's frame.
func (r *Ref) TextRangeBoxes(start, end int) []Bounds {
	tn := r.laidOut()
	if tn == nil {
		return nil
	}
	boxes := driver.RangeRects(tn.layout, start, end, nil)
	for i := range boxes {
		boxes[i].Origin.X += tn.shownBox.Origin.X
		boxes[i].Origin.Y += tn.shownBox.Origin.Y
	}
	return boxes
}

func (r *Ref) laidOut() *textNode {
	if r == nil || r.n == nil || r.n.deleted || r.n.text == nil || r.n.text.layout == nil {
		return nil
	}
	return r.n.text
}

// WordRange returns the UTF-16 range [start, end) of the word at offset in
// text, by the platform's word breaker (Apple's dictionary tokenizer, which
// segments Chinese and Japanese into words) or else Unicode word boundaries,
// which a nil Scope uses.
func (cx *Scope) WordRange(text string, offset int) (start, end int) {
	if wb, ok := cx.wordBreaker(); ok {
		return wb.WordRange(text, offset)
	}
	return driver.WordRange(text, offset)
}

// NextWord returns the UTF-16 offset of the next word boundary from offset in
// text going forward (dir > 0) or backward (dir < 0), by the platform's word
// breaker or else Unicode word boundaries.
func (cx *Scope) NextWord(text string, offset int, dir int) int {
	if wb, ok := cx.wordBreaker(); ok {
		return wb.NextWord(text, offset, dir)
	}
	return driver.NextWord(text, offset, dir)
}

func (cx *Scope) wordBreaker() (driver.WordBreaker, bool) {
	if cx == nil {
		return nil, false
	}
	t := cx.tree()
	if t == nil {
		return nil, false
	}
	wb, ok := unwrapPlatform(t.text).(driver.WordBreaker)
	return wb, ok
}
