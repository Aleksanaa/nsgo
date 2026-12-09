//go:build linux && !android && !nsgoandroidhost

package gamepad

import (
	"math"
	"os"
	"testing"
	"unsafe"
)

func TestMotionFromEvdevRotatesAndScales(t *testing.T) {
	const resolution = 14247.0
	// One degree per second on raw X, Y and two on Z.
	m := motionFromEvdev(14247, -14247, 2*14247, resolution)
	if !m.Present {
		t.Fatal("motion is not present")
	}
	want := math.Pi / 180
	cases := []struct {
		name string
		got  float32
		want float64
	}{
		{"x right", m.GyroX, want},
		{"y up", m.GyroY, 2 * want},
		{"z toward the player", m.GyroZ, -want},
	}
	for _, tc := range cases {
		if math.Abs(float64(tc.got)-tc.want) > 1e-5 {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

func TestEvdevMotionParentName(t *testing.T) {
	if got := evdevMotionParentName("Nintendo Switch Pro Controller (IMU)"); got != "Nintendo Switch Pro Controller" {
		t.Errorf("parent = %q", got)
	}
	if got := evdevMotionParentName("Gamepad"); got != "Gamepad" {
		t.Errorf("parent = %q", got)
	}
}

func TestLinkMotionsByPhysAndName(t *testing.T) {
	l := &linuxSource{
		devices: map[string]*evdevDevice{
			"event1": {path: "event1", name: "Nintendo Switch Pro Controller", phys: "usb-1"},
			"event2": {path: "event2", name: "Other Pad", phys: "usb-2"},
		},
		motions: map[string]*evdevMotionDevice{
			"event3": {path: "event3", name: "Nintendo Switch Pro Controller (IMU)", phys: "usb-1", parent: "Nintendo Switch Pro Controller"},
		},
	}
	l.linkMotionsLocked()
	if l.devices["event1"].motion == nil {
		t.Fatal("motion was not linked by phys")
	}
	if l.devices["event2"].motion != nil {
		t.Fatal("motion was linked to an unrelated pad")
	}

	// Without phys, the parent name without the " (IMU)" suffix is the fallback.
	l.devices["event1"].phys = ""
	l.motions["event3"].phys = ""
	l.linkMotionsLocked()
	if l.devices["event1"].motion == nil {
		t.Fatal("motion was not linked by name")
	}
}

func TestEvdevMotionDrain(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	m := &evdevMotionDevice{fd: int(r.Fd()), resolution: 14247}
	events := []evdevInputEvent{
		{typ: evAbs, code: evdevAbsRX, value: 14247},
		{typ: evAbs, code: evdevAbsRY, value: -14247},
		{typ: evAbs, code: evdevAbsRZ, value: 0},
		{typ: evSyn, code: synReport},
	}
	for _, ev := range events {
		buf := unsafe.Slice((*byte)(unsafe.Pointer(&ev)), unsafe.Sizeof(ev))
		if _, err := w.Write(buf); err != nil {
			t.Fatal(err)
		}
	}
	_ = w.Close()

	if !m.drain() {
		t.Fatal("drain reported a closed device")
	}
	if !m.motion.Present {
		t.Fatal("drain did not commit a motion report")
	}
	if math.Abs(float64(m.motion.GyroX)-math.Pi/180) > 1e-5 {
		t.Errorf("GyroX = %v", m.motion.GyroX)
	}
}

func TestEvdevMotionDrainClosesOnBadFD(t *testing.T) {
	m := &evdevMotionDevice{fd: -1}
	if m.drain() {
		t.Fatal("drain accepted a bad descriptor")
	}
}
