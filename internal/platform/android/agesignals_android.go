//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

func (s *surface) ageSignals(surfaceID, count uint32) {
	if !s.ageSignalsCap.Load() {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventAgeRange,
			Count: count,
			Data:  &driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported},
		})
		return
	}
	data, err := encodeAgeSignalsRequest(surfaceID, count)
	if err != nil {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventAgeRange,
			Count: count,
			Data:  &driver.AgeRangeAnswer{Error: driver.AgeRangeFailed, Message: err.Error()},
		})
		return
	}
	if err := s.sendExtended(extAgeSignals, func(w *writer) { w.buf = append(w.buf, data...) }); err != nil {
		s.dispatchTo(surfaceID, driver.Event{
			Kind:  driver.EventAgeRange,
			Count: count,
			Data:  &driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported},
		})
	}
}

func (s *surface) ageSignalsReply(payload []byte) {
	if surfaceID, ev, ok := decodeAgeSignalsReply(payload); ok {
		s.dispatchTo(surfaceID, ev)
	}
}
