package chat

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

const (
	tokenHistoryLimit  = 200
	tokenCoalesceDelay = time.Second
)

type editKind uint8

const (
	editDistinct editKind = iota
	editInsert
	editDelete
)

type undoEntry struct {
	draft     Draft
	anchor    int
	head      int
	kind      editKind
	timestamp time.Time
}

type tokenEditorConfig struct {
	tokens            func() Draft
	onTokensChange    func(Draft)
	onSubmit          func(Draft)
	onSend            func()
	renderToken       func(cx *core.Scope, token Token, selected bool) core.Node
	label             string
	placeholder       string
	placeholderFunc   func() string
	testID            string
	suggest           *core.Suggest
	listed            func() bool
	autoFocus         bool
	ref               *core.Ref
	onFocus           func()
	onBlur            func()
	onSelectionChange func(core.TextRange)
	onCaretMove       func(core.CaretEvent)
	onPaste           func(core.PasteEvent)
	pasteBehavior     core.PasteBehavior
	onHeightChange    func(core.Points)
	// draftSignal is updated on every draft change so Composer's Send/Stop
	// button and at-rest height check follow both controlled and uncontrolled
	// drafts through one reactive read.
	draftSignal *core.Signal[Draft]
}

type tokenEditor struct {
	cx  *core.Scope
	cfg tokenEditorConfig

	doc          tokenDoc
	anchor, head int
	undo, redo   []undoEntry

	lastEmitted Draft
	hasEmitted  bool

	rev       *core.Signal[int]
	selRev    *core.Signal[int]
	geo       *core.Signal[int]
	focused   *core.Signal[bool]
	composing *core.Signal[string]
	sink      *core.Signal[string]
	typed     string
	flushing  bool

	sinkRef    *core.Ref
	textRef    *core.Ref
	contentRef *core.Ref
	scrollRef  *core.Ref

	scrollY  *core.Signal[core.Points]
	viewport *core.Signal[core.Size]

	goalX   core.Points
	hasGoal bool

	dragging   bool
	dragUnit   int
	dragAnchor int
	dragFrom   int
	dragTo     int

	lastSel       core.TextRange
	hasLastSel    bool
	lastCaret     core.Bounds
	lastPageCaret core.Bounds
	hasLastCaret  bool
}

func newTokenEditor(cx *core.Scope, cfg tokenEditorConfig) *tokenEditor {
	sinkRef := cfg.ref
	if sinkRef == nil {
		sinkRef = new(core.Ref)
	}
	e := &tokenEditor{
		cx:         cx,
		cfg:        cfg,
		rev:        core.NewSignal(cx, 0),
		selRev:     core.NewSignal(cx, 0),
		geo:        core.NewSignal(cx, 0),
		focused:    core.NewSignal(cx, false),
		composing:  core.NewSignal(cx, ""),
		sink:       core.NewSignal(cx, ""),
		sinkRef:    sinkRef,
		textRef:    new(core.Ref),
		contentRef: new(core.Ref),
		scrollRef:  new(core.Ref),
		scrollY:    core.NewSignal(cx, core.Points(0)),
		viewport:   core.NewSignal(cx, core.Size{}),
	}
	if cfg.tokens != nil {
		initial := core.Untracked(cx, cfg.tokens).Normalized()
		e.doc.setDraft(initial)
		end := e.doc.len()
		e.anchor, e.head = end, end
		e.lastEmitted, e.hasEmitted = initial, true
		if cfg.draftSignal != nil {
			cfg.draftSignal.Set(initial)
		}
		if cfg.suggest != nil {
			cfg.suggest.Sync(e.doc.suggestString())
		}
		cx.Effect(func() {
			ext := cfg.tokens().Normalized()
			cx.Untrack(func() {
				if e.hasEmitted && ext.Equal(e.lastEmitted) {
					return
				}
				e.syncExternal(ext)
			})
		})
	} else if cfg.draftSignal != nil {
		cfg.draftSignal.Set(Draft{})
	}
	cx.Effect(func() {
		e.rev.Get()
		e.selRev.Get()
		e.geo.Get()
		focused := e.focused.Get()
		cx.Untrack(func() {
			e.updateCaretAndReveal(focused)
		})
	})
	return e
}

func (e *tokenEditor) from() int { return min(e.anchor, e.head) }
func (e *tokenEditor) to() int   { return max(e.anchor, e.head) }

func (e *tokenEditor) draft() Draft { return e.doc.draft() }

func (e *tokenEditor) syncExternal(next Draft) {
	wasEmpty := e.doc.len() == 0
	e.doc.setDraft(next)
	e.lastEmitted, e.hasEmitted = next, true
	total := e.doc.len()
	if wasEmpty && total > 0 {
		e.anchor, e.head = total, total
	} else {
		e.anchor = min(e.anchor, total)
		e.head = min(e.head, total)
	}
	e.clearSink()
	e.hasGoal = false
	if e.cfg.draftSignal != nil {
		e.cfg.draftSignal.Set(next)
	}
	if e.cfg.suggest != nil {
		e.cfg.suggest.Sync(e.doc.suggestString())
	}
	e.bumpDoc()
	e.reportSelection()
}

func (e *tokenEditor) bumpDoc() {
	e.rev.Update(func(n int) int { return n + 1 })
	e.selRev.Update(func(n int) int { return n + 1 })
}

func (e *tokenEditor) bumpSel() {
	e.selRev.Update(func(n int) int { return n + 1 })
}

func (e *tokenEditor) setSelection(anchor, head int, clearGoal bool) {
	total := e.doc.len()
	anchor = max(0, min(anchor, total))
	head = max(0, min(head, total))
	if anchor == e.anchor && head == e.head {
		return
	}
	e.anchor, e.head = anchor, head
	if clearGoal {
		e.hasGoal = false
	}
	e.bumpSel()
	e.reportSelection()
	if e.cfg.suggest != nil {
		e.cfg.suggest.Feed(e.doc.suggestString(), core.TextRange{Start: e.from(), End: e.to()})
	}
}

func (e *tokenEditor) reportSelection() {
	r := core.TextRange{Start: e.from(), End: e.to()}
	if e.hasLastSel && r == e.lastSel {
		return
	}
	e.lastSel, e.hasLastSel = r, true
	if e.cfg.onSelectionChange != nil {
		e.cfg.onSelectionChange(r)
	}
}

func (e *tokenEditor) pushUndo(kind editKind) {
	now := e.cx.Now()
	if kind != editDistinct && len(e.undo) > 0 {
		last := &e.undo[len(e.undo)-1]
		if last.kind == kind && now.Sub(last.timestamp) <= tokenCoalesceDelay {
			last.timestamp = now
			e.redo = nil
			return
		}
	}
	e.undo = append(e.undo, undoEntry{
		draft:     e.doc.draft(),
		anchor:    e.anchor,
		head:      e.head,
		kind:      kind,
		timestamp: now,
	})
	if len(e.undo) > tokenHistoryLimit {
		e.undo = slices.Clone(e.undo[len(e.undo)-tokenHistoryLimit:])
	}
	e.redo = nil
}

func (e *tokenEditor) applyEdit(from, to int, kind editKind, insert ...Run) {
	e.pushUndo(kind)
	caret := e.doc.replace(from, to, insert...)
	e.anchor, e.head = caret, caret
	e.hasGoal = false
	e.emitChange()
}

func (e *tokenEditor) emitChange() {
	next := e.doc.draft()
	e.lastEmitted, e.hasEmitted = next, true
	if e.cfg.draftSignal != nil {
		e.cfg.draftSignal.Set(next)
	}
	e.bumpDoc()
	e.reportSelection()
	if e.cfg.onTokensChange != nil {
		e.cfg.onTokensChange(next)
	}
	if e.cfg.tokens != nil {
		actual := core.Untracked(e.cx, e.cfg.tokens).Normalized()
		if !actual.Equal(next) {
			e.syncExternal(actual)
			return
		}
	}
	if e.cfg.suggest != nil {
		e.cfg.suggest.Feed(e.doc.suggestString(), core.TextRange{Start: e.from(), End: e.to()})
	}
}

// acceptRun replaces UTF-16 range [from, to) with run, recorded as a distinct
// undo step, placing the caret immediately after the inserted content.
func (e *tokenEditor) acceptRun(from, to int, run Run) {
	e.clearSink()
	if run.Token != nil {
		e.applyEdit(from, to, editDistinct, run)
		return
	}
	if run.Text == "" {
		e.applyEdit(from, to, editDistinct)
		return
	}
	e.applyEdit(from, to, editDistinct, run)
}

func (e *tokenEditor) insertText(text string, kind editKind) {
	if text == "" {
		return
	}
	from, to := e.from(), e.to()
	if from < to && e.rangeHasToken(from, to) {
		kind = editDistinct
	}
	e.applyEdit(from, to, kind, TextRun(text))
}

func (e *tokenEditor) rangeHasToken(from, to int) bool {
	at := 0
	for _, r := range e.doc.runs {
		if r.token != nil {
			if at >= from && at < to {
				return true
			}
			at++
		} else {
			at += core.UTF16Len(r.text)
		}
	}
	return false
}

func (e *tokenEditor) deleteBackward() {
	from, to := e.from(), e.to()
	if from < to {
		kind := editDelete
		if e.rangeHasToken(from, to) || to-from > 2 {
			kind = editDistinct
		}
		e.applyEdit(from, to, kind)
		return
	}
	if from == 0 {
		return
	}
	prev := e.doc.prevPos(from)
	kind := editDelete
	if _, isTok := e.doc.tokenAt(prev); isTok {
		kind = editDistinct
	}
	e.applyEdit(prev, from, kind)
}

func (e *tokenEditor) deleteForward() {
	from, to := e.from(), e.to()
	if from < to {
		kind := editDelete
		if e.rangeHasToken(from, to) || to-from > 2 {
			kind = editDistinct
		}
		e.applyEdit(from, to, kind)
		return
	}
	if from >= e.doc.len() {
		return
	}
	next := e.doc.nextPos(from)
	kind := editDelete
	if _, isTok := e.doc.tokenAt(from); isTok {
		kind = editDistinct
	}
	e.applyEdit(from, next, kind)
}

func (e *tokenEditor) deleteWord(dir int) {
	from, to := e.from(), e.to()
	if from < to {
		e.applyEdit(from, to, editDistinct)
		return
	}
	var target int
	if dir < 0 {
		target = e.doc.prevWord(e.cx, from)
		if target < from {
			e.applyEdit(target, from, editDistinct)
		}
	} else {
		target = e.doc.nextWord(e.cx, from)
		if target > from {
			e.applyEdit(from, target, editDistinct)
		}
	}
}

func (e *tokenEditor) deleteToLineEnd(dir int) {
	from, to := e.from(), e.to()
	if from < to {
		e.applyEdit(from, to, editDistinct)
		return
	}
	target := e.lineEndPos(dir)
	if dir < 0 && target < from {
		e.applyEdit(target, from, editDistinct)
	} else if dir > 0 && target > from {
		e.applyEdit(from, target, editDistinct)
	}
}

func (e *tokenEditor) deleteToParagraphEnd(dir int) {
	from, to := e.from(), e.to()
	if from < to {
		e.applyEdit(from, to, editDistinct)
		return
	}
	target := e.paragraphEndPos(dir)
	if dir < 0 && target < from {
		e.applyEdit(target, from, editDistinct)
	} else if dir > 0 && target > from {
		e.applyEdit(from, target, editDistinct)
	}
}

func (e *tokenEditor) doUndo() {
	if len(e.undo) == 0 {
		return
	}
	e.clearSink()
	entry := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.redo = append(e.redo, undoEntry{
		draft:  e.doc.draft(),
		anchor: e.anchor,
		head:   e.head,
		kind:   editDistinct,
	})
	e.doc.setDraft(entry.draft)
	total := e.doc.len()
	e.anchor = max(0, min(entry.anchor, total))
	e.head = max(0, min(entry.head, total))
	e.hasGoal = false
	e.emitChange()
}

func (e *tokenEditor) doRedo() {
	if len(e.redo) == 0 {
		return
	}
	e.clearSink()
	entry := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.undo = append(e.undo, undoEntry{
		draft:  e.doc.draft(),
		anchor: e.anchor,
		head:   e.head,
		kind:   editDistinct,
	})
	e.doc.setDraft(entry.draft)
	total := e.doc.len()
	e.anchor = max(0, min(entry.anchor, total))
	e.head = max(0, min(entry.head, total))
	e.hasGoal = false
	e.emitChange()
}

func (e *tokenEditor) copySelection() string {
	from, to := e.from(), e.to()
	if from >= to {
		return ""
	}
	text := e.doc.sliceText(from, to)
	e.cx.SetClipboard(text)
	return text
}

func (e *tokenEditor) cutSelection() {
	from, to := e.from(), e.to()
	if from >= to {
		return
	}
	e.clearSink()
	e.copySelection()
	e.applyEdit(from, to, editDistinct)
}

func (e *tokenEditor) selectAll() {
	e.clearSink()
	e.setSelection(0, e.doc.len(), true)
}

func (e *tokenEditor) moveChar(dir int, extend bool) {
	if !extend && e.anchor != e.head {
		if dir < 0 {
			e.setSelection(e.from(), e.from(), true)
		} else {
			e.setSelection(e.to(), e.to(), true)
		}
		return
	}
	next := e.doc.nextPos(e.head)
	if dir < 0 {
		next = e.doc.prevPos(e.head)
	}
	if extend {
		e.setSelection(e.anchor, next, true)
	} else {
		e.setSelection(next, next, true)
	}
}

func (e *tokenEditor) moveWord(dir int, extend bool) {
	if !extend && e.anchor != e.head {
		at := e.to()
		if dir < 0 {
			at = e.from()
		}
		e.setSelection(at, at, true)
		return
	}
	next := e.doc.nextWord(e.cx, e.head)
	if dir < 0 {
		next = e.doc.prevWord(e.cx, e.head)
	}
	if extend {
		e.setSelection(e.anchor, next, true)
	} else {
		e.setSelection(next, next, true)
	}
}

func (e *tokenEditor) docEnd(dir int, extend bool) {
	target := 0
	if dir > 0 {
		target = e.doc.len()
	}
	if extend {
		e.setSelection(e.anchor, target, true)
	} else {
		e.setSelection(target, target, true)
	}
}

func (e *tokenEditor) lineEndPos(dir int) int {
	box, ok := e.textRef.TextCaretBox(e.caretTextOffset(), false)
	if !ok {
		if dir < 0 {
			return 0
		}
		return e.doc.len()
	}
	bounds, hasBounds := e.textRef.Bounds()
	x := core.Points(-1)
	if dir > 0 {
		if hasBounds {
			x = bounds.Size.Width + 1
		} else {
			x = 1e6
		}
	}
	off, _, ok := e.textRef.TextCaretAt(core.Point{X: x, Y: box.Origin.Y + box.Size.Height/2})
	if !ok {
		if dir < 0 {
			return 0
		}
		return e.doc.len()
	}
	return min(off, e.doc.len())
}

func (e *tokenEditor) paragraphEndPos(dir int) int {
	s := e.doc.suggestString()
	total := e.doc.len()
	pos := e.head
	if dir < 0 {
		b := core.UTF16Offset(s, pos)
		if i := strings.LastIndexByte(s[:b], '\n'); i >= 0 {
			return core.UTF16Len(s[:i+1])
		}
		return 0
	}
	b := core.UTF16Offset(s, pos)
	if i := strings.IndexByte(s[b:], '\n'); i >= 0 {
		return pos + core.UTF16Len(s[b:b+i])
	}
	return total
}

func (e *tokenEditor) moveLineEnd(dir int, extend bool) {
	target := e.lineEndPos(dir)
	if extend {
		e.setSelection(e.anchor, target, true)
	} else {
		e.setSelection(target, target, true)
	}
}

func (e *tokenEditor) moveParagraphEnd(dir int, extend bool) {
	target := e.paragraphEndPos(dir)
	if extend {
		e.setSelection(e.anchor, target, true)
	} else {
		e.setSelection(target, target, true)
	}
}

func (e *tokenEditor) moveLine(dir int, extend bool) {
	if !extend && e.anchor != e.head {
		at := e.to()
		if dir < 0 {
			at = e.from()
		}
		e.setSelection(at, at, true)
		return
	}
	box, ok := e.textRef.TextCaretBox(e.caretTextOffset(), false)
	if !ok {
		e.docEnd(dir, extend)
		return
	}
	if !e.hasGoal {
		e.goalX, e.hasGoal = box.Origin.X, true
	}
	y := box.Origin.Y - 1
	if dir > 0 {
		y = box.Origin.Y + box.Size.Height + 1
	}
	off, _, ok := e.textRef.TextCaretAt(core.Point{X: e.goalX, Y: y})
	if !ok {
		e.docEnd(dir, extend)
		return
	}
	pos := min(off, e.doc.len())
	if pos == e.head {
		e.docEnd(dir, extend)
		return
	}
	goal := e.goalX
	if extend {
		e.setSelection(e.anchor, pos, false)
	} else {
		e.setSelection(pos, pos, false)
	}
	e.goalX, e.hasGoal = goal, true
}

func (e *tokenEditor) movePage(dir int, extend bool) {
	box, ok := e.textRef.TextCaretBox(e.caretTextOffset(), false)
	if !ok {
		e.docEnd(dir, extend)
		return
	}
	vh := e.viewport.GetUntracked().Height
	if vh <= 0 {
		vh = chatEditorLine * 4
	}
	y := box.Origin.Y + core.Points(dir)*vh
	off, _, ok := e.textRef.TextCaretAt(core.Point{X: box.Origin.X, Y: y})
	if !ok {
		e.docEnd(dir, extend)
		return
	}
	pos := min(off, e.doc.len())
	if extend {
		e.setSelection(e.anchor, pos, true)
	} else {
		e.setSelection(pos, pos, true)
	}
}

// caretTextOffset returns the UTF-16 offset of the caret in the rendered
// core.Text (after any active IME composition text).
func (e *tokenEditor) caretTextOffset() int {
	if comp := e.composing.GetUntracked(); comp != "" {
		return e.from() + core.UTF16Len(comp)
	}
	return e.head
}

// caretGeometry returns the caret's box relative to the content container and
// in surface coordinates.
func (e *tokenEditor) caretGeometry() (local, page core.Bounds, ok bool) {
	textBounds, haveText := e.textRef.Bounds()
	contentBounds, haveContent := e.contentRef.Bounds()
	if !haveText || !haveContent {
		return core.Bounds{}, core.Bounds{}, false
	}
	off := e.caretTextOffset()
	box, haveBox := e.textRef.TextCaretBox(off, false)
	if !haveBox {
		box = core.Bounds{Size: core.Size{Width: 1.5, Height: chatEditorLine}}
	}
	if box.Size.Height <= 0 {
		box.Size.Height = chatEditorLine
	}
	dx := textBounds.Origin.X - contentBounds.Origin.X
	dy := textBounds.Origin.Y - contentBounds.Origin.Y
	local = core.Bounds{
		Origin: core.Point{X: dx + box.Origin.X, Y: dy + box.Origin.Y},
		Size:   core.Size{Width: 1.5, Height: box.Size.Height},
	}
	page = core.Bounds{
		Origin: core.Point{X: textBounds.Origin.X + box.Origin.X, Y: textBounds.Origin.Y + box.Origin.Y},
		Size:   core.Size{Width: 1.5, Height: box.Size.Height},
	}
	return local, page, true
}

func (e *tokenEditor) updateCaretAndReveal(focused bool) {
	local, page, ok := e.caretGeometry()
	if !ok {
		return
	}
	if e.cfg.suggest != nil {
		e.cfg.suggest.SetAnchor(page)
	}
	if focused {
		if !e.hasLastCaret || local != e.lastCaret || page != e.lastPageCaret {
			e.lastCaret, e.lastPageCaret, e.hasLastCaret = local, page, true
			if e.cfg.onCaretMove != nil {
				e.cfg.onCaretMove(core.CaretEvent{Bounds: local, PageBounds: page})
			}
		}
		vh := e.viewport.GetUntracked().Height
		if vh > 0 {
			sy := e.scrollY.GetUntracked()
			top := local.Origin.Y
			bottom := local.Origin.Y + local.Size.Height
			switch {
			case top < sy:
				e.scrollRef.ScrollTo(core.Point{Y: max(0, top)}, false)
			case bottom > sy+vh:
				e.scrollRef.ScrollTo(core.Point{Y: max(0, bottom-vh)}, false)
			}
		}
	}
}

func (e *tokenEditor) sinkChanged(text string) {
	e.sink.Set(text)
	if e.composing.GetUntracked() == "" {
		e.flushSink(false)
	}
}

// flushSink diffs what the hidden Input sink holds against e.typed and applies
// only that text delta to the token document. Because e.typed is reset at every
// chip insert, navigation, click, blur or external sync, backspaces inside the
// sink can never eat across an adjacent chip.
func (e *tokenEditor) flushSink(composed bool) {
	if e.flushing {
		return
	}
	e.flushing = true
	defer func() { e.flushing = false }()

	text, held := e.sink.GetUntracked(), e.typed
	common := 0
	for common < len(held) && common < len(text) && held[common] == text[common] {
		common++
	}
	for common > 0 && common < len(held) && !utf8.RuneStart(held[common]) {
		common--
	}
	delUTF16 := core.UTF16Len(held[common:])
	added := text[common:]
	if delUTF16 == 0 && added == "" {
		e.typed = text
		return
	}

	from, to := e.from(), e.to()
	// Clamp backward deletion to the contiguous plain-text suffix immediately
	// before the caret so autocorrection or IME revision never consumes a chip.
	if delUTF16 > 0 && from == to {
		delStart := from
		rem := delUTF16
		for rem > 0 && delStart > 0 {
			prev := e.doc.prevPos(delStart)
			if _, isTok := e.doc.tokenAt(prev); isTok {
				break
			}
			rem -= delStart - prev
			delStart = prev
		}
		from = delStart
	}

	kind := editInsert
	if composed || (delUTF16 > 0 && added != "") || strings.ContainsRune(added, '\n') || (from < to && e.rangeHasToken(from, to)) {
		kind = editDistinct
	} else if delUTF16 > 0 && added == "" {
		kind = editDelete
	}
	if added != "" {
		e.applyEdit(from, to, kind, TextRun(added))
	} else if from < to {
		e.applyEdit(from, to, kind)
	}
	cur := e.sink.GetUntracked()
	e.typed = cur
	if len(cur) > 256 && e.composing.GetUntracked() == "" {
		e.typed = ""
		e.sink.Set("")
	}
}

func (e *tokenEditor) clearSink() {
	if e.composing.GetUntracked() == "" && (e.sink.GetUntracked() != "" || e.typed != "") {
		e.typed = ""
		e.sink.Set("")
	}
}

func (e *tokenEditor) setComposing(text string) {
	e.composing.Set(text)
	if e.cfg.suggest != nil {
		e.cfg.suggest.SetComposing(text != "")
	}
	e.rev.Update(func(n int) int { return n + 1 })
}

func (e *tokenEditor) pasted(p core.PasteEvent) {
	if e.cfg.onPaste != nil {
		e.cfg.onPaste(p)
	}
	if e.cfg.pasteBehavior == core.PasteReport {
		return
	}
	if len(p.Files) > 0 || len(p.URIs) > 0 {
		return
	}
	if p.Text != "" {
		e.clearSink()
		e.insertText(p.Text, editDistinct)
	}
}

func (e *tokenEditor) editAction(action core.EditAction) {
	switch action {
	case core.EditCopy:
		e.copySelection()
	case core.EditCut:
		e.cutSelection()
	case core.EditSelectAll:
		e.selectAll()
	}
}

func (e *tokenEditor) textCommand(cmd string) {
	if e.composing.GetUntracked() != "" {
		return
	}
	e.clearSink()
	listed := e.cfg.listed != nil && e.cfg.listed()
	switch cmd {
	case "moveForward:", "moveRight:":
		e.moveChar(1, false)
	case "moveBackward:", "moveLeft:":
		e.moveChar(-1, false)
	case "moveForwardAndModifySelection:", "moveRightAndModifySelection:":
		e.moveChar(1, true)
	case "moveBackwardAndModifySelection:", "moveLeftAndModifySelection:":
		e.moveChar(-1, true)
	case "moveDown:":
		if !listed {
			e.moveLine(1, false)
		}
	case "moveUp:":
		if !listed {
			e.moveLine(-1, false)
		}
	case "moveDownAndModifySelection:":
		e.moveLine(1, true)
	case "moveUpAndModifySelection:":
		e.moveLine(-1, true)
	case "moveWordForward:", "moveWordRight:":
		e.moveWord(1, false)
	case "moveWordBackward:", "moveWordLeft:":
		e.moveWord(-1, false)
	case "moveWordForwardAndModifySelection:", "moveWordRightAndModifySelection:":
		e.moveWord(1, true)
	case "moveWordBackwardAndModifySelection:", "moveWordLeftAndModifySelection:":
		e.moveWord(-1, true)
	case "moveToBeginningOfParagraph:":
		e.moveParagraphEnd(-1, false)
	case "moveToEndOfParagraph:":
		e.moveParagraphEnd(1, false)
	case "moveToBeginningOfParagraphAndModifySelection:":
		e.moveParagraphEnd(-1, true)
	case "moveToEndOfParagraphAndModifySelection:":
		e.moveParagraphEnd(1, true)
	case "moveToBeginningOfLine:", "moveToLeftEndOfLine:":
		e.moveLineEnd(-1, false)
	case "moveToEndOfLine:", "moveToRightEndOfLine:":
		e.moveLineEnd(1, false)
	case "moveToBeginningOfLineAndModifySelection:", "moveToLeftEndOfLineAndModifySelection:":
		e.moveLineEnd(-1, true)
	case "moveToEndOfLineAndModifySelection:", "moveToRightEndOfLineAndModifySelection:":
		e.moveLineEnd(1, true)
	case "moveToBeginningOfDocument:":
		e.docEnd(-1, false)
	case "moveToEndOfDocument:":
		e.docEnd(1, false)
	case "moveToBeginningOfDocumentAndModifySelection:":
		e.docEnd(-1, true)
	case "moveToEndOfDocumentAndModifySelection:":
		e.docEnd(1, true)
	case "pageUp:", "scrollPageUp:":
		if !listed {
			e.movePage(-1, false)
		}
	case "pageDown:", "scrollPageDown:":
		if !listed {
			e.movePage(1, false)
		}
	case "pageUpAndModifySelection:":
		e.movePage(-1, true)
	case "pageDownAndModifySelection:":
		e.movePage(1, true)
	case "selectAll:":
		e.selectAll()
	case "deleteBackward:", "deleteBackwardByDecomposingPreviousCharacter:":
		e.deleteBackward()
	case "deleteForward:":
		e.deleteForward()
	case "deleteWordBackward:":
		e.deleteWord(-1)
	case "deleteWordForward:":
		e.deleteWord(1)
	case "deleteToBeginningOfLine:":
		e.deleteToLineEnd(-1)
	case "deleteToEndOfLine:":
		e.deleteToLineEnd(1)
	case "deleteToBeginningOfParagraph:":
		e.deleteToParagraphEnd(-1)
	case "deleteToEndOfParagraph:":
		e.deleteToParagraphEnd(1)
	case "insertNewlineIgnoringFieldEditor:", "insertLineBreak:":
		e.insertText("\n", editDistinct)
	}
}

func (e *tokenEditor) posAtContentPoint(pt core.Point) int {
	textBounds, haveText := e.textRef.Bounds()
	contentBounds, haveContent := e.contentRef.Bounds()
	if !haveText || !haveContent {
		return e.doc.len()
	}
	local := core.Point{
		X: pt.X - (textBounds.Origin.X - contentBounds.Origin.X),
		Y: pt.Y - (textBounds.Origin.Y - contentBounds.Origin.Y),
	}
	off, _, ok := e.textRef.TextCaretAt(local)
	if !ok {
		return e.doc.len()
	}
	return min(off, e.doc.len())
}

func (e *tokenEditor) pressDown(pt core.Point, clicks int, mods core.Modifiers) {
	e.clearSink()
	e.sinkRef.Focus()
	pos := e.posAtContentPoint(pt)
	switch {
	case mods.Shift:
		e.dragging, e.dragUnit, e.dragAnchor = true, 1, e.anchor
		e.setSelection(e.anchor, pos, true)
	case clicks >= 3:
		total := e.doc.len()
		e.dragging, e.dragUnit, e.dragFrom, e.dragTo = true, 3, 0, total
		e.setSelection(0, total, true)
	case clicks == 2:
		from, to := e.doc.wordRange(e.cx, pos)
		e.dragging, e.dragUnit, e.dragFrom, e.dragTo = true, 2, from, to
		e.setSelection(from, to, true)
	default:
		e.dragging, e.dragUnit, e.dragAnchor = true, 1, pos
		e.setSelection(pos, pos, true)
	}
}

func (e *tokenEditor) dragMove(pt core.Point) {
	if !e.dragging {
		return
	}
	pos := e.posAtContentPoint(pt)
	switch e.dragUnit {
	case 3:
		e.setSelection(0, e.doc.len(), true)
	case 2:
		from, to := e.doc.wordRange(e.cx, pos)
		if from < e.dragFrom {
			e.setSelection(e.dragTo, from, true)
		} else if to > e.dragTo {
			e.setSelection(e.dragFrom, to, true)
		} else {
			e.setSelection(e.dragFrom, e.dragTo, true)
		}
	default:
		e.setSelection(e.dragAnchor, pos, true)
	}
}

func (e *tokenEditor) dragEnd() {
	e.dragging = false
}

func (e *tokenEditor) spans() []core.Span {
	e.rev.Get()
	comp := e.composing.Get()
	if len(e.doc.runs) == 0 && comp == "" {
		return []core.Span{{Content: "\u200b"}}
	}
	from, to := e.from(), e.to()
	var out []core.Span
	compSpan := core.Span{Content: comp, Style: core.Style{TextDecoration: core.TextDecorationUnderline}}
	emitRun := func(r docRun) {
		if r.token != nil {
			out = append(out, core.Span{
				Content:    r.token.Label,
				Attachment: tokenChipNode{ed: e, seq: r.seq, token: *r.token},
			})
		} else if r.text != "" {
			out = append(out, core.Span{Content: r.text})
		}
	}

	if comp == "" {
		for _, r := range e.doc.runs {
			emitRun(r)
		}
	} else {
		at := 0
		emittedComp := false
		for _, r := range e.doc.runs {
			if r.token != nil {
				if !emittedComp && from == at {
					out = append(out, compSpan)
					emittedComp = true
				}
				if at+1 <= from || at >= to {
					emitRun(r)
				}
				at++
				continue
			}
			n := core.UTF16Len(r.text)
			end := at + n
			if end <= from {
				emitRun(r)
			} else if at >= to {
				if !emittedComp {
					out = append(out, compSpan)
					emittedComp = true
				}
				emitRun(r)
			} else {
				if from > at {
					b := core.UTF16Offset(r.text, from-at)
					out = append(out, core.Span{Content: r.text[:b]})
				}
				if !emittedComp {
					out = append(out, compSpan)
					emittedComp = true
				}
				if to < end {
					b := core.UTF16Offset(r.text, to-at)
					out = append(out, core.Span{Content: r.text[b:]})
				}
			}
			at = end
		}
		if !emittedComp {
			out = append(out, compSpan)
		}
	}

	if len(out) == 0 {
		return []core.Span{{Content: "\u200b"}}
	}
	if last := out[len(out)-1]; last.Attachment == nil && strings.HasSuffix(last.Content, "\n") {
		out = append(out, core.Span{Content: "\u200b"})
	}
	return out
}

// tokenChipNode is a comparable inline attachment node for a single token
// occurrence so core.Text preserves its mounted view across surrounding edits.
type tokenChipNode struct {
	ed    *tokenEditor
	seq   int
	token Token
}

func (w tokenChipNode) Render(cx *core.Scope) core.Node {
	e := w.ed
	colors := tonesOf(cx)
	selected := func() bool {
		e.selRev.Get()
		pos := e.doc.posOfSeq(w.seq)
		return pos >= 0 && e.from() <= pos && pos+1 <= e.to()
	}
	selectSelf := func(core.PressEvent) {
		e.clearSink()
		e.sinkRef.Focus()
		if pos := e.doc.posOfSeq(w.seq); pos >= 0 {
			e.setSelection(pos, pos+1, true)
		}
	}
	var face core.Node
	if e.cfg.renderToken != nil {
		face = core.Dynamic(func(cx *core.Scope) core.Node {
			return e.cfg.renderToken(cx, w.token, selected())
		})
	} else {
		var inner []core.Node
		if icon := tokenKindIcon(w.token.Kind); icon != nil {
			inner = append(inner, ui.Icon(icon, 11, colors.Accent))
		}
		label := ui.Text(w.token.Label, 12, ui.Medium, colors.Accent)
		label.MaxLines = 1
		inner = append(inner, label)
		face = core.View{
			ImportantForAccessibility: core.ImportantNoHideDescendants,
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          4,
				Height:       core.Pt(18),
				Padding:      core.Symmetric(0, 6),
				CornerRadius: 5,
				BorderWidth:  1,
			},
			StyleFunc: func() core.Style {
				if selected() {
					return core.Style{
						Background:  ui.Alpha(colors.Accent(), 0.24),
						BorderColor: colors.Accent(),
					}
				}
				return core.Style{
					Background:  ui.Alpha(colors.Accent(), 0.12),
					BorderColor: ui.Alpha(colors.Accent(), 0.28),
				}
			},
			Children: inner,
		}
	}
	return core.View{
		Accessible: true,
		Label:      w.token.AccessibleLabel(),
		NoFocus:    true,
		OnPress:    selectSelf,
		Style: core.Style{
			Padding:       core.Symmetric(0, 1),
			VerticalAlign: core.VerticalAlignMiddle,
		},
		Children: []core.Node{face},
	}
}

func tokenKindIcon(kind string) func() *core.SVG {
	switch strings.ToLower(kind) {
	case "file":
		return lucide.FileText
	case "agent":
		return lucide.Bot
	case "quote":
		return lucide.Quote
	case "mention":
		return lucide.AtSign
	}
	return nil
}

func (e *tokenEditor) sinkView() core.Node {
	clear := core.RGBA(0xffffff, 0)
	desktop := core.Untracked(e.cx, e.cx.Env().Desktop)
	in := core.Input{
		Ref:            e.sinkRef,
		TestID:         e.cfg.testID,
		Label:          e.cfg.label,
		AutoFocus:      e.cfg.autoFocus,
		Value:          e.sink.Get,
		HideCaret:      true,
		PasteBehavior:  core.PasteReport,
		SubmitBehavior: core.SubmitBehaviorSubmit,
		OnPaste:        e.pasted,
		OnEditAction:   e.editAction,
		OnTextCommand:  e.textCommand,
		OnChange:       e.sinkChanged,
		OnSubmit: func(string) {
			e.clearSink()
			if desktop {
				if e.cfg.onSend != nil {
					e.cfg.onSend()
				}
			} else {
				e.insertText("\n", editDistinct)
			}
		},
		OnKeyPress: func(key string) {
			if key == "Backspace" && e.sink.GetUntracked() == "" {
				e.deleteBackward()
			}
		},
		OnCompositionChange: func(c core.Composition) {
			if c.Composing {
				e.setComposing(c.Text)
				return
			}
			e.setComposing("")
			e.flushSink(true)
		},
		OnFocus: func() {
			e.focused.Set(true)
			if e.cfg.suggest != nil {
				e.cfg.suggest.SetFocused(true)
			}
			if e.cfg.onFocus != nil {
				e.cfg.onFocus()
			}
		},
		OnBlur: func() {
			e.focused.Set(false)
			e.clearSink()
			if e.cfg.suggest != nil {
				e.cfg.suggest.SetFocused(false)
			}
			if e.cfg.onBlur != nil {
				e.cfg.onBlur()
			}
		},
		StyleFunc: func() core.Style {
			e.rev.Get()
			e.selRev.Get()
			e.geo.Get()
			local, _, ok := e.caretGeometry()
			x, y, h := core.Points(0), core.Points(0), chatEditorLine
			if ok {
				x = local.Origin.X
				y = max(local.Origin.Y-e.scrollY.Get(), 0)
				h = max(local.Size.Height, 1)
			}
			return core.Style{
				Position:       core.Absolute,
				Left:           core.Pt(x),
				Top:            core.Pt(y),
				Width:          core.Pt(1),
				Height:         core.Pt(h),
				Color:          clear,
				Background:     clear,
				SelectionColor: clear,
				Padding:        core.Edges{},
				BorderWidth:    0,
			}
		},
	}
	if e.cfg.suggest != nil {
		in.Role = core.RoleCombobox
		in.Expanded = e.cfg.listed
	}
	return in
}

func (e *tokenEditor) keys(cx *core.Scope) {
	apple := core.Untracked(cx, cx.Env().AppleKeys)
	desktop := core.Untracked(cx, cx.Env().Desktop)
	bind := func(key string, repeat bool, fn func()) {
		cx.OnKeyWith(key, core.KeyOptions{When: core.KeyAlways, Repeat: repeat}, func() {
			e.clearSink()
			fn()
		})
	}
	word := "ctrl"
	if apple {
		word = "alt"
	}
	bind("left", true, func() { e.moveChar(-1, false) })
	bind("right", true, func() { e.moveChar(1, false) })
	bind("shift+left", true, func() { e.moveChar(-1, true) })
	bind("shift+right", true, func() { e.moveChar(1, true) })
	bind(word+"+left", true, func() { e.moveWord(-1, false) })
	bind(word+"+right", true, func() { e.moveWord(1, false) })
	bind(word+"+shift+left", true, func() { e.moveWord(-1, true) })
	bind(word+"+shift+right", true, func() { e.moveWord(1, true) })
	bind("up", true, func() { e.moveLine(-1, false) })
	bind("down", true, func() { e.moveLine(1, false) })
	bind("shift+up", true, func() { e.moveLine(-1, true) })
	bind("shift+down", true, func() { e.moveLine(1, true) })
	bind("home", false, func() { e.moveLineEnd(-1, false) })
	bind("end", false, func() { e.moveLineEnd(1, false) })
	bind("shift+home", false, func() { e.moveLineEnd(-1, true) })
	bind("shift+end", false, func() { e.moveLineEnd(1, true) })
	if apple {
		bind("mod+left", false, func() { e.moveLineEnd(-1, false) })
		bind("mod+right", false, func() { e.moveLineEnd(1, false) })
		bind("mod+shift+left", false, func() { e.moveLineEnd(-1, true) })
		bind("mod+shift+right", false, func() { e.moveLineEnd(1, true) })
	}
	bind("mod+up", false, func() { e.docEnd(-1, false) })
	bind("mod+down", false, func() { e.docEnd(1, false) })
	bind("mod+shift+up", false, func() { e.docEnd(-1, true) })
	bind("mod+shift+down", false, func() { e.docEnd(1, true) })
	bind("pageup", true, func() { e.movePage(-1, false) })
	bind("pagedown", true, func() { e.movePage(1, false) })
	bind("shift+pageup", true, func() { e.movePage(-1, true) })
	bind("shift+pagedown", true, func() { e.movePage(1, true) })
	bind("mod+a", false, e.selectAll)
	cx.OnKeyWith("mod+c", core.KeyOptions{When: core.KeyAlways}, func() { e.copySelection() })
	cx.OnKeyWith("mod+x", core.KeyOptions{When: core.KeyAlways}, e.cutSelection)
	bind("mod+z", true, e.doUndo)
	bind("mod+shift+z", true, e.doRedo)
	if !apple {
		bind("mod+y", true, e.doRedo)
	}
	bind("backspace", true, e.deleteBackward)
	bind("shift+backspace", true, e.deleteBackward)
	bind("delete", true, e.deleteForward)
	bind(word+"+backspace", true, func() { e.deleteWord(-1) })
	bind(word+"+delete", true, func() { e.deleteWord(1) })
	if apple {
		bind("mod+backspace", true, func() { e.deleteToLineEnd(-1) })
	}
	if desktop {
		bind("enter", false, func() {
			if e.cfg.onSend != nil {
				e.cfg.onSend()
			}
		})
	} else {
		bind("enter", false, func() { e.insertText("\n", editDistinct) })
	}
	bind("shift+enter", false, func() { e.insertText("\n", editDistinct) })
	bind("alt+enter", false, func() { e.insertText("\n", editDistinct) })
}

func (e *tokenEditor) selectionRects() []core.Bounds {
	from, to := e.from(), e.to()
	if from >= to || e.composing.GetUntracked() != "" {
		return nil
	}
	textBounds, haveText := e.textRef.Bounds()
	contentBounds, haveContent := e.contentRef.Bounds()
	if !haveText || !haveContent {
		return nil
	}
	dx := textBounds.Origin.X - contentBounds.Origin.X
	dy := textBounds.Origin.Y - contentBounds.Origin.Y
	boxes := e.textRef.TextRangeBoxes(from, to)
	out := make([]core.Bounds, len(boxes))
	for i, b := range boxes {
		out[i] = core.Bounds{
			Origin: core.Point{X: dx + b.Origin.X, Y: dy + b.Origin.Y},
			Size:   b.Size,
		}
	}
	return out
}

func (e *tokenEditor) view(height *core.Signal[core.Points]) core.Node {
	colors := tonesOf(e.cx)
	placeholder := func() string {
		if e.cfg.placeholderFunc != nil {
			return e.cfg.placeholderFunc()
		}
		return e.cfg.placeholder
	}
	selHighlight := func() core.Color {
		c := e.cx.Palette().Selection
		if _, _, _, a := c.Components(); a >= 1 {
			return c.Faded(0.3)
		}
		return c
	}
	selRects := core.NewMemoFunc(e.cx, func() []core.Bounds {
		e.rev.Get()
		e.selRev.Get()
		e.geo.Get()
		return e.selectionRects()
	}, slices.Equal[[]core.Bounds])

	selectionLayer := core.Each(func() []int {
		out := make([]int, len(selRects.Get()))
		for i := range out {
			out[i] = i
		}
		return out
	}, func(i int) int { return i }, func(_ *core.Scope, i func() int, _ func() int) core.Node {
		return core.View{
			PointerEvents: core.PointerEventsNone,
			StyleFunc: func() core.Style {
				var r core.Bounds
				if all := selRects.Get(); i() < len(all) {
					r = all[i()]
				}
				return core.Style{
					Position:     core.Absolute,
					Left:         core.Pt(r.Origin.X),
					Top:          core.Pt(r.Origin.Y),
					Width:        core.Pt(r.Size.Width),
					Height:       core.Pt(r.Size.Height),
					CornerRadius: 2,
					Background:   selHighlight(),
				}
			},
		}
	})

	caret := core.Show{
		When: func() bool {
			e.selRev.Get()
			return e.focused.Get() && e.anchor == e.head
		},
		Then: func(*core.Scope) core.Node {
			return core.View{
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					e.rev.Get()
					e.selRev.Get()
					e.geo.Get()
					local, _, ok := e.caretGeometry()
					if !ok {
						local = core.Bounds{Origin: core.Point{X: 14, Y: 2}, Size: core.Size{Width: 1.5, Height: chatEditorLine}}
					}
					return core.Style{
						Position:   core.Absolute,
						Left:       core.Pt(local.Origin.X),
						Top:        core.Pt(local.Origin.Y),
						Width:      core.Pt(1.5),
						Height:     core.Pt(local.Size.Height),
						Background: colors.Accent(),
					}
				},
			}
		},
	}

	placeholderView := core.Show{
		When: func() bool {
			e.rev.Get()
			return len(e.doc.runs) == 0 && e.composing.Get() == "" && placeholder() != ""
		},
		Then: func(*core.Scope) core.Node {
			return core.Text{
				ContentFunc:   placeholder,
				PointerEvents: core.PointerEventsNone,
				Style: core.Style{
					Position:   core.Absolute,
					Left:       core.Pt(14),
					Top:        core.Pt(2),
					Right:      core.Pt(14),
					FontSize:   13.5,
					LineHeight: chatEditorLine,
				},
				StyleFunc: ui.Colored(colors.Faint),
			}
		},
	}

	textNode := core.Text{
		Ref:           e.textRef,
		SpansFunc:     e.spans,
		PointerEvents: core.PointerEventsBoxNone,
		Style: core.Style{
			FontSize:   13.5,
			LineHeight: chatEditorLine,
			MinHeight:  core.Pt(chatEditorLine),
		},
		StyleFunc: ui.Colored(colors.Text),
		OnLayout: func(b core.Bounds) {
			e.geo.Update(func(n int) int { return n + 1 })
			h := min(10*chatEditorLine, max(chatEditorLine, b.Size.Height))
			height.Set(h)
			if e.cfg.onHeightChange != nil {
				e.cfg.onHeightChange(h)
			}
		},
		OnTextLayout: func([]core.TextLine) {
			e.geo.Update(func(n int) int { return n + 1 })
		},
	}

	desktop := core.Untracked(e.cx, e.cx.Env().Desktop)
	content := core.View{
		Ref:     e.contentRef,
		NoFocus: true,
		Style: core.Style{
			Position: core.Relative,
			Padding:  core.Edges{Top: 2, Right: 14, Left: 14},
			Cursor:   core.CursorText,
		},
		StyleFunc: func() core.Style {
			return core.Style{MinHeight: core.Pt(max(40, e.viewport.Get().Height))}
		},
		OnLayout: func(core.Bounds) {
			e.geo.Update(func(n int) int { return n + 1 })
		},
		Children: []core.Node{selectionLayer, textNode, placeholderView, caret},
	}
	if desktop {
		content.OnPressDown = func(ev core.PressEvent) {
			e.pressDown(ev.Position, ev.Clicks, ev.Modifiers)
		}
		content.Responder = &core.Responder{
			Claims:      []core.TouchClaim{{OnMove: true}},
			OnMove:      func(ev core.ResponderEvent) { e.dragMove(ev.Position) },
			OnRelease:   func(core.ResponderEvent) { e.dragEnd() },
			OnTerminate: func(core.ResponderEvent) { e.dragEnd() },
		}
	} else {
		content.OnPress = func(ev core.PressEvent) {
			e.pressDown(ev.Position, ev.Clicks, ev.Modifiers)
			e.dragEnd()
		}
	}

	return core.View{
		Style: core.Style{Position: core.Relative, MinHeight: core.Pt(40), Overflow: core.Hidden},
		StyleFunc: func() core.Style {
			return core.Style{Height: core.Pt(height.Get() + 2)}
		},
		Children: []core.Node{
			e.sinkView(),
			core.Scroll{
				Ref:      e.scrollRef,
				Behavior: core.ScrollBehavior{KeyboardShouldPersistTaps: core.KeyboardTapsAlways},
				Style: core.Style{
					Position: core.Absolute,
					Left:     core.Pt(0),
					Top:      core.Pt(0),
					Right:    core.Pt(0),
					Bottom:   core.Pt(0),
				},
				OnScroll: func(ev core.ScrollEvent) { e.scrollY.Set(ev.Offset.Y) },
				OnLayout: func(b core.Bounds) { e.viewport.Set(b.Size) },
				Children: []core.Node{content},
			},
			core.Show{
				When: func() bool { return e.focused.Get() && e.composing.Get() == "" },
				Then: func(cx *core.Scope) core.Node {
					e.keys(cx)
					return core.Group{}
				},
			},
		},
	}
}
