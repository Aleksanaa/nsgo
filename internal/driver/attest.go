package driver

import (
	"errors"
	"sync"
	"sync/atomic"
)

// Sentinel errors returned by package attest and its platform backends.
var (
	// ErrAttestUnsupported is returned when the platform or operation has no
	// native attestation backend here (such as Windows, Linux, Web, watchOS,
	// mini programs, or calling an Apple-only operation on Android and vice
	// versa).
	ErrAttestUnsupported = errors.New("attest: not supported on this platform")
	// ErrAttestUnavailable is returned when the platform attestation framework,
	// hardware or runtime bridge is unavailable right now.
	ErrAttestUnavailable = errors.New("attest: platform attestation service is unavailable")
	// ErrAttestInvalidInput is returned when an argument is malformed (such as
	// an empty key ID or a clientDataHash that is not 32 bytes).
	ErrAttestInvalidInput = errors.New("attest: invalid input")
	// ErrAttestInvalidKey is returned when Apple App Attest rejects a key ID.
	ErrAttestInvalidKey = errors.New("attest: invalid key")
)

// Attester is a per-app device attestation backend, such as nsgotest's
// isolated fake. Package attest validates arguments and marshals all callbacks
// back onto the engine goroutine via core.Scope.Post.
type Attester interface {
	Supported() bool
	GenerateKey(done func(keyID string, err error))
	AttestKey(keyID string, clientDataHash []byte, done func(attestation []byte, err error))
	Assert(keyID string, clientDataHash []byte, done func(assertion []byte, err error))
	DeviceToken(done func(token []byte, err error))
	IntegrityToken(requestHash string, done func(token string, err error))
}

// attestBridge carries JSON commands and reports between package attest and
// Android's Java runtime over the backend's pipe, matching gameservices.go and
// cloud.go.
var attestBridge struct {
	sync.Mutex
	send      func([]byte)
	queue     [][]byte
	hear      func([]byte)
	reports   [][]byte
	available atomic.Bool
}

// SetAttestAvailable records whether the connected Android runtime reported
// Play Integrity as available (SDK on the classpath and Cloud project number
// configured).
func SetAttestAvailable(ok bool) {
	attestBridge.available.Store(ok)
}

// AttestAvailable reports whether the connected Android runtime reported Play
// Integrity as available.
func AttestAvailable() bool {
	return attestBridge.available.Load()
}

// SendAttest sends package attest's msg to the connected Android runtime
// bridge, queuing it until ConnectAttest connects.
func SendAttest(msg []byte) {
	attestBridge.Lock()
	send := attestBridge.send
	if send == nil {
		attestBridge.queue = append(attestBridge.queue, msg)
	}
	attestBridge.Unlock()
	if send != nil {
		send(msg)
	}
}

// ConnectAttest connects the Android backend's sender for package attest
// messages, flushing any queued messages first. Passing nil disconnects the
// sender and clears AttestAvailable.
func ConnectAttest(send func([]byte)) {
	attestBridge.Lock()
	var queue [][]byte
	if send != nil {
		queue, attestBridge.queue = attestBridge.queue, nil
	} else {
		attestBridge.available.Store(false)
	}
	attestBridge.send = send
	attestBridge.Unlock()
	for _, msg := range queue {
		send(msg)
	}
}

// AttestConnected reports whether an attestation runtime bridge is connected.
func AttestConnected() bool {
	attestBridge.Lock()
	defer attestBridge.Unlock()
	return attestBridge.send != nil
}

// HearAttest registers package attest's report handler, delivering any reports
// that arrived before registration first.
func HearAttest(fn func([]byte)) {
	attestBridge.Lock()
	reports := attestBridge.reports
	attestBridge.hear, attestBridge.reports = fn, nil
	attestBridge.Unlock()
	for _, r := range reports {
		fn(r)
	}
}

// ReportAttest delivers a report from the Android runtime to package attest.
func ReportAttest(report []byte) {
	attestBridge.Lock()
	hear := attestBridge.hear
	if hear == nil {
		attestBridge.reports = append(attestBridge.reports, report)
	}
	attestBridge.Unlock()
	if hear != nil {
		hear(report)
	}
}
