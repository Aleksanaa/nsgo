package core_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestBiometricsAvailabilityAndAuthentication(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.BiometricAvailability = core.BiometricFace
	app.BiometricAnswer = core.BiometricSuccess
	var kinds []core.BiometricKind
	var results []core.BiometricResult
	scope.BiometricAvailability(func(kind core.BiometricKind) { kinds = append(kinds, kind) })
	scope.AuthenticateBiometric("Confirm transfer", func(result core.BiometricResult) { results = append(results, result) })
	app.Settle()
	if !slices.Equal(kinds, []core.BiometricKind{core.BiometricFace}) || !slices.Equal(results, []core.BiometricResult{core.BiometricSuccess}) {
		t.Fatalf("biometric answers: kinds %v, results %v", kinds, results)
	}
	if !slices.Equal(app.AuthenticationReasons, []string{"Confirm transfer"}) {
		t.Fatalf("reasons %v", app.AuthenticationReasons)
	}
}

func TestBiometricsHeldToAccess(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		cx.ProvideAccess(denyAll{})
		return core.View{}
	})
	var kind core.BiometricKind
	var result core.BiometricResult
	scope.BiometricAvailability(func(v core.BiometricKind) { kind = v })
	scope.AuthenticateBiometric("Confirm", func(v core.BiometricResult) { result = v })
	app.Settle()
	if kind != core.BiometricNone || result != core.BiometricUnavailable {
		t.Fatalf("refused answers: %v, %v", kind, result)
	}
}

func TestBiometricsRefuseAnEmptyReason(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.BiometricAvailability = core.BiometricFace
	app.BiometricAnswer = core.BiometricSuccess
	var result core.BiometricResult
	scope.AuthenticateBiometric("", func(v core.BiometricResult) { result = v })
	app.Settle()
	if result != core.BiometricFailure || len(app.AuthenticationReasons) != 0 {
		t.Fatalf("empty reason: result %v, reasons %q", result, app.AuthenticationReasons)
	}
}

func TestBiometricsWindowsHelloKind(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.BiometricAvailability = core.BiometricWindowsHello
	app.BiometricAnswer = core.BiometricCancelled
	var kind core.BiometricKind
	var result core.BiometricResult
	scope.BiometricAvailability(func(v core.BiometricKind) { kind = v })
	scope.AuthenticateBiometric("Unlock vault", func(v core.BiometricResult) { result = v })
	app.Settle()
	if kind != core.BiometricWindowsHello || result != core.BiometricCancelled {
		t.Fatalf("windows hello: kind=%v result=%v", kind, result)
	}
	if !slices.Equal(app.AuthenticationReasons, []string{"Unlock vault"}) {
		t.Fatalf("reasons %v", app.AuthenticationReasons)
	}
}

func TestAuthenticateUserDeviceCredentialAndLockout(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.BiometricAvailability = core.BiometricNone
	app.DeviceCredentialAvailable = true
	app.AuthenticationAnswer = func(req nsgotest.AuthenticationRequest) core.BiometricResult {
		if req.AllowDeviceCredential {
			return core.BiometricSuccess
		}
		return core.BiometricLockedOut
	}

	var credAvail bool
	var lockedResult, fallbackResult core.BiometricResult
	scope.DeviceCredentialAvailable(func(v bool) { credAvail = v })
	scope.AuthenticateBiometric("Unlock vault", func(v core.BiometricResult) { lockedResult = v })
	scope.AuthenticateUser("Confirm delete", core.UserAuthOptions{AllowDeviceCredential: true}, func(v core.BiometricResult) { fallbackResult = v })
	app.Settle()

	if !credAvail {
		t.Fatal("DeviceCredentialAvailable = false, want true")
	}
	if lockedResult != core.BiometricLockedOut {
		t.Fatalf("biometric-only result = %v, want BiometricLockedOut", lockedResult)
	}
	if fallbackResult != core.BiometricSuccess {
		t.Fatalf("device-credential result = %v, want BiometricSuccess", fallbackResult)
	}
	wantReqs := []nsgotest.AuthenticationRequest{
		{Reason: "Unlock vault", AllowDeviceCredential: false},
		{Reason: "Confirm delete", AllowDeviceCredential: true},
	}
	if !slices.Equal(app.AuthenticationRequests, wantReqs) {
		t.Fatalf("AuthenticationRequests = %+v, want %+v", app.AuthenticationRequests, wantReqs)
	}
	if !slices.Equal(app.AuthenticationReasons, []string{"Unlock vault", "Confirm delete"}) {
		t.Fatalf("AuthenticationReasons = %v", app.AuthenticationReasons)
	}
}

func TestAuthenticateUserBiometricAnswerLockoutAndEmptyReason(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})
	app.BiometricAnswer = core.BiometricLockedOut
	var emptyResult, lockoutResult core.BiometricResult
	scope.AuthenticateUser("", core.UserAuthOptions{AllowDeviceCredential: true}, func(v core.BiometricResult) { emptyResult = v })
	scope.AuthenticateUser("Sign transaction", core.UserAuthOptions{}, func(v core.BiometricResult) { lockoutResult = v })
	app.Settle()

	if emptyResult != core.BiometricFailure {
		t.Fatalf("empty reason result = %v, want BiometricFailure", emptyResult)
	}
	if lockoutResult != core.BiometricLockedOut {
		t.Fatalf("lockout result = %v, want BiometricLockedOut", lockoutResult)
	}
	wantReqs := []nsgotest.AuthenticationRequest{{Reason: "Sign transaction", AllowDeviceCredential: false}}
	if !slices.Equal(app.AuthenticationRequests, wantReqs) {
		t.Fatalf("AuthenticationRequests = %+v, want %+v", app.AuthenticationRequests, wantReqs)
	}
}

func TestDeviceCredentialAndAuthenticateUserHeldToAccess(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		cx.ProvideAccess(denyAll{})
		return core.View{}
	})
	app.DeviceCredentialAvailable = true
	app.BiometricAnswer = core.BiometricSuccess

	avail := true
	var result core.BiometricResult
	scope.DeviceCredentialAvailable(func(v bool) { avail = v })
	scope.AuthenticateUser("Confirm", core.UserAuthOptions{AllowDeviceCredential: true}, func(v core.BiometricResult) { result = v })
	app.Settle()

	if avail || result != core.BiometricUnavailable {
		t.Fatalf("refused answers: avail=%v result=%v", avail, result)
	}
	if len(app.AuthenticationRequests) != 0 {
		t.Fatalf("refused call recorded requests: %+v", app.AuthenticationRequests)
	}
}
