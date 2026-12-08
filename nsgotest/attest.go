package nsgotest

import (
	"bytes"
	"fmt"
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// AttestKeyRequest records one attest.AttestKey or attest.Assert call seen by
// this app's fake attestation backend.
type AttestKeyRequest struct {
	KeyID          string
	ClientDataHash []byte
}

// fakeAttest is a per-app isolated in-memory implementation of driver.Attester
// used by nsgotest.App so parallel tests never interfere.
type fakeAttest struct {
	mu               sync.Mutex
	custom           core.Attester
	supported        bool
	opErr            error
	nextKey          int
	keys             map[string]bool
	attestation      []byte
	assertion        []byte
	deviceToken      []byte
	integrityToken   string
	attestRequests   []AttestKeyRequest
	assertRequests   []AttestKeyRequest
	integrityQueries []string
}

func newFakeAttest() *fakeAttest {
	return &fakeAttest{
		keys: map[string]bool{},
	}
}

func (f *fakeAttest) Supported() bool {
	f.mu.Lock()
	custom := f.custom
	supported := f.supported
	f.mu.Unlock()
	if custom != nil {
		return custom.Supported()
	}
	return supported
}

func (f *fakeAttest) GenerateKey(done func(string, error)) {
	f.mu.Lock()
	custom := f.custom
	if custom != nil {
		f.mu.Unlock()
		custom.GenerateKey(done)
		return
	}
	var (
		keyID string
		err   error
	)
	switch {
	case !f.supported:
		err = driver.ErrAttestUnsupported
	case f.opErr != nil:
		err = f.opErr
	default:
		f.nextKey++
		keyID = fmt.Sprintf("test-attest-key-%d", f.nextKey)
		f.keys[keyID] = true
	}
	f.mu.Unlock()
	done(keyID, err)
}

func (f *fakeAttest) AttestKey(keyID string, clientDataHash []byte, done func([]byte, error)) {
	f.mu.Lock()
	custom := f.custom
	if custom != nil {
		f.mu.Unlock()
		custom.AttestKey(keyID, bytes.Clone(clientDataHash), done)
		return
	}
	f.attestRequests = append(f.attestRequests, AttestKeyRequest{
		KeyID:          keyID,
		ClientDataHash: bytes.Clone(clientDataHash),
	})
	var (
		out []byte
		err error
	)
	switch {
	case !f.supported:
		err = driver.ErrAttestUnsupported
	case f.opErr != nil:
		err = f.opErr
	case !f.keys[keyID]:
		err = driver.ErrAttestInvalidKey
	default:
		if f.attestation != nil {
			out = bytes.Clone(f.attestation)
		} else {
			out = []byte("test-attestation:" + keyID)
		}
	}
	f.mu.Unlock()
	done(out, err)
}

func (f *fakeAttest) Assert(keyID string, clientDataHash []byte, done func([]byte, error)) {
	f.mu.Lock()
	custom := f.custom
	if custom != nil {
		f.mu.Unlock()
		custom.Assert(keyID, bytes.Clone(clientDataHash), done)
		return
	}
	f.assertRequests = append(f.assertRequests, AttestKeyRequest{
		KeyID:          keyID,
		ClientDataHash: bytes.Clone(clientDataHash),
	})
	var (
		out []byte
		err error
	)
	switch {
	case !f.supported:
		err = driver.ErrAttestUnsupported
	case f.opErr != nil:
		err = f.opErr
	case !f.keys[keyID]:
		err = driver.ErrAttestInvalidKey
	default:
		if f.assertion != nil {
			out = bytes.Clone(f.assertion)
		} else {
			out = []byte("test-assertion:" + keyID)
		}
	}
	f.mu.Unlock()
	done(out, err)
}

func (f *fakeAttest) DeviceToken(done func([]byte, error)) {
	f.mu.Lock()
	custom := f.custom
	if custom != nil {
		f.mu.Unlock()
		custom.DeviceToken(done)
		return
	}
	var (
		out []byte
		err error
	)
	switch {
	case !f.supported:
		err = driver.ErrAttestUnsupported
	case f.opErr != nil:
		err = f.opErr
	default:
		if f.deviceToken != nil {
			out = bytes.Clone(f.deviceToken)
		} else {
			out = []byte("test-device-token")
		}
	}
	f.mu.Unlock()
	done(out, err)
}

func (f *fakeAttest) IntegrityToken(requestHash string, done func(string, error)) {
	f.mu.Lock()
	custom := f.custom
	if custom != nil {
		f.mu.Unlock()
		custom.IntegrityToken(requestHash, done)
		return
	}
	f.integrityQueries = append(f.integrityQueries, requestHash)
	var (
		out string
		err error
	)
	switch {
	case !f.supported:
		err = driver.ErrAttestUnsupported
	case f.opErr != nil:
		err = f.opErr
	default:
		if f.integrityToken != "" {
			out = f.integrityToken
		} else {
			out = "test-integrity-token:" + requestHash
		}
	}
	f.mu.Unlock()
	done(out, err)
}

// SetAttestSupported sets whether attest.Supported returns true for this app's
// fake attestation backend. Defaults to false.
func (a *App) SetAttestSupported(supported bool) {
	a.attest.mu.Lock()
	a.attest.supported = supported
	a.attest.mu.Unlock()
}

// SetAttester replaces this app's built-in fake attestation backend with a
// custom core.Attester (pass nil to restore the built-in fake).
func (a *App) SetAttester(attester core.Attester) {
	a.attest.mu.Lock()
	a.attest.custom = attester
	a.attest.mu.Unlock()
}

// SetAttestError configures an error returned by subsequent attest operations
// on this app. Pass nil to clear the error.
func (a *App) SetAttestError(err error) {
	a.attest.mu.Lock()
	a.attest.opErr = err
	a.attest.mu.Unlock()
}

// SetAttestResponses configures the raw bytes and Play Integrity token string
// returned by this app's fake attestation backend. Nil slices or an empty
// integrityToken leave the corresponding default placeholder response intact.
func (a *App) SetAttestResponses(attestation, assertion, deviceToken []byte, integrityToken string) {
	a.attest.mu.Lock()
	a.attest.attestation = bytes.Clone(attestation)
	a.attest.assertion = bytes.Clone(assertion)
	a.attest.deviceToken = bytes.Clone(deviceToken)
	a.attest.integrityToken = integrityToken
	a.attest.mu.Unlock()
}

// AttestKeyRequests returns every attest.AttestKey call seen by this app's
// built-in fake, oldest first.
func (a *App) AttestKeyRequests() []AttestKeyRequest {
	a.attest.mu.Lock()
	out := make([]AttestKeyRequest, len(a.attest.attestRequests))
	for i, r := range a.attest.attestRequests {
		out[i] = AttestKeyRequest{KeyID: r.KeyID, ClientDataHash: bytes.Clone(r.ClientDataHash)}
	}
	a.attest.mu.Unlock()
	return out
}

// AttestAssertRequests returns every attest.Assert call seen by this app's
// built-in fake, oldest first.
func (a *App) AttestAssertRequests() []AttestKeyRequest {
	a.attest.mu.Lock()
	out := make([]AttestKeyRequest, len(a.attest.assertRequests))
	for i, r := range a.attest.assertRequests {
		out[i] = AttestKeyRequest{KeyID: r.KeyID, ClientDataHash: bytes.Clone(r.ClientDataHash)}
	}
	a.attest.mu.Unlock()
	return out
}

// AttestIntegrityRequests returns the request hashes passed to
// attest.IntegrityToken on this app's built-in fake, oldest first.
func (a *App) AttestIntegrityRequests() []string {
	a.attest.mu.Lock()
	out := slices.Clone(a.attest.integrityQueries)
	a.attest.mu.Unlock()
	return out
}
