//go:build js && wasm

package harmonyos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSensorsAnswerUnavailable feeds every sensor command through the mounter: no kit backs them here, so each answers at once rather than leaving a permission check or a stream waiting, and a stop needs no answer.
func TestSensorsAnswerUnavailable(t *testing.T) {
	var got []driver.Event
	m := &mounter{s: &surface{dispatchFn: func(ev driver.Event) { got = append(got, ev) }}, views: map[driver.NodeID]*view{}}
	commands := []driver.SensorCommand{
		driver.SensorReadPermission, driver.SensorRequestPermission, driver.SensorLocate,
		driver.SensorWatchLocation, driver.SensorWatchMotion, driver.SensorStop,
		driver.SensorWatchSteps, driver.SensorWatchActivity, driver.SensorWatchPressure,
		driver.SensorWatchGeofences, driver.SensorRequestPreciseLocation, driver.SensorWatchBackgroundMotion,
	}
	for i, c := range commands {
		got = nil
		id := uint32(10 + i)
		m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemSensor, Count: id,
			Payload: &driver.SensorRequest{Command: c, Kind: driver.SensorLocation, Generation: 7}})
		if c == driver.SensorStop {
			if len(got) != 0 {
				t.Errorf("stop dispatched %v, want nothing", got)
			}
			continue
		}
		if len(got) != 1 || got[0].Kind != driver.EventSensor || got[0].Count != id {
			t.Fatalf("command %d dispatched %v, want one EventSensor for %d", c, got, id)
		}
		r, _ := got[0].Data.(*driver.SensorReport)
		if r == nil || r.Generation != 7 || !r.End {
			t.Fatalf("command %d reported %+v, want the generation's end", c, r)
		}
		if c <= driver.SensorRequestPermission {
			if r.Grant == nil || r.Grant.Authorization != driver.SensorUnavailable || r.Error != "" {
				t.Errorf("permission command %d reported %+v, want an unavailable grant", c, r)
			}
		} else if r.Error != "unavailable" || r.Grant != nil {
			t.Errorf("command %d reported %+v, want unavailable", c, r)
		}
	}
}

// TestAuthSessionAnswersUnavailable feeds an auth session through the mounter: its start ends unavailable at once, and an open or a cancel of a session that never started needs no answer.
func TestAuthSessionAnswersUnavailable(t *testing.T) {
	var got []driver.Event
	m := &mounter{s: &surface{dispatchFn: func(ev driver.Event) { got = append(got, ev) }}, views: map[driver.NodeID]*view{}}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemAuthSession, Count: 3,
		Payload: &driver.AuthRequest{Command: driver.AuthStart, Scheme: "com.example.app", Path: "/callback"}})
	if len(got) != 1 || got[0].Kind != driver.EventAuthSession || got[0].Count != 3 {
		t.Fatalf("start dispatched %v, want one EventAuthSession for 3", got)
	}
	if a, _ := got[0].Data.(*driver.AuthEvent); a == nil || a.Phase != driver.AuthEnded || a.Error != driver.AuthUnavailable {
		t.Fatalf("start reported %+v, want it ended unavailable", got[0].Data)
	}
	got = nil
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemAuthSession, Count: 3,
		Payload: &driver.AuthRequest{Command: driver.AuthOpen, URL: "https://example.com/authorize"}})
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemAuthSession, Count: 3,
		Payload: &driver.AuthRequest{Command: driver.AuthCancel}})
	if len(got) != 0 {
		t.Errorf("open and cancel dispatched %v, want nothing", got)
	}
}
