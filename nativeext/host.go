package nativeext

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/core"
)

// Scheduler schedules work on the NSGo engine goroutine. NewHost wires this to
// core.Scope.Post and core.Scope.Disposed; tests may supply a custom Scheduler
// through HostOptions.Scheduler.
type Scheduler interface {
	Post(fn func()) bool
	Disposed() bool
}

type scopeScheduler struct {
	cx *core.Scope
}

func (s *scopeScheduler) Post(fn func()) bool {
	if s.cx.Disposed() {
		return false
	}
	s.cx.Post(fn)
	return true
}

func (s *scopeScheduler) Disposed() bool {
	return s.cx.Disposed()
}

// LogHandler receives log messages emitted by extensions through host->log.
type LogHandler func(extensionID string, level LogLevel, message string)

// HostOptions configures a desktop native extension Host.
type HostOptions struct {
	// Scheduler overrides the engine goroutine scheduler. When nil, NewHost
	// schedules callbacks on cx via core.Scope.Post.
	Scheduler Scheduler

	// Log receives extension log messages. When nil, log calls succeed and are
	// discarded.
	Log LogHandler

	// Verifier is run on every loaded module before opening the native library,
	// unless LoadOptions.Verifier overrides it.
	Verifier Verifier

	// AllowUnload permits closing native libraries with dlclose / FreeLibrary
	// when both LoadOptions.AllowUnload (or manifest unload_policy: allow_unload)
	// and the extension's NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD flag agree. Default
	// false keeps closed modules resident until application exit.
	AllowUnload bool
}

// LoadOptions configures verification, capability policy, and unload policy for
// a single extension load.
type LoadOptions struct {
	// AllowedCapabilities bounds the NSGo host API capabilities the extension
	// may use. Zero defaults to CapAll unless RestrictCapabilities is true.
	AllowedCapabilities Capability

	// RestrictCapabilities treats AllowedCapabilities == 0 as CapNone instead of
	// defaulting to CapAll.
	RestrictCapabilities bool

	// SHA256 is the expected hex SHA-256 digest when loading a binary directly
	// via LoadBinary (or overriding a manifest target that omits sha256).
	SHA256 string

	// EntrySymbol overrides the exported versioned entry symbol (defaults to
	// manifest.Entry or DefaultEntrySymbol).
	EntrySymbol string

	// Verifier validates the target module before dlopen / LoadLibraryExW.
	// When nil, HostOptions.Verifier is used.
	Verifier Verifier

	// AllowUnverified permits loading a binary without a SHA-256 digest or
	// Verifier. Leave false in production; intended for local development and
	// tests.
	AllowUnverified bool

	// AllowUnload permits dlclose / FreeLibrary on Close when the host, manifest
	// (if present), and extension descriptor all permit unloading.
	AllowUnload bool
}

func (o LoadOptions) effectiveAllowedCapabilities() Capability {
	if o.AllowedCapabilities == CapNone && !o.RestrictCapabilities {
		return CapAll
	}
	return o.AllowedCapabilities & CapAll
}

// ServiceOptions configures a host-defined extension point registered via
// Host.RegisterService.
type ServiceOptions struct {
	// ThreadSafe runs the handler directly on the calling OS thread instead of
	// marshaling it onto the NSGo engine goroutine. Leave false for any handler
	// that touches reactive signals, UI contributions, or other engine-owned state.
	ThreadSafe bool
}

// ServiceRequest carries the decoded input passed by an extension to
// host->invoke_host. Payload is an independent Go copy owned by the handler.
type ServiceRequest struct {
	ExtensionID string
	Service     string
	Method      string
	Payload     []byte
	HasCallback bool
}

// ServiceContext provides handle binding helpers to a ServiceHandler during a
// host->invoke_host call.
type ServiceContext struct {
	ext       *Extension
	cbFn      uintptr
	relFn     uintptr
	userData  uintptr
	outHandle *Handle
	bound     bool
}

// BindHandle allocates an opaque resource Handle owned by the calling extension
// and returns it together with a safe *Callback wrapper (non-nil when the
// extension supplied a callback pointer). onRelease runs when the extension
// releases the handle or is deactivated/closed.
//
// BindHandle may be called at most once per ServiceHandler invocation; the
// resulting Handle is written to nsgo_nativeext_invoke_v1.out_handle.
func (c *ServiceContext) BindHandle(onRelease func()) (Handle, *Callback, error) {
	if c == nil || c.ext == nil {
		return InvalidHandle, nil, ErrInvalidState
	}
	if c.bound {
		return InvalidHandle, nil, fmt.Errorf("%w: handle already bound for this request", ErrInvalidState)
	}
	h, cb, err := c.ext.bindResource(0, c.cbFn, c.relFn, c.userData, onRelease)
	if err != nil {
		return InvalidHandle, nil, err
	}
	c.bound = true
	if c.outHandle != nil {
		*c.outHandle = h
	}
	return h, cb, nil
}

// ServiceHandler handles a host->invoke_host request for a registered service
// and method. Returning a non-nil error translates into a C ABI status code.
type ServiceHandler func(ctx *ServiceContext, req ServiceRequest) ([]byte, error)

type registeredService struct {
	handler ServiceHandler
	opts    ServiceOptions
}

type serviceKey struct {
	service string
	method  string
}

// Host manages loaded desktop native extensions, host-defined extension points,
// and engine-goroutine callback scheduling for one NSGo application scope.
type Host struct {
	scheduler Scheduler
	opts      HostOptions

	mu            sync.RWMutex
	services      map[serviceKey]registeredService
	extensions    []*Extension
	closed        bool
	disposed      atomic.Bool
	disposedCh    chan struct{}
	disposedOnce  sync.Once
	restartNeeded atomic.Bool
	engineTID     atomic.Uint64
}

// NewHost creates a desktop native extension host bound to cx. Engine-bound
// callbacks and extension lifecycle hooks run on cx's engine goroutine via
// core.Scope.Post, and disposing cx automatically deactivates and closes every
// loaded extension.
//
// When opts.Scheduler is provided, cx may be nil (useful for standalone tests).
func NewHost(cx *core.Scope, opts HostOptions) *Host {
	sched := opts.Scheduler
	if sched == nil {
		if cx == nil {
			panic("nativeext.NewHost: cx or HostOptions.Scheduler is required")
		}
		sched = &scopeScheduler{cx: cx}
	}
	h := &Host{
		scheduler:  sched,
		opts:       opts,
		services:   make(map[serviceKey]registeredService),
		disposedCh: make(chan struct{}),
	}
	if cx != nil {
		cx.Cleanup(func() {
			_ = h.dispose()
		})
	}
	return h
}

// RegisterService exposes a host-defined extension point under service and
// method. Extensions granted CapHostService can invoke it through
// host->invoke_host.
func (h *Host) RegisterService(service, method string, opts ServiceOptions, handler ServiceHandler) error {
	if strings.TrimSpace(service) == "" || strings.TrimSpace(method) == "" {
		return fmt.Errorf("nativeext: service and method must be non-empty")
	}
	if handler == nil {
		return fmt.Errorf("nativeext: service handler must not be nil")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.isDisposed() {
		return ErrDisposed
	}
	h.services[serviceKey{service: service, method: method}] = registeredService{
		handler: handler,
		opts:    opts,
	}
	return nil
}

// UnregisterService removes a previously registered host service method.
func (h *Host) UnregisterService(service, method string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.services, serviceKey{service: service, method: method})
}

func (h *Host) lookupService(service, method string) (registeredService, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	s, ok := h.services[serviceKey{service: service, method: method}]
	return s, ok
}

func (h *Host) isDisposed() bool {
	if h.disposed.Load() {
		return true
	}
	if h.scheduler != nil && h.scheduler.Disposed() {
		h.markDisposed()
		return true
	}
	return false
}

func (h *Host) markDisposed() {
	h.disposed.Store(true)
	h.disposedOnce.Do(func() {
		close(h.disposedCh)
	})
}

// RestartRequired reports whether any closed extension could not be safely
// unloaded and remains resident in the process until application exit.
func (h *Host) RestartRequired() bool {
	return h.restartNeeded.Load()
}

// Extensions returns a snapshot of currently managed extensions in load order.
func (h *Host) Extensions() []*Extension {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return slices.Clone(h.extensions)
}

// LoadManifest reads a YAML extension manifest, performs platform, ABI,
// capability, and integrity pre-checks, loads the target native library, and
// completes the versioned ABI handshake without calling initialize yet.
func (h *Host) LoadManifest(ctx context.Context, manifestPath string, opts LoadOptions) (*Extension, error) {
	if !Supported {
		return nil, ErrUnsupported
	}
	m, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	return h.LoadWithManifest(ctx, m, opts)
}

// LoadWithManifest validates m, verifies the current desktop target's module
// integrity before executing native code, opens the library, and runs the
// versioned ABI handshake.
func (h *Host) LoadWithManifest(ctx context.Context, m *Manifest, opts LoadOptions) (*Extension, error) {
	if !Supported {
		return nil, ErrUnsupported
	}
	if h.isDisposed() {
		return nil, ErrDisposed
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	target, format, ok := CurrentTarget()
	if !ok {
		return nil, ErrUnsupported
	}
	if !m.ABI.CompatibleWith(HostABIVersion()) {
		return nil, &ABIMismatchError{
			Host:      HostABIVersion(),
			Extension: m.ABI,
			Detail:    "manifest ABI is incompatible with host before loading binary",
		}
	}
	reqCaps, err := m.RequiredCapabilities()
	if err != nil {
		return nil, err
	}
	allowed := opts.effectiveAllowedCapabilities()
	if missing := reqCaps &^ allowed; missing != 0 {
		return nil, &CapabilityError{
			Required: reqCaps,
			Granted:  allowed,
			Missing:  missing,
		}
	}
	art, binaryPath, err := m.ResolveTarget(target)
	if err != nil {
		return nil, err
	}
	sha := art.SHA256
	if opts.SHA256 != "" {
		sha = opts.SHA256
	}
	entry := m.Entry
	if opts.EntrySymbol != "" {
		entry = opts.EntrySymbol
	}
	allowUnload := h.opts.AllowUnload && opts.AllowUnload && m.UnloadPolicy == UnloadAllow
	return h.loadNative(ctx, loadSpec{
		manifest:    m,
		target:      target,
		format:      format,
		binaryPath:  binaryPath,
		entrySymbol: entry,
		sha256:      sha,
		signature:   art.Signature,
		allowedCaps: allowed,
		verifier:    opts.Verifier,
		allowUnver:  opts.AllowUnverified,
		allowUnload: allowUnload,
	})
}

// LoadBinary loads a compiled native extension binary directly without a
// manifest file. Unless LoadOptions.AllowUnverified is true, either
// LoadOptions.SHA256 or a Verifier (on LoadOptions or HostOptions) is required
// before native code is opened.
func (h *Host) LoadBinary(ctx context.Context, binaryPath string, opts LoadOptions) (*Extension, error) {
	if !Supported {
		return nil, ErrUnsupported
	}
	if h.isDisposed() {
		return nil, ErrDisposed
	}
	target, format, ok := CurrentTarget()
	if !ok {
		return nil, ErrUnsupported
	}
	abs, err := filepath.Abs(binaryPath)
	if err != nil {
		return nil, err
	}
	entry := opts.EntrySymbol
	if entry == "" {
		entry = DefaultEntrySymbol
	}
	return h.loadNative(ctx, loadSpec{
		target:      target,
		format:      format,
		binaryPath:  abs,
		entrySymbol: entry,
		sha256:      opts.SHA256,
		allowedCaps: opts.effectiveAllowedCapabilities(),
		verifier:    opts.Verifier,
		allowUnver:  opts.AllowUnverified,
		allowUnload: h.opts.AllowUnload && opts.AllowUnload,
	})
}

type loadSpec struct {
	manifest    *Manifest
	target      string
	format      ModuleFormat
	binaryPath  string
	entrySymbol string
	sha256      string
	signature   string
	allowedCaps Capability
	verifier    Verifier
	allowUnver  bool
	allowUnload bool
}

func (h *Host) verifyBeforeLoad(ctx context.Context, spec loadSpec) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	verifier := spec.verifier
	if verifier == nil {
		verifier = h.opts.Verifier
	}
	if spec.sha256 == "" && verifier == nil && !spec.allowUnver {
		return "", &IntegrityError{
			Path:  spec.binaryPath,
			Cause: errors.New("sha256 digest or Verifier is required before loading native code"),
		}
	}
	var actualSHA string
	var err error
	if spec.sha256 != "" {
		actualSHA, err = VerifyFileSHA256(spec.binaryPath, spec.sha256)
		if err != nil {
			return "", err
		}
	} else {
		actualSHA, err = FileSHA256(spec.binaryPath)
		if err != nil {
			return "", &IntegrityError{Path: spec.binaryPath, Cause: err}
		}
	}
	if verifier != nil {
		info := VerificationInfo{
			Manifest:  spec.manifest,
			Target:    spec.target,
			Format:    spec.format,
			Path:      spec.binaryPath,
			SHA256:    actualSHA,
			Signature: spec.signature,
		}
		if err := verifier(ctx, info); err != nil {
			return "", &IntegrityError{Path: spec.binaryPath, Actual: actualSHA, Cause: err}
		}
	}
	return actualSHA, nil
}

// Close deactivates and closes every extension managed by h in reverse load
// order. Calling Close more than once is safe.
func (h *Host) Close() error {
	return h.shutdown(StatusCancelled)
}

func (h *Host) dispose() error {
	h.markDisposed()
	return h.shutdown(StatusDisposed)
}

func (h *Host) shutdown(drainStatus Status) error {
	h.mu.Lock()
	h.closed = true
	exts := slices.Clone(h.extensions)
	h.mu.Unlock()

	var errs []error
	for _, ext := range slices.Backward(exts) {
		if err := ext.closeWithStatus(drainStatus); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (h *Host) trackExtension(ext *Extension) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.extensions = append(h.extensions, ext)
}

type postedTask struct {
	id       uint64
	fn       uintptr
	userData uintptr
}

type resourceEntry struct {
	handle    Handle
	kind      uint32
	callback  uintptr
	release   uintptr
	userData  uintptr
	onRelease func()
	released  atomic.Bool
}

// Callback wraps a native extension callback registered against a host
// extension point (such as a command or UI action) through ServiceContext.BindHandle.
type Callback struct {
	ext    *Extension
	handle Handle
}

// Handle returns the opaque host handle backing cb.
func (cb *Callback) Handle() Handle {
	if cb == nil {
		return InvalidHandle
	}
	return cb.handle
}

// Invoke calls the extension's registered callback with input bytes and returns
// a Go-owned copy of the extension's output bytes. Returns ErrInvalidHandle or
// ErrInvalidState if the handle was released or the extension is no longer
// active.
func (cb *Callback) Invoke(input []byte) ([]byte, error) {
	if cb == nil || cb.ext == nil || !cb.handle.Valid() {
		return nil, ErrInvalidHandle
	}
	return cb.ext.invokeResourceCallback(cb.handle, input)
}

// Extension represents a single loaded desktop native extension module.
type Extension struct {
	host       *Host
	manifest   *Manifest
	binaryPath string
	sha256     string
	desc       Descriptor
	hostHandle Handle

	// Native library handle and resolved descriptor function pointers.
	lib        uintptr
	fnInit     uintptr
	fnActivate uintptr
	fnDeact    uintptr
	fnDestroy  uintptr
	fnInvoke   uintptr

	allowUnload bool

	mu            sync.Mutex
	state         State
	activating    bool
	deactivating  bool
	resident      bool
	unloaded      bool
	initialized   bool
	instance      Handle
	activeDone    chan struct{}
	pendingTasks  map[uint64]*postedTask
	taskOrder     []uint64
	nextTaskID    atomic.Uint64
	resources     map[Handle]*resourceEntry
	resourceOrder []Handle

	native nativeExtensionState
}

// Descriptor returns the validated extension descriptor negotiated during Load.
func (e *Extension) Descriptor() Descriptor { return e.desc }

// Manifest returns the manifest used to load e, or nil if loaded via LoadBinary.
func (e *Extension) Manifest() *Manifest { return e.manifest }

// BinaryPath returns the resolved absolute path of the loaded native module.
func (e *Extension) BinaryPath() string { return e.binaryPath }

// SHA256 returns the verified lowercase hex SHA-256 digest of the loaded module.
func (e *Extension) SHA256() string { return e.sha256 }

// HostHandle returns the opaque handle assigned to e in the host handle table.
func (e *Extension) HostHandle() Handle { return e.hostHandle }

// Status returns e's current lifecycle and residency status.
func (e *Extension) Status() LifecycleStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	canUnload := e.allowUnload && e.desc.SafeUnload
	return LifecycleStatus{
		State:           e.state,
		Resident:        e.resident,
		Unloaded:        e.unloaded,
		RestartRequired: e.state == StateClosed && e.resident,
		CanUnload:       canUnload,
	}
}

// Initialize invokes the extension's initialize entry point with optional
// configuration bytes, transitioning from StateLoaded to StateInitialized.
func (e *Extension) Initialize(config []byte) error {
	return e.initializeNative(config)
}

// Activate invokes the extension's activate entry point, transitioning from
// StateInitialized or StateDeactivated to StateActive.
func (e *Extension) Activate() error {
	return e.activateNative()
}

// Deactivate transitions e from StateActive to StateDeactivated, runs the
// extension's deactivate callback, cancels and drains pending engine tasks, and
// releases all handles bound during activation. Calling Deactivate on an already
// deactivated extension is a no-op.
func (e *Extension) Deactivate() error {
	return e.deactivateWithStatus(StatusCancelled)
}

// Close deactivates e if active, calls its destroy callback if initialized,
// permanently invalidates its host handle, and unloads the native module only
// if host policy, manifest policy, and extension flags all permit safe
// unloading. Otherwise the module remains resident until application exit and
// Status().RestartRequired reports true.
func (e *Extension) Close() error {
	return e.closeWithStatus(StatusCancelled)
}

// Invoke calls the extension's optional descriptor.invoke method directly while
// e is in StateActive, returning a Go-owned copy of the output bytes.
func (e *Extension) Invoke(method string, input []byte) ([]byte, error) {
	return e.invokeDirectNative(method, input)
}
