//go:build js && wasm

package widget

import (
	"encoding/json"
	"strings"
	"syscall/js"
	"time"
)

// publish hands the timeline's current entry to the HarmonyOS ArkTS host. A home-screen card runs in its own process with no Web view, so the widget package reaches the host's bridge directly, as it reaches WidgetKit on Apple platforms: the host writes the data for the card's provider and asks the system to refresh its forms. The card's page shows what the app wrote last, until it writes again, so it shows the entry current at now, chosen as the other platforms choose it, and never advances to a later one. The host has one card for every kind and does not know nsgo.yaml's, so the kind is not checked here.
func publish(kind string, entries []Entry, now time.Time) error {
	bridge := js.Global().Get("nsgoHarmony")
	if !bridge.Truthy() {
		return ErrUnsupported
	}
	text := ""
	if e, ok := currentEntry(entries, now); ok && e.View != nil {
		text = textOf(e.View.node())
	}
	data, err := json.Marshal(map[string]string{"kind": kind, "title": text})
	if err != nil {
		return err
	}
	bridge.Call("updatewidget", string(data))
	return nil
}

func available() bool {
	return js.Global().Get("nsgoHarmony").Truthy()
}

// textOf collects the text a widget's view shows, which the 2x2 card
// draws as its title.
func textOf(n *node) string {
	if n == nil {
		return ""
	}
	var parts []string
	if n.Text != "" {
		parts = append(parts, n.Text)
	}
	for _, c := range n.Children {
		parts = append(parts, textOf(c))
	}
	return strings.Join(parts, " ")
}
