package nsgotest

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/nsgo-dev/nsgo/internal/automation"
	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// appToolSurface additionally exposes the tools of its graph.
type appToolSurface interface {
	devtools.Surface
	AutomationTools() []automation.AppTool
	CallAutomationToolAsync(context.Context, string, json.RawMessage, func(json.RawMessage, error))
}

func (g *agent) toolSurface() appToolSurface {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, f := range g.surfaces {
		if s, ok := f.native.(appToolSurface); ok && !f.closed {
			return s
		}
	}
	return nil
}

// appTool reads or calls a tool on the graph goroutine, using any live surface.
func (g *agent) appTool(req automation.Request) (any, *automation.Error) {
	list := req.Method == automation.ListAppTools
	s := g.toolSurface()
	if s == nil {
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
	type reply struct {
		result any
		err    error
	}
	done := make(chan reply, 1)
	s.Post(func() {
		if ctx.Err() != nil {
			return
		}
		if list {
			done <- reply{result: s.AutomationTools()}
			return
		}
		s.CallAutomationToolAsync(ctx, req.Method, req.Params, func(result json.RawMessage, err error) {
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

func (g *agent) resourceSurface() appResourceSurface {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, f := range g.surfaces {
		if s, ok := f.native.(appResourceSurface); ok && !f.closed {
			return s
		}
	}
	return nil
}

// appResource lists or reads an app resource on the graph goroutine, using any live surface.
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
	s := g.resourceSurface()
	if s == nil {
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
	type reply struct {
		result any
		err    error
	}
	done := make(chan reply, 1)
	s.Post(func() {
		if ctx.Err() != nil {
			return
		}
		if list {
			done <- reply{result: s.AutomationResources()}
			return
		}
		content, err := s.ReadAutomationResource(ctx, params.URI)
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
