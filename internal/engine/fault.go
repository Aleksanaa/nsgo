package engine

import (
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// FaultDomain classifies the containment boundary of a failure handled by the
// engine.
type FaultDomain uint8

const (
	// FaultDomainCore marks a failure that may have corrupted the shared
	// reactive graph or engine invariants. The engine fails stop: it stops
	// accepting work, aborts the root scope, destroys every attached surface,
	// reports the error, and re-panics when Options.CheckCommits is set.
	FaultDomainCore FaultDomain = iota
	// FaultDomainSurface marks a localized, recoverable platform failure on a
	// single opened surface (surface ID != 0). The engine tears down and detaches
	// only that surface (sending WindowDestroy to it and scheduling Remount so a
	// replacement platform can re-attach) while keeping the shared reactive graph
	// and sibling surfaces alive.
	FaultDomainSurface
)

// String returns the human-readable name of d.
func (d FaultDomain) String() string {
	switch d {
	case FaultDomainCore:
		return "core"
	case FaultDomainSurface:
		return "surface"
	default:
		return "unknown"
	}
}

// RecoverableSurfaceError may be implemented by an error or panic value to
// declare whether a failure on an opened surface can be isolated to
// FaultDomainSurface rather than terminating the entire engine.
type RecoverableSurfaceError interface {
	error
	RecoverableSurface() bool
}

// SurfaceFault describes a localized, recoverable failure belonging to a single
// surface's platform boundary. A Platform may return or panic with *SurfaceFault
// (or another RecoverableSurfaceError) so the engine isolates the fault to that
// opened surface instead of tearing down sibling surfaces.
//
// Surface 0 (the root/app surface) cannot be isolated without ending the app,
// so any fault on surface 0 always escalates to FaultDomainCore.
type SurfaceFault struct {
	Surface uint32
	Op      string
	Err     error
	Stack   []byte
}

func (f *SurfaceFault) Error() string {
	if f == nil {
		return "surface fault"
	}
	if f.Op != "" {
		return fmt.Sprintf("surface %d %s fault: %v", f.Surface, f.Op, f.Err)
	}
	return fmt.Sprintf("surface %d fault: %v", f.Surface, f.Err)
}

func (f *SurfaceFault) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Err
}

// RecoverableSurface implements RecoverableSurfaceError.
func (f *SurfaceFault) RecoverableSurface() bool { return true }

// FallibleMounter is an optional Platform interface whose MountErr returns an
// error if applying or handing off a MountBatch fails for that surface. A
// non-nil error on an opened surface (id != 0) is isolated as FaultDomainSurface
// unless it explicitly opts out via RecoverableSurfaceError returning false.
type FallibleMounter interface {
	Platform
	MountErr(batch *driver.MountBatch) error
}

// SequencedFallibleMounter combines SequencedMounter and FallibleMounter for
// platforms that both track per-commit sequence numbers and return recoverable
// synchronous mount errors on opened surfaces.
type SequencedFallibleMounter interface {
	Platform
	MountCommitErr(seq uint64, batch *driver.MountBatch) error
}

// ClassifyFault classifies a recovered panic value or error occurring on
// surfaceID into FaultDomainSurface or FaultDomainCore.
//
// Surface 0 always maps to FaultDomainCore. On an opened surface (surfaceID != 0),
// values matching *SurfaceFault or RecoverableSurfaceError with
// RecoverableSurface() == true map to FaultDomainSurface; everything else
// defaults to FaultDomainCore so genuine core invariant failures stay fail-stop.
func ClassifyFault(surfaceID uint32, v any) FaultDomain {
	if surfaceID == 0 || v == nil {
		return FaultDomainCore
	}
	if err, ok := v.(error); ok {
		var sf *SurfaceFault
		if errors.As(err, &sf) {
			return FaultDomainSurface
		}
		var rec RecoverableSurfaceError
		if errors.As(err, &rec) {
			if rec.RecoverableSurface() {
				return FaultDomainSurface
			}
			return FaultDomainCore
		}
	}
	return FaultDomainCore
}

// ReportSurfaceError reports a localized asynchronous platform failure on this
// Engine's surface. For an opened surface (id != 0), the engine isolates and
// tears down only that surface (sending WindowDestroy to it and preparing its
// tree for a replacement attachment) while sibling surfaces continue running.
// Reporting an error on surface 0 escalates to FaultDomainCore.
func (e *Engine) ReportSurfaceError(err error) {
	if e == nil || e.runner == nil || err == nil {
		return
	}
	e.push(message{surface: e.surface, surfaceErr: err})
}
