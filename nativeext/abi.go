// Package nativeext defines NSGo's versioned in-process native extension ABI
// and desktop dynamic loader for macOS (.dylib), Windows (.dll), and Linux
// (.so). Non-desktop targets build cleanly and return ErrUnsupported.
//
// Trust model: desktop in-process native extensions execute native machine code
// in the host application's address space with the host process's full OS
// privileges (filesystem, network, environment, and memory). Capability flags
// are API-surface gates on NSGo's host callback table only and are NOT an OS
// sandbox. Untrusted third-party plugins require out-of-process isolation (a
// separate plugin process over IPC) or sandboxed NSGo TSX.
//
// Verification and staging: by default, Host requires explicit verification
// (a SHA-256 digest and/or a Verifier callback, unless LoadOptions.AllowUnverified
// is explicitly enabled for development) and stages every binary into a
// host-owned private directory (0700) before verifying and opening it,
// eliminating filesystem TOCTOU races between verification and dynamic loading.
//
// Experimental: this package's API may change without a deprecation window
// while desktop native extension support settles (see api-stability.yaml).
package nativeext

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

//go:embed include/nsgo_nativeext.h
var cHeader string

// CHeader returns the canonical C header (nsgo_nativeext.h) defining the
// versioned native extension ABI supported by this package.
func CHeader() string { return cHeader }

const (
	// ABIMajor is the major version of the native extension ABI supported by
	// this host. Extensions must match ABIMajor exactly.
	ABIMajor uint32 = 1

	// ABIMinor is the highest minor version of the native extension ABI
	// supported by this host. Extensions targeting ABIMajor with a minor version
	// less than or equal to ABIMinor are compatible.
	ABIMinor uint32 = 0

	// DefaultEntrySymbol is the default versioned symbol looked up in a native
	// extension library when the manifest or LoadOptions does not override it.
	DefaultEntrySymbol = "nsgo_nativeext_entry_v1"

	// ManifestSchemaVersion is the supported YAML schema_version for extension
	// manifests.
	ManifestSchemaVersion = 1
)

// ABIVersion identifies a versioned native extension ABI contract.
type ABIVersion struct {
	Major uint32 `yaml:"major"`
	Minor uint32 `yaml:"minor"`
}

// HostABIVersion returns the ABI version supported by this NSGo host.
func HostABIVersion() ABIVersion { return ABIVersion{Major: ABIMajor, Minor: ABIMinor} }

// String formats v as "major.minor".
func (v ABIVersion) String() string { return fmt.Sprintf("%d.%d", v.Major, v.Minor) }

// CompatibleWith reports whether an extension targeting v can load on a host
// supporting host: major versions must match and v.Minor must not exceed
// host.Minor.
func (v ABIVersion) CompatibleWith(host ABIVersion) bool {
	return v.Major == host.Major && v.Minor <= host.Minor
}

// Capability is a bitmask of API-surface gates governing which NSGo host
// callbacks an extension may invoke. Capability flags are NOT an OS sandbox and
// do not restrict direct operating-system syscalls, filesystem/network access,
// or memory reads performed by in-process native code.
type Capability uint64

const (
	CapNone        Capability = 0
	CapLog         Capability = 1 << 0
	CapEnginePost  Capability = 1 << 1
	CapHostService Capability = 1 << 2
	CapResources   Capability = 1 << 3
	CapAll         Capability = CapLog | CapEnginePost | CapHostService | CapResources
)

var capabilityNames = []struct {
	bit  Capability
	name string
}{
	{CapLog, "log"},
	{CapEnginePost, "engine_post"},
	{CapHostService, "host_service"},
	{CapResources, "resources"},
}

// ParseCapability parses a manifest capability name into its Capability bit.
func ParseCapability(name string) (Capability, error) {
	switch name {
	case "log":
		return CapLog, nil
	case "engine_post":
		return CapEnginePost, nil
	case "host_service":
		return CapHostService, nil
	case "resources":
		return CapResources, nil
	default:
		return CapNone, fmt.Errorf("%w: unknown capability %q", ErrInvalidManifest, name)
	}
}

// Has reports whether c contains all bits in want.
func (c Capability) Has(want Capability) bool { return c&want == want }

// Names returns the canonical names of the capabilities set in c.
func (c Capability) Names() []string {
	var out []string
	for _, entry := range capabilityNames {
		if c&entry.bit != 0 {
			out = append(out, entry.name)
		}
	}
	if unknown := c &^ CapAll; unknown != 0 {
		out = append(out, fmt.Sprintf("unknown(0x%x)", uint64(unknown)))
	}
	return out
}

// String formats c as a comma-separated list of capability names, or "none".
func (c Capability) String() string {
	names := c.Names()
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ",")
}

// LogLevel is the severity passed by an extension to host->log.
type LogLevel uint32

const (
	LogDebug LogLevel = 0
	LogInfo  LogLevel = 1
	LogWarn  LogLevel = 2
	LogError LogLevel = 3
)

// String returns the name of l.
func (l LogLevel) String() string {
	switch l {
	case LogDebug:
		return "debug"
	case LogInfo:
		return "info"
	case LogWarn:
		return "warn"
	case LogError:
		return "error"
	default:
		return fmt.Sprintf("level(%d)", uint32(l))
	}
}

// Status is a numeric status code exchanged across the C ABI boundary.
type Status int32

const (
	StatusOK             Status = 0
	StatusInvalidArg     Status = 1
	StatusABIMismatch    Status = 2
	StatusNotFound       Status = 3
	StatusCapability     Status = 4
	StatusInvalidHandle  Status = 5
	StatusInvalidState   Status = 6
	StatusCancelled      Status = 7
	StatusDisposed       Status = 8
	StatusBufferTooSmall Status = 9
	StatusBusy           Status = 10
	StatusUnsupported    Status = 11
	StatusInternal       Status = 12
	StatusExtensionError Status = 13
	StatusTimeout        Status = 14
)

// String returns the canonical ABI status name.
func (s Status) String() string {
	switch s {
	case StatusOK:
		return "ok"
	case StatusInvalidArg:
		return "invalid_arg"
	case StatusABIMismatch:
		return "abi_mismatch"
	case StatusNotFound:
		return "not_found"
	case StatusCapability:
		return "capability_denied"
	case StatusInvalidHandle:
		return "invalid_handle"
	case StatusInvalidState:
		return "invalid_state"
	case StatusCancelled:
		return "cancelled"
	case StatusDisposed:
		return "disposed"
	case StatusBufferTooSmall:
		return "buffer_too_small"
	case StatusBusy:
		return "busy"
	case StatusUnsupported:
		return "unsupported"
	case StatusInternal:
		return "internal"
	case StatusExtensionError:
		return "extension_error"
	case StatusTimeout:
		return "timeout"
	default:
		return fmt.Sprintf("status(%d)", int32(s))
	}
}

// Handle is an opaque, monotonic identifier owned by the host handle table.
// Zero (InvalidHandle) is never a valid handle.
type Handle uint64

// InvalidHandle is the zero handle sentinel.
const InvalidHandle Handle = 0

// Valid reports whether h is non-zero.
func (h Handle) Valid() bool { return h != InvalidHandle }

// Descriptor holds the validated metadata negotiated from a native extension's
// versioned entry point.
type Descriptor struct {
	ID                   string
	Name                 string
	Version              string
	ABI                  ABIVersion
	SafeUnload           bool
	RequiredCapabilities Capability
	OptionalCapabilities Capability
	GrantedCapabilities  Capability
}

// State is the lifecycle state of a loaded native extension.
type State int

const (
	StateLoaded State = iota
	StateInitialized
	StateActive
	StateDeactivated
	StateClosed
)

// String returns the name of s.
func (s State) String() string {
	switch s {
	case StateLoaded:
		return "loaded"
	case StateInitialized:
		return "initialized"
	case StateActive:
		return "active"
	case StateDeactivated:
		return "deactivated"
	case StateClosed:
		return "closed"
	default:
		return fmt.Sprintf("state(%d)", int(s))
	}
}

// LifecycleStatus summarizes an extension's current lifecycle and residency
// status. When Resident is true after StateClosed, the module's code image
// stays mapped in the process until application exit, so replacing or updating
// the module on disk requires restarting the host application (RestartRequired).
type LifecycleStatus struct {
	State           State
	Resident        bool
	Unloaded        bool
	RestartRequired bool
	CanUnload       bool
}

var (
	// ErrUnsupported is returned on non-desktop targets (iOS, tvOS, watchOS,
	// Android, Web, HarmonyOS, mini programs) where in-process native extensions
	// are not supported.
	ErrUnsupported = errors.New("nativeext: in-process native extensions are supported only on desktop targets")

	// ErrTargetUnsupported indicates a manifest has no binary for the current
	// desktop OS/architecture target.
	ErrTargetUnsupported = errors.New("nativeext: target not declared in manifest")

	// ErrABIMismatch indicates an incompatible ABI major/minor version or struct
	// layout size during manifest pre-check or runtime entry handshake.
	ErrABIMismatch = errors.New("nativeext: ABI version mismatch")

	// ErrInvalidManifest indicates a malformed or invalid YAML extension manifest.
	ErrInvalidManifest = errors.New("nativeext: invalid manifest")

	// ErrIntegrityFailed indicates SHA-256 or custom Verifier integrity checks
	// failed before loading native code.
	ErrIntegrityFailed = errors.New("nativeext: integrity verification failed")

	// ErrCapabilityDenied indicates an extension requires a host API capability
	// that the host did not grant.
	ErrCapabilityDenied = errors.New("nativeext: required capability denied")

	// ErrInvalidDescriptor indicates an extension's entry point returned a
	// malformed descriptor or one that conflicts with its manifest.
	ErrInvalidDescriptor = errors.New("nativeext: invalid extension descriptor")

	// ErrInvalidState indicates a lifecycle or invocation operation is not valid
	// in the extension's current state.
	ErrInvalidState = errors.New("nativeext: invalid lifecycle state")

	// ErrInvalidHandle indicates an opaque handle is zero, unknown, released, or
	// owned by another extension.
	ErrInvalidHandle = errors.New("nativeext: invalid handle")

	// ErrCancelled indicates a pending callback or host call was cancelled, for
	// example by deactivation.
	ErrCancelled = errors.New("nativeext: operation cancelled")

	// ErrDisposed indicates the host or its core.Scope has been disposed.
	ErrDisposed = errors.New("nativeext: host disposed")

	// ErrNotFound indicates a requested service, method, symbol, or task does
	// not exist.
	ErrNotFound = errors.New("nativeext: not found")

	// ErrBufferTooSmall indicates an output buffer could not hold the response.
	ErrBufferTooSmall = errors.New("nativeext: output buffer too small")

	// ErrBusy indicates an operation could not proceed because the resource is
	// currently busy.
	ErrBusy = errors.New("nativeext: busy")

	// ErrTimeout indicates a synchronous cross-thread host invocation exceeded
	// HostOptions.SyncInvokeTimeout (for example due to an engine wait cycle).
	ErrTimeout = errors.New("nativeext: operation timed out")
)

// ABIMismatchError describes an ABI version or struct size negotiation failure.
type ABIMismatchError struct {
	Host      ABIVersion
	Extension ABIVersion
	Detail    string
}

func (e *ABIMismatchError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("nativeext: ABI mismatch (host %s, extension %s): %s", e.Host, e.Extension, e.Detail)
	}
	return fmt.Sprintf("nativeext: ABI mismatch (host %s, extension %s)", e.Host, e.Extension)
}

func (e *ABIMismatchError) Unwrap() error { return ErrABIMismatch }

// TargetMismatchError describes a manifest missing an artifact for the host's
// current desktop target.
type TargetMismatchError struct {
	Target    string
	Available []string
}

func (e *TargetMismatchError) Error() string {
	if len(e.Available) == 0 {
		return fmt.Sprintf("nativeext: target %q is not available in manifest", e.Target)
	}
	return fmt.Sprintf("nativeext: target %q is not available in manifest (declared: %s)", e.Target, strings.Join(e.Available, ", "))
}

func (e *TargetMismatchError) Unwrap() error { return ErrTargetUnsupported }

// IntegrityError describes a digest or verifier failure before loading native code.
type IntegrityError struct {
	Path     string
	Expected string
	Actual   string
	Cause    error
}

func (e *IntegrityError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("nativeext: integrity check failed for %s: %v", e.Path, e.Cause)
	}
	if e.Expected != "" && e.Actual != "" {
		return fmt.Sprintf("nativeext: sha256 mismatch for %s: got %s, want %s", e.Path, e.Actual, e.Expected)
	}
	return fmt.Sprintf("nativeext: integrity check failed for %s", e.Path)
}

func (e *IntegrityError) Unwrap() error {
	if e.Cause != nil {
		return errors.Join(ErrIntegrityFailed, e.Cause)
	}
	return ErrIntegrityFailed
}

// CapabilityError describes missing required host API capabilities.
type CapabilityError struct {
	Required Capability
	Granted  Capability
	Missing  Capability
}

func (e *CapabilityError) Error() string {
	return fmt.Sprintf("nativeext: required capabilities denied: missing %s (required %s, granted %s)", e.Missing, e.Required, e.Granted)
}

func (e *CapabilityError) Unwrap() error { return ErrCapabilityDenied }

// StatusError wraps a non-OK C ABI status returned by an extension or host call.
type StatusError struct {
	Op     string
	Status Status
}

func (e *StatusError) Error() string {
	if e.Op != "" {
		return fmt.Sprintf("nativeext: %s failed with ABI status %s (%d)", e.Op, e.Status, int32(e.Status))
	}
	return fmt.Sprintf("nativeext: ABI status %s (%d)", e.Status, int32(e.Status))
}

func (e *StatusError) Unwrap() error {
	switch e.Status {
	case StatusABIMismatch:
		return ErrABIMismatch
	case StatusNotFound:
		return ErrNotFound
	case StatusCapability:
		return ErrCapabilityDenied
	case StatusInvalidHandle:
		return ErrInvalidHandle
	case StatusInvalidState:
		return ErrInvalidState
	case StatusCancelled:
		return ErrCancelled
	case StatusDisposed:
		return ErrDisposed
	case StatusBufferTooSmall:
		return ErrBufferTooSmall
	case StatusBusy:
		return ErrBusy
	case StatusUnsupported:
		return ErrUnsupported
	case StatusTimeout:
		return ErrTimeout
	default:
		return nil
	}
}

func statusFromError(err error) Status {
	if err == nil {
		return StatusOK
	}
	if se, ok := errors.AsType[*StatusError](err); ok {
		return se.Status
	}
	switch {
	case errors.Is(err, ErrABIMismatch):
		return StatusABIMismatch
	case errors.Is(err, ErrNotFound):
		return StatusNotFound
	case errors.Is(err, ErrCapabilityDenied):
		return StatusCapability
	case errors.Is(err, ErrInvalidHandle):
		return StatusInvalidHandle
	case errors.Is(err, ErrInvalidState):
		return StatusInvalidState
	case errors.Is(err, ErrCancelled):
		return StatusCancelled
	case errors.Is(err, ErrDisposed):
		return StatusDisposed
	case errors.Is(err, ErrBufferTooSmall):
		return StatusBufferTooSmall
	case errors.Is(err, ErrBusy):
		return StatusBusy
	case errors.Is(err, ErrUnsupported):
		return StatusUnsupported
	case errors.Is(err, ErrTimeout) || errors.Is(err, context.DeadlineExceeded):
		return StatusTimeout
	default:
		return StatusExtensionError
	}
}
