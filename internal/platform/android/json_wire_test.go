package android

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAndroidWireJSONHelpers(t *testing.T) {
	// Notification actions
	actions := []driver.NotificationAction{
		{ID: "reply", Title: "Reply \"now\"\n", Reply: true, ReplyPlaceholder: "Type here"},
		{ID: "del", Title: "Delete", Destructive: true},
	}
	gotActions := notificationActionsJSON(actions)
	var parsedActions []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Destructive bool   `json:"destructive,omitempty"`
		Reply       bool   `json:"reply,omitempty"`
		Placeholder string `json:"placeholder,omitempty"`
	}
	if err := json.Unmarshal([]byte(gotActions), &parsedActions); err != nil {
		t.Fatalf("notificationActionsJSON invalid JSON %q: %v", gotActions, err)
	}
	if len(parsedActions) != 2 || parsedActions[0].ID != "reply" || !parsedActions[0].Reply || parsedActions[0].Placeholder != "Type here" || !parsedActions[1].Destructive {
		t.Fatalf("parsedActions = %+v", parsedActions)
	}

	// Notification press
	act, txt, ok := parseNotificationPressJSON(`{"action":"reply","text":"hi \u4e16\u754c"}`)
	if !ok || act != "reply" || txt != "hi 世界" {
		t.Fatalf("parseNotificationPressJSON = (%q, %q, %v)", act, txt, ok)
	}

	// Shared items
	items, ok := parseSharedItemsJSON(`[{"Text":"hello","Path":"/tmp/a","Name":"a.txt","MIME":"text/plain"}]`)
	wantItems := []driver.SharedItem{{Text: "hello", Path: "/tmp/a", Name: "a.txt", MIME: "text/plain"}}
	if !ok || !reflect.DeepEqual(items, wantItems) {
		t.Fatalf("parseSharedItemsJSON = (%+v, %v), want %+v", items, ok, wantItems)
	}

	// Unavailable reply
	rep := unavailableReplyJSON("result", []byte(`{"id":42,"op":"signIn"}`))
	if string(rep) != `{"type":"result","id":42,"error":"unavailable"}` {
		t.Fatalf("unavailableReplyJSON = %q", rep)
	}

	// Download command round-trip against encoding/json
	cmd := driver.DownloadCommand{
		Op: "start", ID: "dl-1", URL: "https://example.com/a.bin", Path: "/data/a.bin",
		Headers: map[string]string{"Authorization": "Bearer x"},
	}
	var gotCmd driver.DownloadCommand
	if err := json.Unmarshal(marshalDownloadCommandJSON(cmd), &gotCmd); err != nil || !reflect.DeepEqual(gotCmd, cmd) {
		t.Fatalf("marshalDownloadCommandJSON round-trip = (%+v, %v), want %+v", gotCmd, err, cmd)
	}

	// Download progress
	prog, ok := unmarshalDownloadProgressJSON([]byte(`{"ID":"dl-1","Path":"/data/a.bin","State":"running","Loaded":1234,"Total":5678,"Error":""}`))
	wantProg := driver.DownloadProgress{ID: "dl-1", Path: "/data/a.bin", State: "running", Loaded: 1234, Total: 5678}
	if !ok || prog != wantProg {
		t.Fatalf("unmarshalDownloadProgressJSON = (%+v, %v), want %+v", prog, ok, wantProg)
	}
}
