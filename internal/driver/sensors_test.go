package driver

import (
	"sync"
	"testing"
)

func TestSensorPacketKeepsNewestWithDropCount(t *testing.T) {
	var p SensorPacket
	for i := range 10000 {
		m := &MotionSample{Vector: SensorVector{Z: float64(i)}, Dropped: 2}
		first := p.Offer(SensorReport{Generation: 7, Motion: m})
		if first != (i == 0) {
			t.Fatalf("sample %d woke engine %v", i, first)
		}
	}
	r, ok := p.Take()
	if !ok || r.Generation != 7 || r.Motion.Vector.Z != 9999 || r.Motion.Dropped != 29999 {
		t.Fatalf("report %+v", r.Motion)
	}
	if _, ok := p.Take(); ok {
		t.Fatal("sample delivered twice")
	}
	if !p.Offer(SensorReport{Location: &LocationFix{Latitude: 3}}) {
		t.Fatal("next delivery did not wake")
	}
	r, _ = p.Take()
	if r.Location.Dropped != 0 {
		t.Fatal("drop count crossed deliveries")
	}
}

func TestSensorPacketConcurrentProducerAndConsumer(t *testing.T) {
	var p SensorPacket
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				p.Offer(SensorReport{Motion: &MotionSample{}})
			}
		})
	}
	wg.Wait()
	r, ok := p.Take()
	if !ok || r.Motion.Dropped != 3999 {
		t.Fatalf("lost drop count: %+v", r.Motion)
	}
}

func TestExtendedSensorPacketsAccumulateNativeDropsAcrossReplacement(t *testing.T) {
	for _, kind := range []SensorKind{SensorSteps, SensorActivity, SensorPressure, SensorGeofences} {
		t.Run(string(rune('0'+kind)), func(t *testing.T) {
			var p SensorPacket
			offer := func(dropped uint64) {
				r := SensorReport{Generation: 9}
				switch kind {
				case SensorSteps:
					r.Steps = &StepSample{Count: 27, Dropped: dropped}
				case SensorActivity:
					r.Activity = &ActivitySample{Kinds: ActivityWalking, Dropped: dropped}
				case SensorPressure:
					r.Pressure = &PressureSample{Pascals: 101325, Dropped: dropped}
				case SensorGeofences:
					r.Geofence = &GeofenceSample{Region: "owned", State: GeofenceInside, Dropped: dropped}
				}
				p.Offer(r)
			}
			offer(2)
			offer(3)
			offer(4)
			report, ok := p.Take()
			if !ok || report.Generation != 9 {
				t.Fatal("lost generation or delivery")
			}
			var dropped uint64
			switch kind {
			case SensorSteps:
				dropped = report.Steps.Dropped
			case SensorActivity:
				dropped = report.Activity.Dropped
			case SensorPressure:
				dropped = report.Pressure.Dropped
			case SensorGeofences:
				dropped = report.Geofence.Dropped
			}
			if dropped != 11 {
				t.Fatalf("native drops plus replaced deliveries=%d, want 11", dropped)
			}
			if _, ok := p.Take(); ok {
				t.Fatal("same sensor observation delivered twice")
			}
		})
	}
}

func TestSensorVectorInOrientation(t *testing.T) {
	const g = 9.80665
	// Check both physical gravity pointing down (-Y in portrait) and proper
	// acceleration pointing up (+Y in portrait, as MotionSample.Gravity reports).
	downCases := []struct {
		name        string
		orientation Orientation
		down        SensorVector
		properUp    SensorVector
		tiltRight   SensorVector
	}{
		{
			name:        "portrait",
			orientation: OrientationPortrait,
			down:        SensorVector{Y: -g},
			properUp:    SensorVector{Y: g},
			tiltRight:   SensorVector{X: 1, Y: 2, Z: 3},
		},
		{
			name:        "portrait-upside-down",
			orientation: OrientationPortraitUpsideDown,
			down:        SensorVector{Y: g},
			properUp:    SensorVector{Y: -g},
			tiltRight:   SensorVector{X: -1, Y: -2, Z: 3},
		},
		{
			// UIInterfaceOrientationLandscapeLeft: home/bottom on left, top/camera on right
			// (device turned 90° clockwise from portrait).
			// Natural +X points down on screen; natural +Y points right on screen.
			name:        "landscape-left",
			orientation: OrientationLandscapeLeft,
			down:        SensorVector{X: g},
			properUp:    SensorVector{X: -g},
			tiltRight:   SensorVector{X: -2, Y: 1, Z: 3},
		},
		{
			// UIInterfaceOrientationLandscapeRight: home/bottom on right, top/camera on left
			// (device turned 90° counter-clockwise from portrait).
			// Natural +X points up on screen; natural +Y points left on screen.
			name:        "landscape-right",
			orientation: OrientationLandscapeRight,
			down:        SensorVector{X: -g},
			properUp:    SensorVector{X: g},
			tiltRight:   SensorVector{X: 2, Y: -1, Z: 3},
		},
	}
	for _, tc := range downCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.down.InOrientation(tc.orientation); got != (SensorVector{Y: -g}) {
				t.Errorf("down.InOrientation(%s) = %+v, want {0 %v 0}", tc.orientation, got, -g)
			}
			if got := tc.properUp.InOrientation(tc.orientation); got != (SensorVector{Y: g}) {
				t.Errorf("properUp.InOrientation(%s) = %+v, want {0 %v 0}", tc.orientation, got, g)
			}
			if got := tc.tiltRight.InOrientation(tc.orientation); got != (SensorVector{X: 1, Y: 2, Z: 3}) {
				t.Errorf("tiltRight.InOrientation(%s) = %+v, want {1 2 3}", tc.orientation, got)
			}
		})
	}
	// Zero and multi-bit masks leave the vector unchanged.
	v := SensorVector{X: 1.5, Y: -2.5, Z: 3.5}
	for _, o := range []Orientation{0, OrientationLandscape, OrientationPortrait | OrientationLandscapeLeft, Orientation(0xff)} {
		if got := v.InOrientation(o); got != v {
			t.Errorf("InOrientation(%v) = %+v, want unchanged %+v", o, got, v)
		}
	}
}

func TestOrientationStringAndSingle(t *testing.T) {
	cases := []struct {
		o      Orientation
		str    string
		single Orientation
	}{
		{0, "unknown", 0},
		{OrientationPortrait, "portrait", OrientationPortrait},
		{OrientationPortraitUpsideDown, "portrait-upside-down", OrientationPortraitUpsideDown},
		{OrientationLandscapeLeft, "landscape-left", OrientationLandscapeLeft},
		{OrientationLandscapeRight, "landscape-right", OrientationLandscapeRight},
		{OrientationLandscape, "landscape-left|landscape-right", 0},
		{OrientationPortrait | OrientationLandscapeRight, "portrait|landscape-right", 0},
		{Orientation(0x80), "unknown", 0},
	}
	for _, tc := range cases {
		if got := tc.o.String(); got != tc.str {
			t.Errorf("Orientation(%d).String() = %q, want %q", tc.o, got, tc.str)
		}
		if got := SingleOrientation(tc.o); got != tc.single {
			t.Errorf("SingleOrientation(%d) = %v, want %v", tc.o, got, tc.single)
		}
	}
	a := Environment{InterfaceOrientation: OrientationPortrait}
	b := Environment{InterfaceOrientation: OrientationLandscapeLeft}
	if a.Equal(b) {
		t.Fatal("Environment.Equal ignored InterfaceOrientation")
	}
}
