package core_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Evaluate's answers come back by script, through the page's channel,
// never to OnMessage; a page leaving ends those still waiting.
func TestEvaluateAnswersThroughThePagesChannel(t *testing.T) {
	ref := new(core.Ref)
	var messages, got []string
	var lastErr error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebSource{HTML: "<p>hi</p>"},
			OnMessage: func(m string) { messages = append(messages, m) },
			Style:     core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
	})
	answer := func(json string, err error) {
		lastErr = err
		if err != nil {
			got = append(got, "error: "+err.Error())
			return
		}
		got = append(got, json)
	}
	ref.Evaluate("document.title", answer)
	ref.Evaluate("missing()", answer)
	app.Settle()
	app.AnswerScript("id:web", `"Hello"`, "")
	app.AnswerScript("id:web", "", "missing is not defined")
	app.PostMessage("id:web", "the page's own")
	want := []string{`"Hello"`, "error: missing is not defined"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("answers %q, want %q", got, want)
	}
	if len(messages) != 1 || messages[0] != "the page's own" {
		t.Errorf("OnMessage heard %q", messages)
	}
	got = nil
	lastErr = nil
	ref.Evaluate("1", answer)
	app.Settle()
	app.Navigate("id:web", driver.WebNavigation{URL: "https://example.com/"})
	if len(got) != 1 || !errors.Is(lastErr, core.ErrWebPageLeft) {
		t.Errorf("a page leaving answered %q (err=%v), want ErrWebPageLeft", got, lastErr)
	}
}

func TestEvaluateUnsupportedWithoutWebView(t *testing.T) {
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebHTML("<p>hi</p>", "")}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTV, HasWebView: false}))
	var calls int
	var gotErr error
	app.Post(func() {
		ref.Evaluate("1 + 1", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()
	if calls != 1 || !errors.Is(gotErr, errors.ErrUnsupported) {
		t.Fatalf("Evaluate without HasWebView: calls=%d err=%v, want 1 call with errors.ErrUnsupported", calls, gotErr)
	}
}

func TestEvaluateSettlesOnUnmount(t *testing.T) {
	ref := new(core.Ref)
	var shown *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown = core.NewSignal(cx, true)
		return core.Show{
			When: shown.Get,
			Then: func(*core.Scope) core.Node {
				return core.WebView{Ref: ref, TestID: "web", Source: core.WebHTML("<p>hi</p>", "")}
			},
		}
	})

	var calls int
	var gotErr error
	app.Post(func() {
		ref.Evaluate("new Promise(() => {})", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()

	app.Post(func() { shown.Set(false) })
	app.Settle()

	if calls != 1 || !errors.Is(gotErr, core.ErrWebViewClosed) {
		t.Fatalf("Evaluate on unmount: calls=%d err=%v, want 1 call with ErrWebViewClosed", calls, gotErr)
	}

	// Calling Evaluate after unmount also settles immediately once with ErrWebViewClosed.
	calls = 0
	gotErr = nil
	app.Post(func() {
		ref.Evaluate("1", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()
	if calls != 1 || !errors.Is(gotErr, core.ErrWebViewClosed) {
		t.Fatalf("Evaluate after unmount: calls=%d err=%v, want 1 call with ErrWebViewClosed", calls, gotErr)
	}
}

func TestEvaluateContextCancelAndDeadlineRace(t *testing.T) {
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{
			Ref:    ref,
			TestID: "web",
			Source: core.WebHTML("<p>hi</p>", ""),
			Style:  core.Style{Width: core.Pt(100), Height: core.Pt(100)},
		}
	})

	// Pre-cancelled context fails immediately once.
	preCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	var preCalls int
	var preErr error
	app.Post(func() {
		ref.EvaluateContext(preCtx, "1", func(_ string, err error) {
			preCalls++
			preErr = err
		})
	})
	app.Settle()
	if preCalls != 1 || !errors.Is(preErr, context.Canceled) {
		t.Fatalf("pre-cancelled EvaluateContext: calls=%d err=%v, want 1 call with context.Canceled", preCalls, preErr)
	}

	// Concurrent cancel vs page reply settles exactly once under -race.
	for range 20 {
		ctx, cancel := context.WithCancel(context.Background())
		var calls atomic.Int32
		done := make(chan struct{}, 1)
		app.Post(func() {
			ref.EvaluateContext(ctx, "slow()", func(_ string, _ error) {
				calls.Add(1)
				select {
				case done <- struct{}{}:
				default:
				}
			})
		})
		app.Settle()
		go cancel()
		app.AnswerScript("id:web", `"ok"`, "")
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("EvaluateContext did not settle")
		}
		app.Settle()
		if got := calls.Load(); got != 1 {
			t.Fatalf("EvaluateContext invoked done %d times, want exactly 1", got)
		}
	}
}
