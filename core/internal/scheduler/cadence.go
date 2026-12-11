package scheduler

import (
	"math"
	"time"
)

const frameTolerance = 500 * time.Microsecond

// RateRange is a preferred display frame-rate range in Hz.
type RateRange struct {
	Minimum, Maximum, Preferred float32
}

// NormalizeRate fills omitted bounds from Preferred/Maximum/Minimum and
// reports whether the resulting range is valid.
func NormalizeRate(r RateRange) (RateRange, bool) {
	if r == (RateRange{}) {
		return r, true
	}
	if r.Preferred == 0 {
		r.Preferred = max(r.Minimum, r.Maximum)
	}
	if r.Minimum == 0 {
		r.Minimum = r.Preferred
	}
	if r.Maximum == 0 {
		r.Maximum = r.Preferred
	}
	if r.Minimum <= 0 || r.Minimum > r.Preferred || r.Preferred > r.Maximum ||
		math.IsInf(float64(r.Maximum), 0) || math.IsNaN(float64(r.Minimum+r.Maximum+r.Preferred)) {
		return RateRange{}, false
	}
	return r, true
}

// FrameCadence paces display-frame deliveries for one surface, keeping frame
// timestamps monotonic and anchoring cadence to the last delivered frame.
type FrameCadence struct {
	rate        RateRange
	rateChanged bool
	at          time.Time // last display timestamp, which the next never precedes
	delivered   time.Time // last callback delivery at this preference
}

// Rate returns the currently configured normalized rate range.
func (c *FrameCadence) Rate() RateRange {
	return c.rate
}

// SetRate updates the preferred rate range if r is valid and differs from the
// current range, returning the normalized range and whether it changed.
func (c *FrameCadence) SetRate(r RateRange) (RateRange, bool) {
	norm, ok := NormalizeRate(r)
	if !ok || c.rate == norm {
		return norm, false
	}
	c.rate = norm
	c.rateChanged = true
	return norm, true
}

// Take clamps at so it never precedes the previous frame timestamp and reports
// whether a frame is due for delivery under the current preferred rate.
func (c *FrameCadence) Take(at time.Time) (time.Time, bool) {
	if at.Before(c.at) {
		at = c.at
	}
	c.at = at
	if !c.due(at) {
		return at, false
	}
	c.rateChanged = false
	c.delivered = at
	return at, true
}

func (c *FrameCadence) due(at time.Time) bool {
	if c.delivered.IsZero() {
		return true
	}
	gap := at.Sub(c.delivered)
	if c.rateChanged {
		// A retuned Apple link can predict the same presentation time
		// twice. Take the next distinct frame at the new rate.
		return gap >= frameTolerance
	}
	if c.rate.Preferred == 0 {
		return true
	}
	// Anchor to the last delivered display time. A display at 59.94 Hz
	// or with small timestamp errors does not accumulate a phase error.
	interval := float64(time.Second) / float64(c.rate.Preferred)
	return float64(gap) >= interval-min(interval/8, float64(frameTolerance))
}
