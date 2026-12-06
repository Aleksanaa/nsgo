package miniprogram

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// keyboardCalls records what a fieldKeyboard asks of the host.
type keyboardCalls struct{ log []string }

func (k *keyboardCalls) call(method string, opts map[string]any) {
	if opts == nil {
		k.log = append(k.log, method)
		return
	}
	keys := make([]string, 0, len(opts))
	for key := range opts {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	parts := make([]string, len(keys))
	for i, key := range keys {
		parts[i] = fmt.Sprintf("%s=%v", key, opts[key])
	}
	k.log = append(k.log, method+"("+strings.Join(parts, " ")+")")
}

// fieldEventSet are the events a text field reports.
const fieldEventSet = 1<<driver.EventFocus | 1<<driver.EventBlur | 1<<driver.EventChangeText | 1<<driver.EventSubmitEditing

// fields mounts text fields 4 and 5 in mounted's view 2, configured as cfg4 and cfg5.
func fields(cfg4, cfg5 *driver.InputConfig) (*mounter, *fakeHost, *fieldKeyboard, *keyboardCalls) {
	m, h := mounted()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindInput},
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 4, Parent: 2},
		{Kind: driver.ItemInsert, ID: 5, Parent: 2},
		frame(4, 0, 0, 100, 30), frame(5, 0, 40, 100, 30),
		{Kind: driver.ItemInput, ID: 4, Payload: cfg4},
		{Kind: driver.ItemInput, ID: 5, Payload: cfg5},
		{Kind: driver.ItemEvents, ID: 4, Events: fieldEventSet},
		{Kind: driver.ItemEvents, ID: 5, Events: fieldEventSet},
	}})
	calls := &keyboardCalls{}
	k := &fieldKeyboard{m: m, call: calls.call}
	h.events = nil
	return m, h, k, calls
}

// fieldEvents lists events' kinds and texts, by view.
func fieldEvents(evs []driver.Event) string {
	var out []string
	for _, ev := range evs {
		out = append(out, fmt.Sprintf("%d:%s:%s", ev.ID, ev.Kind.String(), ev.Text))
	}
	return strings.Join(out, " ")
}

func TestKeyboardEditsSubmitsAndBlursAField(t *testing.T) {
	m, h, k, calls := fields(&driver.InputConfig{MaxLength: 8, ReturnKey: driver.ReturnKeySend, KeyboardType: driver.KeyboardNumber},
		&driver.InputConfig{})
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInputValue, ID: 4, Value: "12"}}})
	k.tap(m.view(4))
	if want := "showKeyboard(confirmHold=false confirmType=send defaultValue=12 keyboardType=number maxLength=8 multiple=false)"; !slices.Equal(calls.log, []string{want}) {
		t.Fatalf("calls = %v, want %s", calls.log, want)
	}
	k.event("kbinput", "123")
	k.event("kbconfirm", "1234")
	k.event("kbcomplete", "stale")
	want := "4:EventFocus: 4:EventChangeText:123 4:EventChangeText:1234 4:EventSubmitEditing:1234 4:EventBlur:"
	if got := fieldEvents(h.events); got != want {
		t.Fatalf("events = %s\nwant     %s", got, want)
	}
	if m.focused != nil || k.field != nil || m.view(4).value != "1234" {
		t.Fatalf("after the keyboard closed: focused %v, field %v, value %q", m.focused, k.field, m.view(4).value)
	}
	// The keyboard closed: what it sends now goes nowhere.
	k.event("kbinput", "x")
	if len(h.events) != 5 {
		t.Fatalf("an event after the keyboard closed: %s", fieldEvents(h.events))
	}
}

func TestKeyboardMovesBetweenFieldsAndFollowsTheApp(t *testing.T) {
	m, h, k, calls := fields(&driver.InputConfig{}, &driver.InputConfig{Multiline: true, SubmitBehavior: driver.SubmitBehaviorSubmit})
	k.tap(m.view(4))
	k.tap(m.view(5))
	if got := fieldEvents(h.events); got != "4:EventFocus: 4:EventBlur: 5:EventFocus:" {
		t.Fatalf("events = %s", got)
	}
	if calls.log[1] != "showKeyboard(confirmHold=true confirmType=done defaultValue= keyboardType=text maxLength=65536 multiple=true)" {
		t.Fatalf("second keyboard = %s", calls.log[1])
	}
	// The app sets the text: the keyboard shows it; the same text again is not sent.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInputValue, ID: 5, Value: "hello"}}})
	k.sync()
	k.sync()
	k.event("kbinput", "hello!")
	k.sync()
	if got := calls.log[2:]; !slices.Equal(got, []string{"updateKeyboard(value=hello)"}) {
		t.Fatalf("calls = %v", got)
	}
	// The app blurs the field: the keyboard closes.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemBlur, ID: 5}}})
	k.m.focusChanged = k.focusChanged
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: 5}, {Kind: driver.ItemBlur, ID: 5}}})
	if got := calls.log[len(calls.log)-2:]; got[1] != "hideKeyboard" || !strings.HasPrefix(got[0], "showKeyboard(") {
		t.Fatalf("focus and blur from the app = %v", got)
	}
	// The field goes away with the keyboard open on it.
	k.tap(m.view(4))
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemRemove, ID: 4, Parent: 2}, {Kind: driver.ItemDelete, ID: 4}}})
	k.sync()
	if calls.log[len(calls.log)-1] != "hideKeyboard" || k.field != nil {
		t.Fatalf("calls = %v", calls.log)
	}
}

func TestKeyboardMultilineConfirmClosesWithoutSubmitting(t *testing.T) {
	m, h, k, _ := fields(&driver.InputConfig{Multiline: true}, &driver.InputConfig{})
	k.tap(m.view(4))
	k.event("kbconfirm", "a\nb")
	if got := fieldEvents(h.events); got != "4:EventFocus: 4:EventChangeText:a\nb" {
		t.Fatalf("events = %q", got)
	}
}

func TestKeyboardSkipsFieldsTheUserCannotEditAndDismisses(t *testing.T) {
	m, h, k, calls := fields(&driver.InputConfig{Readonly: true}, &driver.InputConfig{})
	k.tap(m.view(4))
	if len(calls.log) != 0 {
		t.Fatalf("a readonly field opened the keyboard: %v", calls.log)
	}
	k.tap(m.view(5))
	k.dismiss()
	if got := fieldEvents(h.events); got != "4:EventFocus: 4:EventBlur: 5:EventFocus: 5:EventBlur:" {
		t.Fatalf("events = %s", got)
	}
	if calls.log[len(calls.log)-1] != "hideKeyboard" || m.focused != nil {
		t.Fatalf("calls = %v, focused %v", calls.log, m.focused)
	}
}

// The app moves the focus from one field to another in one batch: the keyboard closed on the first answers with a kbcomplete that comes back after the keyboard opened on the second, and it leaves the second focused, with the keyboard's input going to it.
func TestKeyboardCompleteOfAHiddenKeyboardKeepsTheNextField(t *testing.T) {
	m, h, k, calls := fields(&driver.InputConfig{}, &driver.InputConfig{})
	m.focusChanged = k.focusChanged
	k.tap(m.view(4))
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemBlur, ID: 4}, {Kind: driver.ItemFocus, ID: 5}}})
	k.event("kbcomplete", "")
	k.event("kbinput", "x")
	if got := strings.Join(calls.log, ","); !strings.HasPrefix(got, "showKeyboard(") || !strings.Contains(got, ",hideKeyboard,showKeyboard(") {
		t.Fatalf("calls = %s", got)
	}
	if m.focused != m.view(5) || k.field != m.view(5) || m.view(5).value != "x" {
		t.Fatalf("focused %v, keyboard on %v, value %q; events %s", m.focused, k.field, m.view(5).value, fieldEvents(h.events))
	}
	// The second field's own keyboard closing still blurs it.
	k.event("kbcomplete", "x")
	if m.focused != nil || k.field != nil {
		t.Fatalf("after its keyboard closed: focused %v, field %v", m.focused, k.field)
	}
}

// A field removed under the keyboard, or the keyboard dismissed, followed by a focus in the same batch: the closed keyboard's kbcomplete does not blur the field focused after it.
func TestKeyboardCompleteAfterRemoveOrDismissKeepsTheNextField(t *testing.T) {
	m, _, k, _ := fields(&driver.InputConfig{}, &driver.InputConfig{})
	m.focusChanged = k.focusChanged
	k.tap(m.view(4))
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemRemove, ID: 4, Parent: 2}, {Kind: driver.ItemDelete, ID: 4}}})
	k.sync()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: 5}}})
	k.event("kbcomplete", "")
	if m.focused != m.view(5) || k.field != m.view(5) {
		t.Fatalf("after the removed field's keyboard closed: focused %v, field %v", m.focused, k.field)
	}
	k.dismiss()
	k.tap(m.view(5))
	k.event("kbcomplete", "")
	if m.focused != m.view(5) || k.field != m.view(5) {
		t.Fatalf("after the dismissed keyboard closed: focused %v, field %v", m.focused, k.field)
	}
	// Dismissing with no keyboard open expects no kbcomplete: the next keyboard's closing blurs its field.
	k.event("kbcomplete", "")
	k.dismiss()
	k.tap(m.view(5))
	k.event("kbcomplete", "")
	if m.focused != nil || k.field != nil {
		t.Fatalf("a keyboard the user closed: focused %v, field %v", m.focused, k.field)
	}
}

// A host that never answers hideKeyboard with kbcomplete: once the user types on the next keyboard, its closing blurs its field.
func TestKeyboardInputForgetsUnansweredHides(t *testing.T) {
	m, _, k, _ := fields(&driver.InputConfig{}, &driver.InputConfig{})
	m.focusChanged = k.focusChanged
	k.tap(m.view(4))
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemBlur, ID: 4}, {Kind: driver.ItemFocus, ID: 5}}})
	k.event("kbinput", "y")
	k.event("kbcomplete", "y")
	if m.focused != nil || k.field != nil || m.view(5).value != "y" {
		t.Fatalf("focused %v, field %v, value %q", m.focused, k.field, m.view(5).value)
	}
}
