package nsgotest

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/automation"
	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// appToolSurface additionally exposes the tools of its graph.
type appToolSurface interface {
	devtools.Surface
	AutomationTools() []automation.AppTool
	CallAutomationToolAsync(context.Context, string, json.RawMessage, func(json.RawMessage, error))
}

// graphSurfaces returns one live surface per graph implementing S, ordered
// deterministically by graph ID (picking the oldest live surface within each
// graph).
func graphSurfaces[S devtools.Surface](g *agent) []S {
	g.mu.Lock()
	defer g.mu.Unlock()
	byGraph := map[int]*followed{}
	for _, f := range g.surfaces {
		if f.closed {
			continue
		}
		if _, ok := f.native.(S); !ok {
			continue
		}
		if prev := byGraph[f.key.graph]; prev == nil || f.seq < prev.seq {
			byGraph[f.key.graph] = f
		}
	}
	graphs := slices.Sorted(maps.Keys(byGraph))
	out := make([]S, 0, len(graphs))
	for _, id := range graphs {
		out = append(out, byGraph[id].native.(S))
	}
	return out
}

func listGraphTools(ctx context.Context, surfaces []appToolSurface) ([][]automation.AppTool, bool) {
	type result struct {
		index int
		tools []automation.AppTool
	}
	done := make(chan result, len(surfaces))
	for i, s := range surfaces {
		idx, surf := i, s
		surf.Post(func() {
			if ctx.Err() != nil {
				return
			}
			done <- result{index: idx, tools: surf.AutomationTools()}
		})
	}
	out := make([][]automation.AppTool, len(surfaces))
	for range surfaces {
		select {
		case r := <-done:
			out[r.index] = r.tools
		case <-ctx.Done():
			return nil, true
		}
	}
	return out, false
}

// appTool lists tools across every live graph or calls a tool on the graph
// that registered it. Tool names registered by more than one graph are omitted
// from ListAppTools and rejected as ambiguous on call.
func (g *agent) appTool(req automation.Request) (any, *automation.Error) {
	list := req.Method == automation.ListAppTools
	surfaces := graphSurfaces[appToolSurface](g)
	if len(surfaces) == 0 {
		if list {
			return []automation.AppTool{}, nil
		}
		return nil, automation.Errorf(automation.UnknownMethod, "no app tool %q", req.Method)
	}

	limit := maxWait
	if list {
		limit = automation.AppToolListTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	if list {
		lists, timedOut := listGraphTools(ctx, surfaces)
		if timedOut {
			return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
		}
		counts := map[string]int{}
		for _, tools := range lists {
			for _, t := range tools {
				counts[t.Name]++
			}
		}
		merged := make([]automation.AppTool, 0, len(counts))
		for _, tools := range lists {
			for _, t := range tools {
				if counts[t.Name] == 1 {
					merged = append(merged, t)
				}
			}
		}
		slices.SortFunc(merged, func(a, b automation.AppTool) int { return cmp.Compare(a.Name, b.Name) })
		return merged, nil
	}

	var target appToolSurface
	if len(surfaces) == 1 {
		target = surfaces[0]
	} else {
		lists, timedOut := listGraphTools(ctx, surfaces)
		if timedOut {
			return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
		}
		var matches []appToolSurface
		for i, tools := range lists {
			for _, t := range tools {
				if t.Name == req.Method {
					matches = append(matches, surfaces[i])
					break
				}
			}
		}
		switch len(matches) {
		case 0:
			return nil, automation.Errorf(automation.UnknownMethod, "%v: %q", automation.ErrUnknownAppTool, req.Method)
		case 1:
			target = matches[0]
		default:
			return nil, automation.Errorf(automation.Failed, "automation: app tool %q is registered by multiple graphs", req.Method)
		}
	}

	type reply struct {
		result any
		err    error
	}
	done := make(chan reply, 1)
	target.Post(func() {
		if ctx.Err() != nil {
			return
		}
		target.CallAutomationToolAsync(ctx, req.Method, req.Params, func(result json.RawMessage, err error) {
			if ctx.Err() == nil {
				done <- reply{result, err}
			}
		})
	})
	select {
	case r := <-done:
		if r.err == nil {
			return r.result, nil
		}
		code := automation.Failed
		switch {
		case errors.Is(r.err, automation.ErrUnknownAppTool):
			code = automation.UnknownMethod
		case errors.Is(r.err, automation.ErrAppToolInput):
			code = automation.InvalidRequest
		case errors.Is(r.err, context.DeadlineExceeded):
			code = automation.Timeout
		}
		return nil, automation.Errorf(code, "%v", r.err)
	case <-ctx.Done():
		return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
	}
}

// appResourceSurface additionally exposes the read-only resources of its graph.
type appResourceSurface interface {
	devtools.Surface
	AutomationResources() []automation.AppResource
	ReadAutomationResource(context.Context, string) (automation.AppResourceContent, error)
}

func listGraphResources(ctx context.Context, surfaces []appResourceSurface) ([][]automation.AppResource, bool) {
	type result struct {
		index     int
		resources []automation.AppResource
	}
	done := make(chan result, len(surfaces))
	for i, s := range surfaces {
		idx, surf := i, s
		surf.Post(func() {
			if ctx.Err() != nil {
				return
			}
			done <- result{index: idx, resources: surf.AutomationResources()}
		})
	}
	out := make([][]automation.AppResource, len(surfaces))
	for range surfaces {
		select {
		case r := <-done:
			out[r.index] = r.resources
		case <-ctx.Done():
			return nil, true
		}
	}
	return out, false
}

// appResource lists resources across every live graph or reads a resource on
// the graph that registered it. Resource URIs registered by more than one graph
// are omitted from ListAppResources and rejected as ambiguous on read.
func (g *agent) appResource(req automation.Request) (any, *automation.Error) {
	list := req.Method == automation.ListAppResources
	var params automation.ReadAppResourceParams
	if !list {
		if len(req.Params) == 0 {
			return nil, automation.Errorf(automation.InvalidRequest, "read resource needs a URI")
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, automation.Errorf(automation.InvalidRequest, "%s's params: %v", req.Method, err)
		}
		if params.URI == "" {
			return nil, automation.Errorf(automation.InvalidRequest, "read resource needs a URI")
		}
	}
	surfaces := graphSurfaces[appResourceSurface](g)
	if len(surfaces) == 0 {
		if list {
			return []automation.AppResource{}, nil
		}
		return nil, automation.Errorf(automation.NoMatch, "no app resource %q", params.URI)
	}

	limit := maxWait
	if list {
		limit = automation.AppToolListTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	if list {
		lists, timedOut := listGraphResources(ctx, surfaces)
		if timedOut {
			return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
		}
		counts := map[string]int{}
		for _, resources := range lists {
			for _, r := range resources {
				counts[r.URI]++
			}
		}
		merged := make([]automation.AppResource, 0, len(counts))
		for _, resources := range lists {
			for _, r := range resources {
				if counts[r.URI] == 1 {
					merged = append(merged, r)
				}
			}
		}
		slices.SortFunc(merged, func(a, b automation.AppResource) int { return cmp.Compare(a.URI, b.URI) })
		return merged, nil
	}

	var target appResourceSurface
	if len(surfaces) == 1 {
		target = surfaces[0]
	} else {
		lists, timedOut := listGraphResources(ctx, surfaces)
		if timedOut {
			return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
		}
		var matches []appResourceSurface
		for i, resources := range lists {
			for _, r := range resources {
				if r.URI == params.URI {
					matches = append(matches, surfaces[i])
					break
				}
			}
		}
		switch len(matches) {
		case 0:
			return nil, automation.Errorf(automation.NoMatch, "%v: %q", automation.ErrUnknownAppResource, params.URI)
		case 1:
			target = matches[0]
		default:
			return nil, automation.Errorf(automation.Failed, "automation: app resource %q is registered by multiple graphs", params.URI)
		}
	}

	type reply struct {
		result any
		err    error
	}
	done := make(chan reply, 1)
	target.Post(func() {
		if ctx.Err() != nil {
			return
		}
		content, err := target.ReadAutomationResource(ctx, params.URI)
		if ctx.Err() == nil {
			done <- reply{result: content, err: err}
		}
	})
	select {
	case r := <-done:
		if r.err == nil {
			return r.result, nil
		}
		code := automation.Failed
		switch {
		case errors.Is(r.err, automation.ErrUnknownAppResource):
			code = automation.NoMatch
		case errors.Is(r.err, context.DeadlineExceeded):
			code = automation.Timeout
		}
		return nil, automation.Errorf(code, "%v", r.err)
	case <-ctx.Done():
		return nil, automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
	}
}
