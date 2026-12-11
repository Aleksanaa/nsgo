package watchos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWatchAlertsNoActionsAndMultipleAlerts(t *testing.T) {
	var (
		alerts watchAlerts
		w      writer
		events []driver.Event
	)
	dispatch := func(ev driver.Event) { events = append(events, ev) }

	// Alert 1 has no actions (nil slice); alert 2 arrives while alert 1 is still pending.
	alerts.show(&w, &driver.AlertConfig{ID: 1, Title: "Saved"})
	alerts.show(&w, &driver.AlertConfig{
		ID:      2,
		Title:   "Delete?",
		Actions: []driver.AlertAction{{Label: "Cancel", Role: driver.AlertCancel}, {Label: "Delete", Role: driver.AlertDestructive}},
	})

	if acts, ok := alerts.actions(1); !ok || len(acts) != 0 {
		t.Fatalf("alert 1 pending = (%v, %v), want empty slice, true", acts, ok)
	}
	if acts, ok := alerts.actions(2); !ok || len(acts) != 2 {
		t.Fatalf("alert 2 pending = (%v, %v), want 2 actions, true", acts, ok)
	}

	// Answering alert 1 with -1 (default OK / dismissal) runs once and ignores duplicate answers.
	if !alerts.answer(1, -1, dispatch) {
		t.Fatal("answering alert 1 with -1 returned false")
	}
	if alerts.answer(1, -1, dispatch) {
		t.Fatal("duplicate answer for alert 1 returned true")
	}

	// Alert 2 remains pending and is answered independently with its button index.
	if !alerts.answer(2, 1, dispatch) {
		t.Fatal("answering alert 2 with 1 returned false")
	}
	if alerts.answer(2, -1, dispatch) {
		t.Fatal("duplicate answer for alert 2 returned true")
	}

	// Unknown ID is ignored.
	if alerts.answer(999, -1, dispatch) {
		t.Fatal("unknown alert ID returned true")
	}

	if len(events) != 2 {
		t.Fatalf("got %d events %+v, want 2", len(events), events)
	}
	if events[0].Kind != driver.EventAlert || events[0].Count != 1 || events[0].Index != -1 {
		t.Fatalf("events[0] = %+v, want alert 1 index -1", events[0])
	}
	if events[1].Kind != driver.EventAlert || events[1].Count != 2 || events[1].Index != 1 {
		t.Fatalf("events[1] = %+v, want alert 2 index 1", events[1])
	}
}
