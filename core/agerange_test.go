package core_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var ageSignalsEnv = nsgotest.Environment(core.Environment{AgeRange: true})

func TestRequestAgeRangeMatchesGatesAndDeclined(t *testing.T) {
	app, scope := scoped(t, ageSignalsEnv)
	if !scope.Env().CanRequestAgeRange() {
		t.Fatal("CanRequestAgeRange = false, want true")
	}

	app.AgeRangeAnswer = func(gates []int) (core.AgeRange, error) {
		if slices.Equal(gates, []int{13, 16}) {
			return core.AgeRange{Lower: 13, Upper: 15, Declared: core.AgeGuardianDeclared}, nil
		}
		return core.AgeRange{Declined: true}, nil
	}

	var gotRange core.AgeRange
	var gotErr error
	core.RequestAgeRange(scope, []int{13, 16}, func(r core.AgeRange, err error) {
		gotRange, gotErr = r, err
	})
	app.Settle()
	if gotErr != nil || gotRange != (core.AgeRange{Lower: 13, Upper: 15, Declared: core.AgeGuardianDeclared}) {
		t.Fatalf("RequestAgeRange([13 16]) = (%+v, %v)", gotRange, gotErr)
	}

	core.RequestAgeRange(scope, []int{13, 16, 18}, func(r core.AgeRange, err error) {
		gotRange, gotErr = r, err
	})
	app.Settle()
	if gotErr != nil || !gotRange.Declined {
		t.Fatalf("declined RequestAgeRange = (%+v, %v), want Declined=true", gotRange, gotErr)
	}

	wantReqs := [][]int{{13, 16}, {13, 16, 18}}
	if len(app.AgeRangeRequests) != len(wantReqs) ||
		!slices.Equal(app.AgeRangeRequests[0], wantReqs[0]) ||
		!slices.Equal(app.AgeRangeRequests[1], wantReqs[1]) {
		t.Fatalf("AgeRangeRequests = %v, want %v", app.AgeRangeRequests, wantReqs)
	}
}

func TestRequestAgeRangeSupervisionAndErrors(t *testing.T) {
	app, scope := scoped(t, ageSignalsEnv)

	app.AgeRangeAnswer = func(gates []int) (core.AgeRange, error) {
		return core.AgeRange{
			Lower:       13,
			Upper:       15,
			Declared:    core.AgeGuardianDeclared,
			Supervision: core.AgeSupervisionApprovalPending,
			InstallID:   "install-9",
		}, nil
	}

	var got core.AgeRange
	var err error
	core.RequestAgeRange(scope, nil, func(r core.AgeRange, e error) { got, err = r, e })
	app.Settle()
	if err != nil || got.Supervision != core.AgeSupervisionApprovalPending || got.InstallID != "install-9" || got.Declared != core.AgeGuardianDeclared {
		t.Fatalf("supervised result = (%+v, %v)", got, err)
	}

	// Non-positive or non-strictly-increasing gates fail before reaching the platform.
	before := len(app.AgeRangeRequests)
	for _, bad := range [][]int{{0}, {-1}, {16, 13}, {13, 13}} {
		var badErr error
		core.RequestAgeRange(scope, bad, func(_ core.AgeRange, e error) { badErr = e })
		if badErr == nil {
			t.Errorf("gates %v: got nil error, want validation error", bad)
		}
	}
	app.Settle()
	if len(app.AgeRangeRequests) != before {
		t.Fatalf("invalid gates sent %d requests, want 0", len(app.AgeRangeRequests)-before)
	}

	// Backend unsupported error maps to Unavailable wrapping errors.ErrUnsupported.
	app.AgeRangeAnswer = func([]int) (core.AgeRange, error) { return core.AgeRange{}, errors.ErrUnsupported }
	core.RequestAgeRange(scope, []int{13}, func(r core.AgeRange, e error) { got, err = r, e })
	app.Settle()
	if !errors.Is(err, errors.ErrUnsupported) || core.ErrorCode(err) != core.CodeUnavailable {
		t.Fatalf("backend unsupported = %v (code=%q), want ErrUnsupported/CodeUnavailable", err, core.ErrorCode(err))
	}
}

func TestRequestAgeRangeUnsupportedPlatform(t *testing.T) {
	app, scope := scoped(t)
	if scope.Env().CanRequestAgeRange() {
		t.Fatal("default environment reports CanRequestAgeRange = true")
	}
	var got core.AgeRange
	var err error
	core.RequestAgeRange(scope, []int{13, 16}, func(r core.AgeRange, e error) { got, err = r, e })
	app.Settle()
	if !errors.Is(err, errors.ErrUnsupported) || core.ErrorCode(err) != core.CodeUnavailable || got != (core.AgeRange{}) {
		t.Fatalf("unsupported platform = (%+v, %v) code=%q", got, err, core.ErrorCode(err))
	}
	if len(app.AgeRangeRequests) != 0 {
		t.Fatalf("unsupported platform sent %d requests", len(app.AgeRangeRequests))
	}
}

func TestRequestAgeRangeHeldToAccess(t *testing.T) {
	var denied error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.ProvideAccess(allowNone{})
		core.RequestAgeRange(cx, []int{13, 16}, func(_ core.AgeRange, err error) { denied = err })
		return core.View{}
	}, ageSignalsEnv)
	app.Settle()
	if core.ErrorCode(denied) != core.CodeAccessDenied {
		t.Fatalf("denied error = %v (code=%q), want CodeAccessDenied", denied, core.ErrorCode(denied))
	}
	if len(app.AgeRangeRequests) != 0 {
		t.Fatalf("denied call sent %d requests", len(app.AgeRangeRequests))
	}
}

type allowNone struct{}

func (allowNone) Allows(core.AccessRequest) bool { return false }
func (allowNone) WebHosts() []string             { return nil }
