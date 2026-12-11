package watchos

import (
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func readTestU8(t *testing.T, buf []byte, at *int) byte {
	t.Helper()
	if *at >= len(buf) {
		t.Fatalf("truncated u8 at %d (len %d)", *at, len(buf))
	}
	v := buf[*at]
	*at++
	return v
}

func readTestU32(t *testing.T, buf []byte, at *int) uint32 {
	t.Helper()
	if *at+4 > len(buf) {
		t.Fatalf("truncated u32 at %d (len %d)", *at, len(buf))
	}
	v := binary.LittleEndian.Uint32(buf[*at : *at+4])
	*at += 4
	return v
}

func readTestStr(t *testing.T, buf []byte, at *int) string {
	t.Helper()
	n := int(readTestU32(t, buf, at))
	if n > len(buf)-*at {
		t.Fatalf("truncated string len %d at %d (len %d)", n, *at, len(buf))
	}
	s := string(buf[*at : *at+n])
	*at += n
	return s
}

func TestWatchInputWireFormat(t *testing.T) {
	var w writer
	w.input(42, "Enter PIN", true, false, "1234-日本語")
	w.crown(crownModeDetent)

	at := 0
	if op := readTestU8(t, w.buf, &at); op != opInput {
		t.Fatalf("op = %d, want opInput (%d)", op, opInput)
	}
	if id := readTestU32(t, w.buf, &at); id != 42 {
		t.Fatalf("id = %d, want 42", id)
	}
	if placeholder := readTestStr(t, w.buf, &at); placeholder != "Enter PIN" {
		t.Fatalf("placeholder = %q, want %q", placeholder, "Enter PIN")
	}
	if masked := readTestU8(t, w.buf, &at); masked != 1 {
		t.Fatalf("masked = %d, want 1", masked)
	}
	if disabled := readTestU8(t, w.buf, &at); disabled != 0 {
		t.Fatalf("disabled = %d, want 0", disabled)
	}
	if value := readTestStr(t, w.buf, &at); value != "1234-日本語" {
		t.Fatalf("value = %q, want %q", value, "1234-日本語")
	}
	if op := readTestU8(t, w.buf, &at); op != opCrown {
		t.Fatalf("trailing op = %d, want opCrown (%d)", op, opCrown)
	}
	if mode := readTestU8(t, w.buf, &at); mode != crownModeDetent {
		t.Fatalf("trailing crown mode = %d, want %d", mode, crownModeDetent)
	}
	if at != len(w.buf) {
		t.Fatalf("consumed %d bytes of %d", at, len(w.buf))
	}
}

func TestWatchAlertWireFormatAndLargeActionCount(t *testing.T) {
	roles := []driver.AlertRole{driver.AlertDefault, driver.AlertCancel, driver.AlertDestructive}
	wantRoles := []byte{0, 1, 2}

	for _, count := range []int{0, 3, 255, 256, 300} {
		t.Run(fmt.Sprintf("%d_actions", count), func(t *testing.T) {
			actions := make([]driver.AlertAction, count)
			for i := range actions {
				actions[i] = driver.AlertAction{
					Label: fmt.Sprintf("Action %d", i),
					Role:  roles[i%len(roles)],
				}
			}
			cfg := &driver.AlertConfig{
				ID:      77,
				Title:   "Confirm",
				Message: "Choose an action",
				Actions: actions,
			}

			var w writer
			w.alert(cfg)
			w.crown(crownModeContinuous)

			at := 0
			if op := readTestU8(t, w.buf, &at); op != opAlert {
				t.Fatalf("op = %d, want opAlert (%d)", op, opAlert)
			}
			if id := readTestU32(t, w.buf, &at); id != 77 {
				t.Fatalf("id = %d, want 77", id)
			}
			if title := readTestStr(t, w.buf, &at); title != "Confirm" {
				t.Fatalf("title = %q, want %q", title, "Confirm")
			}
			if msg := readTestStr(t, w.buf, &at); msg != "Choose an action" {
				t.Fatalf("message = %q, want %q", msg, "Choose an action")
			}
			gotCount := int(readTestU32(t, w.buf, &at))
			if gotCount != count {
				t.Fatalf("declared action count = %d, want %d", gotCount, count)
			}
			for i := range gotCount {
				label := readTestStr(t, w.buf, &at)
				role := readTestU8(t, w.buf, &at)
				if want := fmt.Sprintf("Action %d", i); label != want {
					t.Fatalf("action[%d].label = %q, want %q", i, label, want)
				}
				if want := wantRoles[i%len(wantRoles)]; role != want {
					t.Fatalf("action[%d].role = %d, want %d", i, role, want)
				}
			}
			// Trailing op must align with zero stream desync.
			if op := readTestU8(t, w.buf, &at); op != opCrown {
				t.Fatalf("trailing op = %d, want opCrown (%d)", op, opCrown)
			}
			if mode := readTestU8(t, w.buf, &at); mode != crownModeContinuous {
				t.Fatalf("trailing crown mode = %d, want %d", mode, crownModeContinuous)
			}
			if at != len(w.buf) {
				t.Fatalf("consumed %d bytes of %d", at, len(w.buf))
			}
		})
	}
}
