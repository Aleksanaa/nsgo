package nsgotest

import (
	"errors"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ageRange answers an ItemAgeRange from the model's AgeRangeAnswer callback.
func (a *App) ageRange(id uint32, r driver.AgeRangeRequest) {
	gates := slices.Clone(r.Gates)
	a.AgeRangeRequests = append(a.AgeRangeRequests, gates)
	answer := &driver.AgeRangeAnswer{}
	if a.AgeRangeAnswer != nil {
		got, err := a.AgeRangeAnswer(gates)
		if err != nil {
			if errors.Is(err, errors.ErrUnsupported) {
				answer.Error = driver.AgeRangeUnsupported
			} else {
				answer.Error = driver.AgeRangeFailed
			}
			answer.Message = err.Error()
		} else {
			answer.Range = got
		}
	} else {
		answer.Range = core.AgeRange{}
	}
	a.post(driver.Event{Kind: driver.EventAgeRange, Count: id, Data: answer})
}
