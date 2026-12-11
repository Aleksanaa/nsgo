package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestShowAlertEmptyActionsSuppliesLocalizedDismissAndAnswersNegOne(t *testing.T) {
	prev := alertDismissLabelLookup.Load()
	t.Cleanup(func() {
		if prev == nil {
			SetAlertDismissLabelLookup(nil)
		} else {
			SetAlertDismissLabelLookup(*prev)
		}
	})
	SetAlertDismissLabelLookup(func(lang string) string {
		if lang == "zh-Hans" {
			return "好"
		}
		return "OK"
	})

	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	h.tree.SetEnvironment(Environment{Locale: "zh-Hans"})
	h.commit()

	// Empty actions receives a localized dismissal action, sets Cancelable, and
	// maps pressing that synthetic button (index 0) back to -1.
	gotPress := 99
	cx.ShowAlert(AlertConfig{Title: "Saved"}, func(i int) { gotPress = i })
	it := command(h.commit(), driver.ItemAlert)
	if it == nil || it.Alert() == nil {
		t.Fatal("ShowAlert emitted no ItemAlert")
	}
	a := it.Alert()
	if len(a.Actions) != 1 || a.Actions[0].Label != "好" || a.Actions[0].Role != AlertDefault || !a.Cancelable {
		t.Fatalf("empty-actions alert = %+v, want 1 localized dismissal action and Cancelable=true", a)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAlert, Count: a.ID, Index: 0})
	if gotPress != -1 {
		t.Fatalf("pressing synthetic dismissal button called done(%d), want -1", gotPress)
	}

	// Changing locale updates the dismissal button label; dismissing (-1) also calls done(-1).
	cx.SetLocale("en")
	h.commit()
	gotDismiss := 99
	cx.ShowAlert(AlertConfig{Title: "Saved"}, func(i int) { gotDismiss = i })
	it = command(h.commit(), driver.ItemAlert)
	if it == nil || it.Alert() == nil {
		t.Fatal("second ShowAlert emitted no ItemAlert")
	}
	a = it.Alert()
	if len(a.Actions) != 1 || a.Actions[0].Label != "OK" || !a.Cancelable {
		t.Fatalf("en empty-actions alert = %+v, want OK and Cancelable=true", a)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAlert, Count: a.ID, Index: -1})
	if gotDismiss != -1 {
		t.Fatalf("dismissing empty-actions alert called done(%d), want -1", gotDismiss)
	}

	// Explicit actions are kept unchanged and report their chosen index.
	gotExplicit := 99
	cx.ShowAlert(AlertConfig{
		Title:   "Delete?",
		Actions: []AlertAction{{Label: "Cancel", Role: AlertCancel}, {Label: "Delete", Role: AlertDestructive}},
	}, func(i int) { gotExplicit = i })
	it = command(h.commit(), driver.ItemAlert)
	if it == nil || it.Alert() == nil {
		t.Fatal("explicit ShowAlert emitted no ItemAlert")
	}
	a = it.Alert()
	if len(a.Actions) != 2 || a.Actions[0].Label != "Cancel" || a.Actions[1].Label != "Delete" || a.Cancelable {
		t.Fatalf("explicit alert mutated: %+v", a)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventAlert, Count: a.ID, Index: 1})
	if gotExplicit != 1 {
		t.Fatalf("explicit action 1 called done(%d), want 1", gotExplicit)
	}
}

func TestShowAlertEmptyActionsWithoutLookupUsesBuiltInLabels(t *testing.T) {
	prev := alertDismissLabelLookup.Load()
	t.Cleanup(func() {
		if prev != nil {
			SetAlertDismissLabelLookup(*prev)
		}
	})
	SetAlertDismissLabelLookup(nil)

	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	for _, tc := range []struct{ locale, want string }{{"zh-CN", "好"}, {"zh-TW", "OK"}, {"ja", "OK"}, {"en", "OK"}} {
		h.tree.SetEnvironment(Environment{Locale: tc.locale})
		h.commit()
		cx.ShowAlert(AlertConfig{Title: "Saved"}, func(int) {})
		it := command(h.commit(), driver.ItemAlert)
		if it == nil || it.Alert() == nil {
			t.Fatalf("%s: ShowAlert emitted no ItemAlert", tc.locale)
		}
		if a := it.Alert(); len(a.Actions) != 1 || a.Actions[0].Label != tc.want {
			t.Fatalf("%s: empty-actions alert = %+v, want %q", tc.locale, a, tc.want)
		}
	}
}
