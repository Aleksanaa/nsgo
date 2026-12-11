//go:build js && wasm

package widget

import (
	"encoding/json"
	"syscall/js"
	"testing"
	"time"
)

// TestPublishCurrentEntry checks that a HarmonyOS card gets the text of the entry whose date passed last, not of the first entry given.
func TestPublishCurrentEntry(t *testing.T) {
	var sent []string
	update := js.FuncOf(func(_ js.Value, args []js.Value) any {
		sent = append(sent, args[0].String())
		return nil
	})
	defer update.Release()
	bridge := js.Global().Get("Object").New()
	bridge.Set("updatewidget", update)
	js.Global().Set("nsgoHarmony", bridge)
	defer js.Global().Delete("nsgoHarmony")

	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	err := publish("score", []Entry{
		{Date: now.Add(time.Hour), View: Text{Content: "Kickoff"}},
		{Date: now.Add(-time.Hour), View: Text{Content: "Old"}},
		{View: Text{Content: "Live: 1-0"}},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 {
		t.Fatalf("updatewidget called %d times, want 1", len(sent))
	}
	var data map[string]string
	if err := json.Unmarshal([]byte(sent[0]), &data); err != nil {
		t.Fatal(err)
	}
	if data["kind"] != "score" || data["title"] != "Live: 1-0" {
		t.Fatalf("published %v, want score / Live: 1-0", data)
	}
}
