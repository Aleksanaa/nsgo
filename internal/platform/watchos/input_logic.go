package watchos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

// clipWatchInput normalizes raw text reported by Host.swift for a field holding
// current: single-line fields convert line breaks to spaces, and MaxLength
// clips the inserted span to the remaining UTF-16 room on a character boundary
// matching driver.LimitEdit on the other platforms.
func clipWatchInput(current string, cfg driver.InputConfig, raw string) string {
	text := raw
	if !cfg.Multiline {
		text = field.SingleLine(text)
	}
	if cfg.MaxLength <= 0 || text == current {
		return text
	}
	start, end, insert := field.Replaced(current, text)
	kept, _ := driver.LimitEdit(current, end-start, insert, cfg.MaxLength)
	return current[:driver.UTF16Offset(current, start)] + kept + current[driver.UTF16Offset(current, end):]
}

// applyWatchText applies one textChanged or textSubmitted report from
// Host.swift for host node hostID holding *value and st. It clips raw to
// MaxLength, reports EventChangeText when *value changes, writes opInput to w
// whenever the kept text differs from raw so Host.swift resets its TextField
// binding, and reports EventSubmitEditing on textSubmitted. It returns whether
// *value changed and requires relayout.
func applyWatchText(w *writer, hostID driver.NodeID, kind uint8, st *field.State, value *string, raw string, report func(driver.Event)) (changed bool) {
	text := clipWatchInput(*value, st.Config, raw)
	if text != *value {
		*value = text
		st.Edited(text)
		changed = true
	}
	if *value != raw && w != nil {
		c := &st.Config
		w.input(hostID, c.Placeholder, c.Masked, c.Disabled || c.Readonly, *value)
	}
	if kind == textSubmitted && report != nil {
		report(driver.Event{Kind: driver.EventSubmitEditing, Text: *value})
	}
	return changed
}
