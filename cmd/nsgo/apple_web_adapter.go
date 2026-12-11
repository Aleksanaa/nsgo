// Bounded opt-in adapter and structured diagnostics for private App Store
// Connect and Apple Developer Portal web-session endpoints.

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const (
	// appleWebDisableEnv disables all undocumented/private Apple web-session
	// endpoints when set to a truthy value ("1", "true", "yes", "on").
	// Official public App Store Connect API publish paths remain completely unaffected.
	appleWebDisableEnv = "NSGO_DISABLE_APPLE_WEB_SESSION"

	appleWebConnectFallbackURL = "https://appstoreconnect.apple.com"
)

// appleWebDiagnosticKind classifies failures from undocumented/private Apple
// web-session endpoints so callers and CI output can distinguish disabled state,
// session expiry, 2FA flow drift, missing headers, and response schema drift.
type appleWebDiagnosticKind string

const (
	appleWebDiagnosticDisabled       appleWebDiagnosticKind = "disabled"
	appleWebDiagnosticSessionExpired appleWebDiagnosticKind = "session_expired"
	appleWebDiagnosticTwoFactorDrift appleWebDiagnosticKind = "two_factor_drift"
	appleWebDiagnosticHeaderDrift    appleWebDiagnosticKind = "header_drift"
	appleWebDiagnosticSchemaDrift    appleWebDiagnosticKind = "schema_drift"
)

var (
	errAppleWebSessionDisabled = errors.New("private Apple web-session endpoints are disabled")
	errAppleWebTwoFactorDrift  = errors.New("Apple two-factor authentication flow changed or returned an unexpected challenge")
	errAppleWebSchemaDrift     = errors.New("private Apple web endpoint returned an unexpected response")
)

// appleWebDiagnosticError wraps private Apple web-session failures with
// actionable guidance and fallback instructions without exposing raw HTML or
// credential material.
type appleWebDiagnosticError struct {
	Kind       appleWebDiagnosticKind
	Endpoint   string
	HTTPStatus int
	Detail     string
	Fallback   string
	errs       []error
}

func (e *appleWebDiagnosticError) Error() string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	switch e.Kind {
	case appleWebDiagnosticDisabled:
		b.WriteString("private Apple web-session endpoints are disabled")
	case appleWebDiagnosticSessionExpired:
		b.WriteString("cached Apple web session expired")
	case appleWebDiagnosticTwoFactorDrift:
		b.WriteString("Apple two-factor authentication flow changed or returned an unexpected challenge")
	case appleWebDiagnosticHeaderDrift:
		b.WriteString("private Apple web endpoint omitted expected headers")
	case appleWebDiagnosticSchemaDrift:
		b.WriteString("private Apple web endpoint returned an unexpected response")
	default:
		b.WriteString("private Apple web-session request failed")
	}
	if ep := strings.TrimSpace(e.Endpoint); ep != "" {
		fmt.Fprintf(&b, " (%s)", ep)
	}
	if e.HTTPStatus > 0 {
		fmt.Fprintf(&b, " [HTTP %d]", e.HTTPStatus)
	}
	if d := strings.TrimSpace(e.Detail); d != "" {
		fmt.Fprintf(&b, ": %s", d)
	}
	if fb := strings.TrimSpace(e.Fallback); fb != "" {
		fmt.Fprintf(&b, "; %s", fb)
	}
	return b.String()
}

func (e *appleWebDiagnosticError) Unwrap() []error {
	if e == nil {
		return nil
	}
	return e.errs
}

func newAppleWebDisabledError(operation, detail string) *appleWebDiagnosticError {
	if strings.TrimSpace(detail) == "" {
		detail = appleWebDisableEnv + " is set"
	}
	return &appleWebDiagnosticError{
		Kind:     appleWebDiagnosticDisabled,
		Endpoint: operation,
		Detail:   detail,
		Fallback: fmt.Sprintf("unset %s to opt in, or complete this step in App Store Connect (%s) or use official App Store Connect API commands", appleWebDisableEnv, appleWebConnectFallbackURL),
		errs:     []error{errAppleWebSessionDisabled},
	}
}

func newAppleWebSessionExpiredError(endpoint string, status int, detail string, cause error) *appleWebDiagnosticError {
	errs := []error{errAppleWebSessionExpired}
	if cause != nil && !errors.Is(cause, errAppleWebSessionExpired) {
		errs = append(errs, cause)
	}
	return &appleWebDiagnosticError{
		Kind:       appleWebDiagnosticSessionExpired,
		Endpoint:   endpoint,
		HTTPStatus: status,
		Detail:     detail,
		Fallback:   fmt.Sprintf("sign in again with 'nsgo publish apple login', or complete this step in App Store Connect (%s) (official App Store Connect API publish commands are unaffected)", appleWebConnectFallbackURL),
		errs:       errs,
	}
}

func newAppleWebTwoFactorDriftError(endpoint string, status int, detail string, cause error) *appleWebDiagnosticError {
	errs := []error{errAppleWebTwoFactorDrift}
	if cause != nil && !errors.Is(cause, errAppleWebTwoFactorDrift) {
		errs = append(errs, cause)
	}
	return &appleWebDiagnosticError{
		Kind:       appleWebDiagnosticTwoFactorDrift,
		Endpoint:   endpoint,
		HTTPStatus: status,
		Detail:     detail,
		Fallback:   fmt.Sprintf("Apple's private sign-in or 2FA flow may have changed; sign in via App Store Connect in a browser (%s) or use official App Store Connect API commands where supported", appleWebConnectFallbackURL),
		errs:       errs,
	}
}

func newAppleWebHeaderDriftError(endpoint string, status int, detail string, cause error) *appleWebDiagnosticError {
	errs := []error{errAppleWebTwoFactorDrift}
	if cause != nil && !errors.Is(cause, errAppleWebTwoFactorDrift) {
		errs = append(errs, cause)
	}
	return &appleWebDiagnosticError{
		Kind:       appleWebDiagnosticHeaderDrift,
		Endpoint:   endpoint,
		HTTPStatus: status,
		Detail:     detail,
		Fallback:   fmt.Sprintf("Apple's private web protocol may have changed; complete this step in App Store Connect (%s) or use official App Store Connect API commands where supported", appleWebConnectFallbackURL),
		errs:       errs,
	}
}

func newAppleWebSchemaDriftError(endpoint string, status int, detail string, cause error) *appleWebDiagnosticError {
	errs := []error{errAppleWebSchemaDrift}
	if cause != nil && !errors.Is(cause, errAppleWebSchemaDrift) {
		errs = append(errs, cause)
	}
	return &appleWebDiagnosticError{
		Kind:       appleWebDiagnosticSchemaDrift,
		Endpoint:   endpoint,
		HTTPStatus: status,
		Detail:     detail,
		Fallback:   fmt.Sprintf("Apple's private web response schema may have changed; complete this step in App Store Connect (%s) or use official App Store Connect API commands where supported", appleWebConnectFallbackURL),
		errs:       errs,
	}
}

// isAppleWebSessionDisabled reports whether private Apple web-session endpoints
// have been explicitly disabled via NSGO_DISABLE_APPLE_WEB_SESSION.
func isAppleWebSessionDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(appleWebDisableEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// isAppleWebHTMLResponse reports whether a response expected to carry JSON
// instead returned an HTML page (for example, an Apple login wall or error page).
func isAppleWebHTMLResponse(resp *http.Response, body []byte) bool {
	if resp != nil {
		ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type")))
		if strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml") {
			return true
		}
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '<' {
		return false
	}
	prefix := strings.ToLower(string(trimmed[:min(len(trimmed), 64)]))
	return strings.HasPrefix(prefix, "<!doctype html") ||
		strings.HasPrefix(prefix, "<html") ||
		strings.HasPrefix(prefix, "<head") ||
		strings.HasPrefix(prefix, "<body") ||
		strings.HasPrefix(prefix, "<!--")
}

// appleWebClientRequest describes an opt-in request to open a private Apple
// web-session client for a specific subcommand or flag.
type appleWebClientRequest struct {
	AppleID           string
	Provider          string
	RefuseSwitchUnder string
	Options           appleWebClientOptions
}

// appleWebSessionAdapter isolates all private App Store Connect (Iris, Olympus,
// Sandbox v2) and Apple Developer Portal web-session endpoints behind a single
// bounded, opt-in interface. Official public App Store Connect API publish
// paths never require this adapter.
type appleWebSessionAdapter interface {
	Enabled() bool
	Login(ctx context.Context, creds appleWebLoginCredentials, opts appleWebClientOptions) (*appleWebAuthSession, error)
	PrepareTwoFactor(ctx context.Context, session *appleWebAuthSession) (*appleWebTwoFactorChallenge, error)
	SubmitTwoFactorCode(ctx context.Context, session *appleWebAuthSession, code string) error
	SelectProvider(ctx context.Context, session *appleWebAuthSession, selection appleWebProviderSelection) error
	LoadSession(ctx context.Context, appleID string, opts appleWebClientOptions) (*appleWebAuthSession, error)
	SaveSession(ctx context.Context, session *appleWebAuthSession) error
	ClearSession(ctx context.Context, appleID string) (bool, error)
	OpenClient(ctx context.Context, req appleWebClientRequest) (*appleWebClient, *appleWebAuthSession, error)
}

// resolveAppleWebAdapter returns the active adapter for opts: an injected test
// or caller adapter if present, a disabled adapter when NSGO_DISABLE_APPLE_WEB_SESSION
// is set, or the standard production adapter otherwise.
func resolveAppleWebAdapter(opts appleWebClientOptions) appleWebSessionAdapter {
	if opts.adapter != nil {
		return opts.adapter
	}
	if isAppleWebSessionDisabled() {
		return disabledAppleWebSessionAdapter{reason: appleWebDisableEnv + " is set"}
	}
	return stdAppleWebSessionAdapter{}
}

// disabledAppleWebSessionAdapter blocks all network/session access to private
// Apple web endpoints while still permitting ClearSession so cached credentials
// can always be revoked locally.
type disabledAppleWebSessionAdapter struct {
	reason string
}

func (disabledAppleWebSessionAdapter) Enabled() bool { return false }

func (a disabledAppleWebSessionAdapter) err(op string) error {
	return newAppleWebDisabledError(op, a.reason)
}

func (a disabledAppleWebSessionAdapter) Login(context.Context, appleWebLoginCredentials, appleWebClientOptions) (*appleWebAuthSession, error) {
	return nil, a.err("login")
}

func (a disabledAppleWebSessionAdapter) PrepareTwoFactor(context.Context, *appleWebAuthSession) (*appleWebTwoFactorChallenge, error) {
	return nil, a.err("two-factor challenge")
}

func (a disabledAppleWebSessionAdapter) SubmitTwoFactorCode(context.Context, *appleWebAuthSession, string) error {
	return a.err("two-factor verification")
}

func (a disabledAppleWebSessionAdapter) SelectProvider(context.Context, *appleWebAuthSession, appleWebProviderSelection) error {
	return a.err("provider selection")
}

func (a disabledAppleWebSessionAdapter) LoadSession(context.Context, string, appleWebClientOptions) (*appleWebAuthSession, error) {
	return nil, a.err("load cached session")
}

func (a disabledAppleWebSessionAdapter) SaveSession(context.Context, *appleWebAuthSession) error {
	return a.err("save session")
}

func (disabledAppleWebSessionAdapter) ClearSession(ctx context.Context, appleID string) (bool, error) {
	return clearAppleWebSession(ctx, appleID)
}

func (a disabledAppleWebSessionAdapter) OpenClient(context.Context, appleWebClientRequest) (*appleWebClient, *appleWebAuthSession, error) {
	return nil, nil, a.err("open private web client")
}

// stdAppleWebSessionAdapter is the default implementation backed by
// apple_web_session.go.
type stdAppleWebSessionAdapter struct{}

func (stdAppleWebSessionAdapter) Enabled() bool { return !isAppleWebSessionDisabled() }

func (a stdAppleWebSessionAdapter) Login(ctx context.Context, creds appleWebLoginCredentials, opts appleWebClientOptions) (*appleWebAuthSession, error) {
	if !a.Enabled() {
		return nil, newAppleWebDisabledError("login", appleWebDisableEnv+" is set")
	}
	return appleWebLoginDirect(ctx, creds, opts)
}

func (a stdAppleWebSessionAdapter) PrepareTwoFactor(ctx context.Context, session *appleWebAuthSession) (*appleWebTwoFactorChallenge, error) {
	if !a.Enabled() {
		return nil, newAppleWebDisabledError("two-factor challenge", appleWebDisableEnv+" is set")
	}
	return appleWebPrepareTwoFactorDirect(ctx, session)
}

func (a stdAppleWebSessionAdapter) SubmitTwoFactorCode(ctx context.Context, session *appleWebAuthSession, code string) error {
	if !a.Enabled() {
		return newAppleWebDisabledError("two-factor verification", appleWebDisableEnv+" is set")
	}
	return appleWebSubmitTwoFactorCodeDirect(ctx, session, code)
}

func (a stdAppleWebSessionAdapter) SelectProvider(ctx context.Context, session *appleWebAuthSession, selection appleWebProviderSelection) error {
	if !a.Enabled() {
		return newAppleWebDisabledError("provider selection", appleWebDisableEnv+" is set")
	}
	return appleWebSelectProviderDirect(ctx, session, selection)
}

func (a stdAppleWebSessionAdapter) LoadSession(ctx context.Context, appleID string, opts appleWebClientOptions) (*appleWebAuthSession, error) {
	if !a.Enabled() {
		return nil, newAppleWebDisabledError("load cached session", appleWebDisableEnv+" is set")
	}
	return loadAppleWebSessionDirect(ctx, appleID, opts)
}

func (a stdAppleWebSessionAdapter) SaveSession(ctx context.Context, session *appleWebAuthSession) error {
	return saveAppleWebAuthSession(ctx, session)
}

func (stdAppleWebSessionAdapter) ClearSession(ctx context.Context, appleID string) (bool, error) {
	return clearAppleWebSession(ctx, appleID)
}

func (a stdAppleWebSessionAdapter) OpenClient(ctx context.Context, req appleWebClientRequest) (*appleWebClient, *appleWebAuthSession, error) {
	if !a.Enabled() {
		return nil, nil, newAppleWebDisabledError("open private web client", appleWebDisableEnv+" is set")
	}
	session, err := a.LoadSession(ctx, req.AppleID, req.Options)
	if err != nil {
		return nil, nil, formatAppleWebSessionRequiredError(err)
	}
	provRaw := strings.TrimSpace(req.Provider)
	if provRaw == "" {
		provRaw = strings.TrimSpace(os.Getenv(appleWebProviderEnv))
	}
	if sel := parseAppleProviderSelection(provRaw); !sel.empty() {
		sel.RefuseSwitchUnder = req.RefuseSwitchUnder
		if err := a.SelectProvider(ctx, session, sel); err != nil {
			return nil, nil, err
		}
	}
	client := newAppleWebClient(session, req.Options.minRequestInterval)
	client.adapter = a
	return client, session, nil
}

// openAppleWebClient is the single entry point used by opt-in private Apple
// web-session commands (-app-privacy, apple create, apple ids, apple api-keys,
// -check-role, sandbox -web). If injected is non-nil (for tests) and the
// resolved adapter is enabled, it returns injected without touching the session
// cache.
func openAppleWebClient(ctx context.Context, injected *appleWebClient, req appleWebClientRequest) (*appleWebClient, *appleWebAuthSession, error) {
	adapter := resolveAppleWebAdapter(req.Options)
	if !adapter.Enabled() {
		return nil, nil, newAppleWebDisabledError("private Apple web-session command", appleWebDisableEnv+" is set")
	}
	if injected != nil {
		if injected.adapter == nil {
			injected.adapter = adapter
		}
		return injected, nil, nil
	}
	return adapter.OpenClient(ctx, req)
}

func (c *appleWebClient) checkAdapterEnabled(endpoint string) error {
	if c != nil && c.adapter != nil {
		if !c.adapter.Enabled() {
			return newAppleWebDisabledError(endpoint, appleWebDisableEnv+" is set")
		}
		return nil
	}
	if isAppleWebSessionDisabled() {
		return newAppleWebDisabledError(endpoint, appleWebDisableEnv+" is set")
	}
	return nil
}
