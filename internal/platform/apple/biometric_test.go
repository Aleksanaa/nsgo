//go:build darwin

package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// LocalAuthentication's error codes are negative: a cancel answers cancelled, a
// lockout answers locked out, and missing hardware or enrolment unavailable.
func TestBiometricResultReadsLAErrorCodes(t *testing.T) {
	for code, want := range map[int]int{
		-1:    driver.BiometricFailure,     // LAErrorAuthenticationFailed
		-2:    driver.BiometricCancelled,   // LAErrorUserCancel
		-3:    driver.BiometricCancelled,   // LAErrorUserFallback
		-4:    driver.BiometricCancelled,   // LAErrorSystemCancel
		-5:    driver.BiometricUnavailable, // LAErrorPasscodeNotSet
		-6:    driver.BiometricUnavailable, // LAErrorBiometryNotAvailable
		-7:    driver.BiometricUnavailable, // LAErrorBiometryNotEnrolled
		-8:    driver.BiometricLockedOut,   // LAErrorBiometryLockout
		-9:    driver.BiometricCancelled,   // LAErrorAppCancel
		-10:   driver.BiometricFailure,     // LAErrorInvalidContext
		-1004: driver.BiometricUnavailable, // LAErrorNotInteractive
		2:     driver.BiometricFailure,
	} {
		if got := biometricResult(code); got != want {
			t.Errorf("biometricResult(%d) = %d, want %d", code, got, want)
		}
	}
}

func TestBiometricPolicySelection(t *testing.T) {
	if got := biometricPolicy(false); got != laPolicyDeviceOwnerAuthenticationWithBiometrics {
		t.Errorf("biometricPolicy(false) = %d, want %d", got, laPolicyDeviceOwnerAuthenticationWithBiometrics)
	}
	if got := biometricPolicy(true); got != laPolicyDeviceOwnerAuthentication {
		t.Errorf("biometricPolicy(true) = %d, want %d", got, laPolicyDeviceOwnerAuthentication)
	}
}
