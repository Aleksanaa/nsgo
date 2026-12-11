package harmonyos

import (
	"encoding/json"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type alertActionSpec struct {
	Label string `json:"l"`
	Role  uint8  `json:"r"`
}

type alertSpec struct {
	ID      uint32            `json:"id"`
	Title   string            `json:"t"`
	Message string            `json:"m"`
	Sheet   bool              `json:"s"`
	Cancel  bool              `json:"c"`
	Actions []alertActionSpec `json:"a"`
}

// marshalAlert encodes a native alert for the HarmonyOS ArkTS host.
// Actions is always initialized as a non-nil slice so the JSON never carries
// "a":null; when Actions is empty (for example from a direct driver.AlertConfig
// bypassing core.ShowAlert), it supplies a localized dismissal action in lang
// and marks the alert cancelable.
func marshalAlert(a *driver.AlertConfig, lang string) ([]byte, error) {
	actions := a.Actions
	cancel := a.Cancelable
	if len(actions) == 0 {
		actions = []driver.AlertAction{{Label: locales.In(lang).Ok(), Role: driver.AlertDefault}}
		cancel = true
	}
	out := alertSpec{
		ID:      a.ID,
		Title:   a.Title,
		Message: a.Message,
		Sheet:   a.Sheet,
		Cancel:  cancel,
		Actions: make([]alertActionSpec, 0, len(actions)),
	}
	for _, act := range actions {
		out.Actions = append(out.Actions, alertActionSpec{Label: act.Label, Role: uint8(act.Role)})
	}
	return json.Marshal(out)
}
