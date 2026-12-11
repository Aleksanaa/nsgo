// Package automation exposes tools and read-only resources from a Go app or library to nsgo mcp.
//
// Experimental: this package's API may change without a deprecation window
// while the MCP automation surface settles (see api-stability.yaml).
package automation

import (
	"context"
	"encoding/json"

	"github.com/nsgo-dev/nsgo/core"
)

// Tool describes an app tool. InputSchema is a JSON Schema object with
// type "object". Set exactly one of Handler and Start. Both run on the
// owning scope's graph goroutine, receive a JSON object and answer with
// a JSON-encodable value or an error.
//
// Handler returns its answer directly. It must not wait for work posted
// back to the graph. Start returns without waiting and calls reply when
// its answer is ready, from any goroutine. Replies after the first reply,
// cancellation or scope cleanup are ignored. Start's context is canceled
// when the call finishes, including on scope cleanup.
type Tool = core.AutomationTool

// Register gives a tool to cx's graph until cx is cleaned up.
// Names are unique on the graph and cannot replace built-in MCP tools. When a
// process runs multiple graphs under nsgo dev -automation, tools from every
// live graph are merged; names registered by more than one graph are omitted
// from listing and rejected as ambiguous on call.
// Call it on the graph goroutine. Registration is active in automation and test builds.
func Register(cx *core.Scope, tool Tool) error { return core.RegisterAutomationTool(cx, tool) }

// Call runs a synchronous (Handler) tool on cx's graph and returns its JSON
// result. Use CallAsync for a deferred (Start) tool.
// Call it on the graph goroutine, such as inside nsgotest.App.Post.
func Call(cx *core.Scope, ctx context.Context, name string, args json.RawMessage) (json.RawMessage, error) {
	return core.CallAutomationTool(cx, ctx, name, args)
}

// CallAsync starts a registered tool on cx's graph and delivers its JSON
// result or error to done once. Call it on the graph goroutine, such as
// inside nsgotest.App.Post. Use ctx to bound the wait; cleaning up the
// registering scope ends a pending call with an error.
//
// The non-nil done callback may run before CallAsync returns or later, on
// any goroutine. It must not block or panic. Post back to the graph before
// accessing graph state from done.
func CallAsync(cx *core.Scope, ctx context.Context, name string, args json.RawMessage, done func(json.RawMessage, error)) {
	core.CallAutomationToolAsync(cx, ctx, name, args, done)
}

// Resource describes an app-owned read-only MCP resource. URI must be a valid
// absolute URI (with a scheme) and Name must be non-empty. Read runs on the
// owning scope's graph goroutine and must not wait for work posted back to the
// graph.
type Resource = core.AutomationResource

// ResourceContent is the text or binary content returned by Resource.Read.
// Leave Blob nil for text (including empty text), or set Blob for binary data
// and leave Text empty. MIMEType overrides the resource's MIMEType when non-empty.
type ResourceContent = core.AutomationResourceContent

// RegisterResource gives a read-only resource to cx's graph until cx is cleaned
// up. URIs are unique on the graph. When a process runs multiple graphs under
// nsgo dev -automation, resources from every live graph are merged; URIs
// registered by more than one graph are omitted from listing and rejected as
// ambiguous on read. Call it on the graph goroutine.
// Registration is active in automation and test builds.
func RegisterResource(cx *core.Scope, resource Resource) error {
	return core.RegisterAutomationResource(cx, resource)
}

// ReadResource reads a registered resource on cx's graph and returns its
// content. Call it on the graph goroutine, such as inside nsgotest.App.Post.
func ReadResource(cx *core.Scope, ctx context.Context, uri string) (ResourceContent, error) {
	return core.ReadAutomationResource(cx, ctx, uri)
}
