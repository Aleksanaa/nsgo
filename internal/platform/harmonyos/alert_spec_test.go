package harmonyos

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMarshalAlertEmptyActionsNeverNull(t *testing.T) {
	for _, tc := range []struct {
		name      string
		alert     driver.AlertConfig
		lang      string
		wantLabel string
	}{
		{
			name:      "nil actions in English",
			alert:     driver.AlertConfig{ID: 1, Title: "Saved"},
			lang:      "en",
			wantLabel: "OK",
		},
		{
			name:      "empty slice actions in Chinese",
			alert:     driver.AlertConfig{ID: 2, Title: "Saved", Actions: []driver.AlertAction{}},
			lang:      "zh-Hans",
			wantLabel: "好",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := marshalAlert(&tc.alert, tc.lang)
			if err != nil {
				t.Fatalf("marshalAlert: %v", err)
			}
			if strings.Contains(string(raw), `"a":null`) {
				t.Fatalf("JSON contains \"a\":null: %s", raw)
			}
			var got alertSpec
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if len(got.Actions) != 1 || got.Actions[0].Label != tc.wantLabel || !got.Cancel {
				t.Fatalf("decoded = %+v, want 1 action %q and Cancel=true (raw=%s)", got, tc.wantLabel, raw)
			}
		})
	}

	// Explicit actions remain untouched.
	raw, err := marshalAlert(&driver.AlertConfig{
		ID:      3,
		Title:   "Delete?",
		Actions: []driver.AlertAction{{Label: "Keep", Role: driver.AlertCancel}, {Label: "Delete", Role: driver.AlertDestructive}},
	}, "zh-Hans")
	if err != nil {
		t.Fatalf("marshalAlert explicit: %v", err)
	}
	var got alertSpec
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal explicit: %v", err)
	}
	if len(got.Actions) != 2 || got.Actions[0].Label != "Keep" || got.Actions[1].Role != uint8(driver.AlertDestructive) || got.Cancel {
		t.Fatalf("explicit decoded = %+v", got)
	}
}
