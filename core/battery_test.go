package core

import (
	"fmt"
	"testing"
)

// What reads the battery through Env follows each report without a full round.
func TestBatteryReportsReachTheirReaders(t *testing.T) {
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		e := cx.Env()
		return View{Children: []Node{
			Text{TestID: "level", ContentFunc: func() string { return fmt.Sprint(e.Battery().Level) }},
			Text{TestID: "state", ContentFunc: func() string { return fmt.Sprint(e.Battery().State) }},
		}}
	})
	h.commit()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.42, State: BatteryCharging}})
	if h.tree.full {
		t.Fatal("a battery report forced a full resolve")
	}
	h.commit()
	for id, want := range map[string]string{"level": "0.42", "state": fmt.Sprint(BatteryCharging)} {
		if got := h.find(id).text.content; got != want {
			t.Errorf("%s shows %q, want %q", id, got, want)
		}
	}
}

// OnBatteryChange hears each change once and nothing from a report that keeps it.
func TestOnBatteryChangeHearsChangesOnce(t *testing.T) {
	var heard []Battery
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		cx.OnBatteryChange(func(b Battery) { heard = append(heard, b) })
		return View{}
	})
	h.commit()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.5, State: BatteryUnplugged}})
	h.commit()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.5, State: BatteryUnplugged}, Dark: true})
	h.commit()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.5, State: BatteryCharging}})
	h.commit()
	want := []Battery{{Level: 0.5, State: BatteryUnplugged}, {Level: 0.5, State: BatteryCharging}}
	if len(heard) != len(want) || heard[0] != want[0] || heard[1] != want[1] {
		t.Fatalf("heard %+v, want %+v", heard, want)
	}
}

// A target that reports no battery reads a zero Battery, whose state is BatteryUnknown.
func TestUnknownBatteryIsZero(t *testing.T) {
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		return Text{TestID: "battery", ContentFunc: func() string {
			b := cx.Env().Battery()
			return fmt.Sprintf("%v %v", b.Level, b.State)
		}}
	})
	h.commit()
	if got, want := h.find("battery").text.content, fmt.Sprintf("0 %v", BatteryUnknown); got != want {
		t.Fatalf("battery shows %q, want %q", got, want)
	}
}

// Disposing a child scope stops its OnBatteryChange handler from hearing later changes.
func TestOnBatteryChangeStopsWhenChildScopeDisposes(t *testing.T) {
	var heard []Battery
	var child *Scope
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		child = cx.Child()
		child.Run(func() {
			child.OnBatteryChange(func(b Battery) { heard = append(heard, b) })
		})
		return View{}
	})
	h.commit()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.6, State: BatteryUnplugged}})
	h.commit()
	child.Dispose()
	h.tree.SetEnvironment(Environment{Battery: Battery{Level: 0.8, State: BatteryCharging}})
	h.commit()
	want := []Battery{{Level: 0.6, State: BatteryUnplugged}}
	if len(heard) != len(want) || heard[0] != want[0] {
		t.Fatalf("heard %+v, want %+v", heard, want)
	}
}
