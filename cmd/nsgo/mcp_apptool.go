package main

import (
	"bytes"
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nsgo-dev/nsgo/internal/automation"
)

type mcpAppTools struct {
	server     *mcp.Server
	bridge     mcpBridge
	mu         sync.Mutex
	tools      map[string]automation.AppTool
	resourceMu sync.Mutex
	resources  map[string]automation.AppResource
}

func (a *mcpAppTools) receive(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		switch method {
		case "tools/list":
			a.refresh(ctx)
		case "resources/list", "resources/read":
			a.refreshResources(ctx, true)
		}
		return next(ctx, method, req)
	}
}

// watch notices registrations after startup and changes from a rebuild, even
// if the client waits for a list-change notification before listing again.
func (a *mcpAppTools) watch(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			a.refresh(ctx)
			a.refreshResources(ctx, false)
		}
	}
}

func (a *mcpAppTools) refresh(ctx context.Context) {
	if !a.mu.TryLock() {
		return
	}
	defer a.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 3*automation.AppToolListTimeout)
	defer cancel()
	data, err := a.bridge.call(ctx, automation.ListAppTools, nil)
	var catalog []automation.AppTool
	switch {
	case err != nil && err.Code == automation.NoApp:
		// The session ended, so its tools are gone.
	case err != nil || json.Unmarshal(data, &catalog) != nil:
		// Keep the current list while the app is busy.
		return
	}
	tools := make(map[string]automation.AppTool, len(catalog))
	for _, tool := range catalog {
		if automation.ValidateAppTool(tool) != nil {
			continue
		}
		prior, exists := a.tools[tool.Name]
		if !exists || prior.Description != tool.Description || !bytes.Equal(prior.InputSchema, tool.InputSchema) {
			if !a.add(tool) {
				continue
			}
		}
		tools[tool.Name] = tool
	}
	var removed []string
	for name := range a.tools {
		if _, ok := tools[name]; !ok {
			removed = append(removed, name)
		}
	}
	if len(removed) > 0 {
		a.server.RemoveTools(removed...)
	}
	a.tools = tools
}

func (a *mcpAppTools) add(tool automation.AppTool) (added bool) {
	// The SDK panics on invalid MCP-specific schema annotations. Keep the
	// catalog available when an app supplies one.
	defer func() {
		if recover() != nil {
			added = false
		}
	}()
	a.server.AddTool(&mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: tool.InputSchema},
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			result, err := a.bridge.call(ctx, tool.Name, req.Params.Arguments)
			if err != nil {
				var r mcp.CallToolResult
				r.SetError(err)
				return &r, nil
			}
			return mcpResult(tool.Name, result), nil
		})
	return true
}

func (a *mcpAppTools) refreshResources(ctx context.Context, wait bool) {
	if wait {
		a.resourceMu.Lock()
	} else if !a.resourceMu.TryLock() {
		return
	}
	defer a.resourceMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 3*automation.AppToolListTimeout)
	defer cancel()
	data, err := a.bridge.call(ctx, automation.ListAppResources, nil)
	var catalog []automation.AppResource
	switch {
	case err != nil && err.Code == automation.NoApp:
		// The session ended, so its resources are gone.
	case err != nil || json.Unmarshal(data, &catalog) != nil:
		// Keep the current list while the app is busy.
		return
	}
	resources := make(map[string]automation.AppResource, len(catalog))
	for _, res := range catalog {
		if automation.ValidateAppResource(res) != nil {
			continue
		}
		prior, exists := a.resources[res.URI]
		if !exists || prior != res {
			if !a.addResource(res) {
				continue
			}
		}
		resources[res.URI] = res
	}
	var removed []string
	for uri := range a.resources {
		if _, ok := resources[uri]; !ok {
			removed = append(removed, uri)
		}
	}
	if len(removed) > 0 {
		a.server.RemoveResources(removed...)
	}
	a.resources = resources
}

func (a *mcpAppTools) addResource(res automation.AppResource) (added bool) {
	// The SDK panics on invalid resource URIs. Keep the catalog available if
	// an app supplies one.
	defer func() {
		if recover() != nil {
			added = false
		}
	}()
	a.server.AddResource(&mcp.Resource{
		URI:         res.URI,
		Name:        res.Name,
		Description: res.Description,
		MIMEType:    res.MIMEType,
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		params, err := json.Marshal(automation.ReadAppResourceParams{URI: req.Params.URI})
		if err != nil {
			return nil, err
		}
		data, aerr := a.bridge.call(ctx, automation.ReadAppResource, params)
		if aerr != nil {
			if aerr.Code == automation.NoMatch {
				return nil, mcp.ResourceNotFoundError(req.Params.URI)
			}
			return nil, aerr
		}
		var content automation.AppResourceContent
		if err := json.Unmarshal(data, &content); err != nil {
			return nil, err
		}
		uri := content.URI
		if uri == "" {
			uri = req.Params.URI
		}
		mimeType := content.MIMEType
		if mimeType == "" {
			mimeType = res.MIMEType
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{
				URI:      uri,
				MIMEType: mimeType,
				Text:     content.Text,
				Blob:     content.Blob,
			}},
		}, nil
	})
	return true
}
