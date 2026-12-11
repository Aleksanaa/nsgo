package watchos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

func decodeInputOp(t *testing.T, buf []byte) (hostID uint32, placeholder string, masked, disabled bool, value string) {
	t.Helper()
	at := 0
	if op := readTestU8(t, buf, &at); op != opInput {
		t.Fatalf("op = %d, want opInput (%d)", op, opInput)
	}
	hostID = readTestU32(t, buf, &at)
	placeholder = readTestStr(t, buf, &at)
	masked = readTestU8(t, buf, &at) != 0
	disabled = readTestU8(t, buf, &at) != 0
	value = readTestStr(t, buf, &at)
	if at != len(buf) {
		t.Fatalf("consumed %d of %d bytes", at, len(buf))
	}
	return hostID, placeholder, masked, disabled, value
}

func TestWatchInputMaxLengthClipsAndResyncsHost(t *testing.T) {
	var events []driver.Event
	dispatch := func(ev driver.Event) { events = append(events, ev) }

	st := &field.State{
		ID:       7,
		Events:   driver.EventMask(1<<driver.EventChangeText | 1<<driver.EventSubmitEditing),
		Config:   driver.InputConfig{Placeholder: "Note", MaxLength: 10},
		Dispatch: dispatch,
	}
	st.Value("hello", 0)
	value := "hello"

	// Over-long textChanged clips to 10 UTF-16 units, emits EventChangeText, and
	// writes opInput so the host TextField binding is reset from the rejected text.
	var w writer
	changed := applyWatchText(&w, 99, textChanged, st, &value, "hello world again", dispatch)
	if !changed {
		t.Fatal("over-long edit did not mark field changed")
	}
	if value != "hello worl" {
		t.Fatalf("kept value = %q, want %q", value, "hello worl")
	}
	if len(events) != 1 || events[0].Kind != driver.EventChangeText || events[0].Text != "hello worl" {
		t.Fatalf("events = %+v, want one EventChangeText(%q)", events, "hello worl")
	}
	gotID, gotPH, gotMask, gotDis, gotVal := decodeInputOp(t, w.buf)
	if gotID != 99 || gotPH != "Note" || gotMask || gotDis || gotVal != "hello worl" {
		t.Fatalf("opInput = (id=%d, ph=%q, masked=%v, disabled=%v, val=%q), want (99, Note, false, false, hello worl)",
			gotID, gotPH, gotMask, gotDis, gotVal)
	}

	// Host echo of the resynced value must neither emit another event nor write another opInput.
	w.buf = nil
	events = nil
	if applyWatchText(&w, 99, textChanged, st, &value, "hello worl", dispatch) {
		t.Fatal("echo of clipped value unexpectedly reported changed")
	}
	if len(events) != 0 {
		t.Fatalf("echo emitted events: %+v", events)
	}
	if len(w.buf) != 0 {
		t.Fatalf("echo wrote %d bytes of opInput, want 0", len(w.buf))
	}

	// Another over-long edit when already at MaxLength keeps value unchanged, emits no
	// duplicate EventChangeText, and STILL writes opInput to clear the host's rejected text.
	if applyWatchText(&w, 99, textChanged, st, &value, "hello worl!", dispatch) {
		t.Fatal("edit at MaxLength unexpectedly changed value")
	}
	if value != "hello worl" {
		t.Fatalf("kept value = %q, want %q", value, "hello worl")
	}
	if len(events) != 0 {
		t.Fatalf("unchanged clipped edit emitted events: %+v", events)
	}
	_, _, _, _, gotVal = decodeInputOp(t, w.buf)
	if gotVal != "hello worl" {
		t.Fatalf("resync opInput value = %q, want %q", gotVal, "hello worl")
	}
}

func TestWatchInputMaxLengthUTF16BoundaryAndSubmit(t *testing.T) {
	var events []driver.Event
	dispatch := func(ev driver.Event) { events = append(events, ev) }

	st := &field.State{
		ID:       12,
		Events:   driver.EventMask(1<<driver.EventChangeText | 1<<driver.EventSubmitEditing),
		Config:   driver.InputConfig{MaxLength: 5},
		Dispatch: dispatch,
	}
	value := ""

	// "ab😀cd": a(1) + b(1) + 😀(2) + c(1) = 5 UTF-16 units; "d" is clipped cleanly.
	var w writer
	applyWatchText(&w, 50, textChanged, st, &value, "ab😀cd", dispatch)
	if value != "ab😀c" {
		t.Fatalf("value = %q, want %q", value, "ab😀c")
	}
	_, _, _, _, gotVal := decodeInputOp(t, w.buf)
	if gotVal != "ab😀c" {
		t.Fatalf("opInput value = %q, want %q", gotVal, "ab😀c")
	}

	// MaxLength = 3 with "ab😀": 😀 takes 2 UTF-16 units so it does not fit in remaining 1 unit;
	// must clip on the rune boundary to "ab" rather than splitting the surrogate pair.
	st.Config.MaxLength = 3
	value = ""
	st.Value("", st.Count)
	events = nil
	w.buf = nil
	applyWatchText(&w, 50, textSubmitted, st, &value, "ab😀", dispatch)
	if value != "ab" {
		t.Fatalf("value = %q, want %q", value, "ab")
	}
	_, _, _, _, gotVal = decodeInputOp(t, w.buf)
	if gotVal != "ab" {
		t.Fatalf("submit resync opInput value = %q, want %q", gotVal, "ab")
	}
	if len(events) != 2 || events[0].Kind != driver.EventChangeText || events[0].Text != "ab" ||
		events[1].Kind != driver.EventSubmitEditing || events[1].Text != "ab" {
		t.Fatalf("submit events = %+v, want ChangeText(ab) then SubmitEditing(ab)", events)
	}
}

func TestWatchInputMiddleInsertAndSingleLineResync(t *testing.T) {
	// Inserting in the middle when already at MaxLength keeps the existing suffix intact.
	cfg := driver.InputConfig{MaxLength: 10}
	if got := clipWatchInput("hello worl", cfg, "heXllo worl"); got != "hello worl" {
		t.Fatalf("middle insert at MaxLength = %q, want %q", got, "hello worl")
	}
	if got := clipWatchInput("hello", cfg, "he12345678llo"); got != "he12345llo" {
		t.Fatalf("middle insert with 5 units room = %q, want %q", got, "he12345llo")
	}

	// Single-line field normalizes line breaks and resyncs the host even when MaxLength is 0.
	var events []driver.Event
	dispatch := func(ev driver.Event) { events = append(events, ev) }
	st := &field.State{ID: 3, Events: driver.EventMask(1 << driver.EventChangeText), Dispatch: dispatch}
	value := ""
	var w writer
	applyWatchText(&w, 15, textChanged, st, &value, "a\nb", dispatch)
	if value != "a b" {
		t.Fatalf("single-line value = %q, want %q", value, "a b")
	}
	_, _, _, _, gotVal := decodeInputOp(t, w.buf)
	if gotVal != "a b" {
		t.Fatalf("single-line resync opInput = %q, want %q", gotVal, "a b")
	}
	if len(events) != 1 || events[0].Text != "a b" {
		t.Fatalf("events = %+v, want one ChangeText(a b)", events)
	}
}
