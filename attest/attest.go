// Package attest provides native device attestation across platforms: Apple App
// Attest (DCAppAttestService) and DeviceCheck (DCDevice) on iOS 14+, macOS 11+
// and tvOS 15+, and Google Play Integrity's Standard Integrity API on Android.
//
// Operations run asynchronously and deliver their callbacks on the engine
// goroutine through core.Scope.Post so frames are never blocked and callbacks
// can safely update reactive signals. Check attest.Supported(cx) before invoking
// attestation; unsupported platforms (Windows, Linux, the web, watchOS and mini
// programs, as well as Apple-only calls on Android and Android-only calls on
// Apple) answer ErrUnsupported.
//
// Server-side verification for Apple App Attest attestations and assertions
// lives in the pure-Go subpackage github.com/nsgo-dev/nsgo/attest/appattest,
// which has no dependency on the UI engine or platform bindings. Play Integrity
// tokens are decoded by Google's Play Integrity server API.
//
// Apps that do not import package attest link neither DeviceCheck nor Play
// Integrity bridge code.
package attest

import (
	"bytes"
	"crypto/sha256"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Sentinel errors returned by package attest.
var (
	// ErrUnsupported is returned when the platform or operation has no native
	// attestation backend here.
	ErrUnsupported = driver.ErrAttestUnsupported
	// ErrUnavailable is returned when the platform attestation framework,
	// hardware or runtime bridge cannot be reached right now.
	ErrUnavailable = driver.ErrAttestUnavailable
	// ErrInvalidInput is returned when an argument is malformed (such as an
	// empty key ID or a clientDataHash whose length is not 32 bytes).
	ErrInvalidInput = driver.ErrAttestInvalidInput
	// ErrInvalidKey is returned when Apple App Attest rejects a key ID.
	ErrInvalidKey = driver.ErrAttestInvalidKey
)

// deliver schedules fn on cx's engine goroutine when cx is non-nil.
func deliver(cx *core.Scope, fn func()) {
	if fn == nil {
		return
	}
	if cx == nil {
		fn()
		return
	}
	cx.Post(fn)
}

// Supported reports whether this platform and runtime can perform device
// attestation: App Attest / DeviceCheck on Apple platforms, Play Integrity on
// Android when packaged and configured with android.play_integrity_project in
// nsgo.yaml, or the configured fake in nsgotest.
func Supported(cx *core.Scope) bool {
	if cx == nil {
		return false
	}
	if b := core.AttestOf(cx); b != nil {
		return b.Supported()
	}
	return platformSupported()
}

// GenerateKey creates a hardware-backed App Attest key pair on Apple platforms
// (DCAppAttestService.generateKeyWithCompletionHandler:) and delivers its
// base64-encoded key identifier to done on the engine goroutine.
//
// On non-Apple platforms it answers ErrUnsupported.
func GenerateKey(cx *core.Scope, done func(keyID string, err error)) {
	reply := func(keyID string, err error) {
		if done != nil {
			deliver(cx, func() { done(keyID, err) })
		}
	}
	if b := core.AttestOf(cx); b != nil {
		b.GenerateKey(reply)
		return
	}
	platformGenerateKey(reply)
}

// AttestKey certifies keyID against the 32-byte SHA-256 clientDataHash
// (typically the SHA-256 hash of a one-time server challenge) using Apple App
// Attest (DCAppAttestService.attestKey:clientDataHash:completionHandler:) and
// delivers the raw CBOR attestation object to done on the engine goroutine.
//
// Verify the returned attestation object on your server using package
// attest/appattest. On non-Apple platforms it answers ErrUnsupported.
func AttestKey(cx *core.Scope, keyID string, clientDataHash []byte, done func(attestation []byte, err error)) {
	reply := func(attestation []byte, err error) {
		if done != nil {
			deliver(cx, func() { done(attestation, err) })
		}
	}
	if b := core.AttestOf(cx); b != nil {
		if !b.Supported() {
			reply(nil, ErrUnsupported)
			return
		}
		if keyID == "" || len(clientDataHash) != sha256.Size {
			reply(nil, ErrInvalidInput)
			return
		}
		b.AttestKey(keyID, bytes.Clone(clientDataHash), reply)
		return
	}
	if !platformAppleSupported() {
		reply(nil, ErrUnsupported)
		return
	}
	if keyID == "" || len(clientDataHash) != sha256.Size {
		reply(nil, ErrInvalidInput)
		return
	}
	platformAttestKey(keyID, bytes.Clone(clientDataHash), reply)
}

// Assert signs the 32-byte SHA-256 clientDataHash using the attested Apple App
// Attest keyID (DCAppAttestService.generateAssertion:clientDataHash:completionHandler:)
// and delivers the raw CBOR assertion object to done on the engine goroutine.
//
// Verify the returned assertion object on your server using package
// attest/appattest. On non-Apple platforms it answers ErrUnsupported.
func Assert(cx *core.Scope, keyID string, clientDataHash []byte, done func(assertion []byte, err error)) {
	reply := func(assertion []byte, err error) {
		if done != nil {
			deliver(cx, func() { done(assertion, err) })
		}
	}
	if b := core.AttestOf(cx); b != nil {
		if !b.Supported() {
			reply(nil, ErrUnsupported)
			return
		}
		if keyID == "" || len(clientDataHash) != sha256.Size {
			reply(nil, ErrInvalidInput)
			return
		}
		b.Assert(keyID, bytes.Clone(clientDataHash), reply)
		return
	}
	if !platformAppleSupported() {
		reply(nil, ErrUnsupported)
		return
	}
	if keyID == "" || len(clientDataHash) != sha256.Size {
		reply(nil, ErrInvalidInput)
		return
	}
	platformAssert(keyID, bytes.Clone(clientDataHash), reply)
}

// DeviceToken requests an ephemeral Apple DeviceCheck token
// (DCDevice.currentDevice.generateTokenWithCompletionHandler:) and delivers its
// raw bytes to done on the engine goroutine for forwarding to Apple's
// DeviceCheck server API.
//
// On non-Apple platforms it answers ErrUnsupported.
func DeviceToken(cx *core.Scope, done func(token []byte, err error)) {
	reply := func(token []byte, err error) {
		if done != nil {
			deliver(cx, func() { done(token, err) })
		}
	}
	if b := core.AttestOf(cx); b != nil {
		b.DeviceToken(reply)
		return
	}
	platformDeviceToken(reply)
}

// IntegrityToken requests a Google Play Integrity token bound to requestHash
// through Android's Standard Integrity API (preparing the token provider once
// with android.play_integrity_project from nsgo.yaml, then calling request) and
// delivers the encrypted token string to done on the engine goroutine.
//
// Decode the token on your server using Google's Play Integrity API. On
// non-Android platforms it answers ErrUnsupported.
func IntegrityToken(cx *core.Scope, requestHash string, done func(token string, err error)) {
	reply := func(token string, err error) {
		if done != nil {
			deliver(cx, func() { done(token, err) })
		}
	}
	if b := core.AttestOf(cx); b != nil {
		b.IntegrityToken(requestHash, reply)
		return
	}
	platformIntegrityToken(requestHash, reply)
}
