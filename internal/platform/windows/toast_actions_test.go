//go:build windows

package windows

import (
	"encoding/xml"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A toast's actions are background buttons whose arguments carry the action and the toast's ID, a reply action's with a text input of its own.
func TestToastXMLActions(t *testing.T) {
	launch := toastLaunch("tool:1")
	var toast struct {
		ButtonStyle string `xml:"useButtonStyle,attr"`
		Inputs      []struct {
			ID          string `xml:"id,attr"`
			Type        string `xml:"type,attr"`
			Placeholder string `xml:"placeHolderContent,attr"`
		} `xml:"actions>input"`
		Actions []struct {
			Content    string `xml:"content,attr"`
			Arguments  string `xml:"arguments,attr"`
			Activation string `xml:"activationType,attr"`
			Input      string `xml:"hint-inputId,attr"`
			Style      string `xml:"hint-buttonStyle,attr"`
		} `xml:"actions>action"`
	}
	n := driver.Notification{ID: "tool:1", Title: "Run <rm>?", Actions: []driver.NotificationAction{
		{ID: "allow", Title: "Allow & run"},
		{ID: "deny", Title: "Deny", Destructive: true},
		{ID: "reply", Title: "Reply", Reply: true, ReplyPlaceholder: "Say \"why\""},
		{ID: "4", Title: "4"}, {ID: "5", Title: "5"}, {ID: "6", Title: "6"},
	}}
	if err := xml.Unmarshal([]byte(toastXML(n, launch, false)), &toast); err != nil {
		t.Fatal(err)
	}
	if toast.ButtonStyle != "true" || len(toast.Actions) != toastMaxActions || len(toast.Inputs) != 1 {
		t.Fatalf("toast %+v", toast)
	}
	if in := toast.Inputs[0]; in.ID != toastReplyInput("reply") || in.Type != "text" || in.Placeholder != `Say "why"` {
		t.Errorf("input %+v", in)
	}
	for i, a := range toast.Actions[:3] {
		id, action, _ := parseToastActivationArgs(a.Arguments)
		if id != "tool:1" || action != n.Actions[i].ID || a.Content != n.Actions[i].Title || a.Activation != "background" {
			t.Errorf("action %d %+v parses as (%q, %q)", i, a, id, action)
		}
	}
	if toast.Actions[1].Style != "Critical" || toast.Actions[0].Style != "" || toast.Actions[2].Input != toastReplyInput("reply") {
		t.Errorf("actions %+v", toast.Actions)
	}
	ev := toastActivationEvent("tool:1", "reply", func(key string) string {
		if key == toastReplyInput("reply") {
			return "because"
		}
		return ""
	})
	if r, ok := ev.Data.(*driver.NotificationResponse); !ok || ev.Text != "tool:1" || r.ActionID != "reply" || r.Text != "because" {
		t.Errorf("event %+v", ev)
	}
	if ev := toastActivationEvent("tool:1", "", nil); ev.Data != nil || ev.Text != "tool:1" {
		t.Errorf("a press's event %+v", ev)
	}
}
