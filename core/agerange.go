package core

import (
	"errors"
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Platform age-signal types, as the platform reports them.
type (
	// AgeRange is the user's age range and verification or supervision status reported by the platform without collecting a birth date.
	AgeRange = driver.AgeRange
	// AgeDeclaration says how the platform determined an AgeRange.
	AgeDeclaration = driver.AgeDeclaration
	// AgeSupervision is the parental supervision status reported on Android by Google Play Age Signals.
	AgeSupervision = driver.AgeSupervision
)

// How the platform determined an AgeRange.
const (
	// AgeUnknown means the platform reported no declaration method or age signals do not apply.
	AgeUnknown = driver.AgeUnknown
	// AgeSelfDeclared means the user declared their own age.
	AgeSelfDeclared = driver.AgeSelfDeclared
	// AgeGuardianDeclared means a parent or legal guardian set or declared the user's age.
	AgeGuardianDeclared = driver.AgeGuardianDeclared
	// AgeVerified means the platform verified the user's age.
	AgeVerified = driver.AgeVerified
)

// Parental supervision states reported on Android by Google Play Age Signals.
const (
	// AgeSupervisionNone means the account is not supervised or supervision does not apply.
	AgeSupervisionNone = driver.AgeSupervisionNone
	// AgeSupervisionActive means the user has a supervised account with no pending or denied approval changes.
	AgeSupervisionActive = driver.AgeSupervisionActive
	// AgeSupervisionApprovalPending means a supervising parent has not yet approved a pending significant change.
	AgeSupervisionApprovalPending = driver.AgeSupervisionApprovalPending
	// AgeSupervisionApprovalDenied means a supervising parent denied approval for a significant change.
	AgeSupervisionApprovalDenied = driver.AgeSupervisionApprovalDenied
)

// RequestAgeRange asks the platform for the device account's age range and verification or supervision status without collecting a birth date.
//
// gates are the app's strictly increasing positive age thresholds (for example []int{13, 16, 18}), used on iOS 26+ by Apple's Declared Age Range framework (1 to 3 thresholds). Android's Google Play Age Signals API returns Google Play's account age bracket and supervision status regardless of gates.
//
// done runs on the engine goroutine once the platform answers: with AgeRange (Declined true when the user refused to share) or an error. On platforms or builds without age-signal support (including iOS below 26, apps without ios.declared_age_range on iOS, or Android without the Play Age Signals dependency), done receives an Unavailable error matching errors.ErrUnsupported. Code whose Access does not grant AccessAgeRange gets AccessDenied.
func RequestAgeRange(cx *Scope, gates []int, done func(AgeRange, error)) {
	answer := func(r AgeRange, err error) {
		if done != nil {
			done(r, err)
		}
	}
	if cx == nil || cx.rt == nil {
		answer(AgeRange{}, Unavailable("age range is not supported on this platform"))
		return
	}
	if err := cx.gate(serviceAgeRange, ""); err != nil {
		answer(AgeRange{}, err)
		return
	}
	t := cx.tree()
	if t == nil || !Untracked(cx, cx.Env().CanRequestAgeRange) {
		answer(AgeRange{}, Unavailable("age range is not supported on this platform"))
		return
	}
	for i, g := range gates {
		if g <= 0 || (i > 0 && g <= gates[i-1]) {
			answer(AgeRange{}, errors.New("nsgo: age range: gates must be positive and strictly increasing"))
			return
		}
	}
	enableService(t, driver.AgeRangeEnabler.EnableAgeRange)
	t.request(cx, driver.MountItem{
		Kind:    driver.ItemAgeRange,
		Payload: &driver.AgeRangeRequest{Gates: slices.Clone(gates)},
	}, func(ev driver.Event) {
		r, err := ageRangeAnswer(ev)
		answer(r, err)
	})
}

func ageRangeAnswer(ev driver.Event) (AgeRange, error) {
	a, _ := ev.Data.(*driver.AgeRangeAnswer)
	if a == nil {
		return AgeRange{}, errors.New("nsgo: age range: failed")
	}
	switch a.Error {
	case "":
		return a.Range, nil
	case driver.AgeRangeUnsupported:
		msg := a.Message
		if msg == "" {
			msg = "age range is not supported on this platform"
		}
		return AgeRange{}, Unavailable(msg)
	case driver.AgeRangeInvalidRequest:
		if a.Message != "" {
			return AgeRange{}, fmt.Errorf("nsgo: age range: invalid request: %s", a.Message)
		}
		return AgeRange{}, errors.New("nsgo: age range: invalid request")
	default:
		if a.Message != "" {
			return AgeRange{}, fmt.Errorf("nsgo: age range: %s", a.Message)
		}
		return AgeRange{}, errors.New("nsgo: age range: failed")
	}
}
