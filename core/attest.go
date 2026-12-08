package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// Attester is the core's part of package attest and nsgotest's per-app fake,
// which apps use through package attest.
type Attester = driver.Attester

// AttestOf returns the per-app device attestation backend supplied to
// RootOptions.Attest (such as nsgotest's fake), or nil when none was
// configured so package attest uses the platform backend. It is the core's
// part of package attest, which apps use.
func AttestOf(cx *Scope) Attester {
	if cx == nil || cx.rt == nil {
		return nil
	}
	return cx.rt.attest
}
