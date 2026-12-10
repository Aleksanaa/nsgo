package textview_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewRenderCustomLiveAndFallback(t *testing.T) {
	var docSig *core.Signal[textview.Document]
	liveMounts := 0
	staticMounts := 0
	makeDoc := func(liveText, staticText, childText string) textview.Document {
		return textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "live-box", Text: liveText},
				textview.Custom{Name: "static-box", Text: staticText},
				textview.Custom{Name: "plain-wrap", Children: []textview.Block{
					textview.Paragraph{Content: []textview.Inline{textview.Text{Text: childText}}},
				}},
			},
		}
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		docSig = core.NewSignalFunc(cx, makeDoc("L1", "S1", "C1"), nil)
		return textview.TextView{
			DocumentFunc: docSig.Get,
			RenderCustomLive: func(cx *core.Scope, name string, live func() textview.Custom) core.Node {
				if name != "live-box" {
					return nil
				}
				liveMounts++
				// Reading live() during setup must not subscribe liveBlocks' outer Dynamic.
				_ = live()
				return core.View{
					TestID:   "live-root",
					Children: []core.Node{core.Text{TestID: "live-text", ContentFunc: func() string { return live().Text }}},
				}
			},
			RenderCustom: func(_ *core.Scope, node textview.Custom) core.Node {
				if node.Name != "static-box" {
					return nil
				}
				staticMounts++
				return core.Text{TestID: "static-text", Content: node.Text}
			},
		}
	}, nsgotest.Offscreen())

	liveRoot := app.Find("id:live-root")
	liveText := app.Find("id:live-text")
	staticText := app.Find("id:static-text")

	// Update live-box only: live views stay mounted, static-box untouched.
	app.Post(func() { docSig.Set(makeDoc("L2", "S1", "C1")) })
	app.Settle()
	if app.Find("id:live-root") != liveRoot || app.Find("id:live-text") != liveText {
		t.Fatal("RenderCustomLive remounted on update")
	}
	if liveText.Text != "L2" {
		t.Fatalf("live text = %q, want L2", liveText.Text)
	}
	if liveMounts != 1 || staticMounts != 1 {
		t.Fatalf("mounts = live:%d static:%d, want 1/1", liveMounts, staticMounts)
	}
	if app.Find("id:static-text") != staticText {
		t.Fatal("unchanged static custom block remounted")
	}

	// Update static-box: RenderCustomLive returned nil so fallback remounts static-box, leaving live-box mounted.
	app.Post(func() { docSig.Set(makeDoc("L2", "S2", "C1")) })
	app.Settle()
	if staticMounts != 2 || app.Find("id:static-text").Text != "S2" {
		t.Fatalf("fallback static custom did not update: mounts=%d text=%q", staticMounts, app.Find("id:static-text").Text)
	}
	if app.Find("id:live-root") != liveRoot {
		t.Fatal("live-box remounted when sibling static-box changed")
	}

	// Without RenderCustom, an unrendered Custom container with Children still streams child paragraphs in place.
	var plainDoc *core.Signal[textview.Document]
	plainApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		plainDoc = core.NewSignalFunc(cx, textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "plain-wrap", Children: []textview.Block{
					textview.Paragraph{Content: []textview.Inline{textview.Text{Text: "C1"}}},
				}},
			},
		}, nil)
		return textview.TextView{
			DocumentFunc: plainDoc.Get,
			RenderCustomLive: func(_ *core.Scope, name string, _ func() textview.Custom) core.Node {
				return nil
			},
		}
	}, nsgotest.Offscreen())
	plainChild := plainApp.Find("text:C1")
	plainApp.Post(func() {
		plainDoc.Set(textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "plain-wrap", Children: []textview.Block{
					textview.Paragraph{Content: []textview.Inline{textview.Text{Text: "C2"}}},
				}},
			},
		})
	})
	plainApp.Settle()
	if got := plainApp.Find("text:C2"); got != plainChild || got.ID != plainChild.ID {
		t.Fatalf("plain Custom container remounted child paragraph: %d -> %d", plainChild.ID, got.ID)
	}
}

func TestTextViewRenderCustomLiveNameChangePluginAndCaret(t *testing.T) {
	var docSig *core.Signal[textview.Document]
	var wrongName string
	pluginMounts := 0
	liveMounts := map[string]int{}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		docSig = core.NewSignalFunc(cx, textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "plugin-box", Text: "P1"},
				textview.Custom{Name: "alpha", Text: "A1"},
			},
		}, nil)
		return textview.TextView{
			DocumentFunc:   docSig.Get,
			StreamingCaret: core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
			Plugins: []textview.Plugin{{
				Extension: textview.Extension{Name: "plugin-box"},
				Render: func(_ *core.Scope, node textview.Custom) core.Node {
					pluginMounts++
					return core.Text{TestID: "plugin-text", Content: "plugin:" + node.Text}
				},
			}},
			RenderCustomLive: func(_ *core.Scope, name string, live func() textview.Custom) core.Node {
				liveMounts[name]++
				return core.Text{
					TestID: "live-" + name,
					ContentFunc: func() string {
						cur := live()
						if cur.Name != name {
							wrongName = cur.Name
						}
						return name + ":" + cur.Text
					},
				}
			},
		}
	}, nsgotest.Offscreen())

	// Plugin.Render runs before RenderCustomLive for its Extension.Name.
	if got := app.Find("id:plugin-text").Text; got != "plugin:P1" {
		t.Fatalf("plugin text = %q, want plugin:P1", got)
	}
	if pluginMounts != 1 || liveMounts["plugin-box"] != 0 {
		t.Fatalf("plugin precedence failed: pluginMounts=%d liveMounts=%v", pluginMounts, liveMounts)
	}
	alphaView := app.Find("id:live-alpha")
	if alphaView.Text != "alpha:A1" {
		t.Fatalf("alpha text = %q, want alpha:A1", alphaView.Text)
	}
	if len(app.Query("id:caret")) != 1 {
		t.Fatalf("want 1 streaming caret after trailing custom block, got %d", len(app.Query("id:caret")))
	}

	// Appending a trailing paragraph moves the caret out without remounting the live custom block.
	app.Post(func() {
		docSig.Set(textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "plugin-box", Text: "P1"},
				textview.Custom{Name: "alpha", Text: "A2"},
				textview.Paragraph{Content: []textview.Inline{textview.Text{Text: "Tail"}}},
			},
		})
	})
	app.Settle()
	if got := app.Find("id:live-alpha"); got != alphaView || got.ID != alphaView.ID {
		t.Fatalf("live custom block remounted when caret moved on: %d -> %d", alphaView.ID, got.ID)
	}
	if alphaView.Text != "alpha:A2" {
		t.Fatalf("alpha text = %q, want alpha:A2", alphaView.Text)
	}

	// Replacing a Custom block's Name at the same index remounts with the new Name and never passes the new Name to the old live callback.
	app.Post(func() {
		docSig.Set(textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "plugin-box", Text: "P1"},
				textview.Custom{Name: "beta", Text: "B1"},
				textview.Paragraph{Content: []textview.Inline{textview.Text{Text: "Tail"}}},
			},
		})
	})
	app.Settle()
	if wrongName != "" {
		t.Fatalf("old live callback received mismatched Custom.Name %q", wrongName)
	}
	if got := app.Find("id:live-beta").Text; got != "beta:B1" {
		t.Fatalf("beta text = %q, want beta:B1", got)
	}
	if liveMounts["alpha"] != 1 || liveMounts["beta"] != 1 {
		t.Fatalf("liveMounts = %v, want alpha:1 beta:1", liveMounts)
	}

	// Static block context (inside Details, where live == nil) also invokes RenderCustomLive.
	staticApp := nsgotest.Start(t, func(_ *core.Scope) core.Node {
		return textview.TextView{
			Document: textview.Document{
				Blocks: []textview.Block{
					textview.Details{
						Open:    true,
						Summary: []textview.Inline{textview.Text{Text: "More"}},
						Children: []textview.Block{
							textview.Custom{Name: "detail-box", Text: "D1"},
						},
					},
				},
			},
			RenderCustomLive: func(_ *core.Scope, name string, live func() textview.Custom) core.Node {
				return core.Text{TestID: "detail-live", Content: name + ":" + live().Text}
			},
		}
	}, nsgotest.Offscreen())
	if got := staticApp.Find("id:detail-live").Text; got != "detail-box:D1" {
		t.Fatalf("static RenderCustomLive text = %q, want detail-box:D1", got)
	}
}

func TestTextViewRenderCustomLiveAfterPluginReturnsNil(t *testing.T) {
	var docSig *core.Signal[textview.Document]
	plugin1Calls := 0
	plugin2Calls := 0
	fallbackPluginCalls := 0
	liveMounts := 0
	staticMounts := 0

	makeDoc := func(mode, text, secondMode, secondText, fallbackText string) textview.Document {
		return textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "diagram", Attributes: map[string]string{"mode": mode}, Text: text},
				textview.Custom{Name: "diagram", Attributes: map[string]string{"mode": secondMode}, Text: secondText},
				textview.Custom{Name: "fallback-only", Attributes: map[string]string{"mode": "decline"}, Text: fallbackText},
			},
		}
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		docSig = core.NewSignalFunc(cx, makeDoc("live", "abc", "p2", "init", "F1"), nil)
		return textview.TextView{
			DocumentFunc: docSig.Get,
			Plugins: []textview.Plugin{
				{
					Extension: textview.Extension{Name: "diagram"},
					Render: func(_ *core.Scope, node textview.Custom) core.Node {
						plugin1Calls++
						if node.Attributes["mode"] == "p1" {
							return core.Text{TestID: "p1-text", Content: "p1:" + node.Text}
						}
						return nil
					},
				},
				{
					Extension: textview.Extension{Name: "diagram"},
					Render: func(_ *core.Scope, node textview.Custom) core.Node {
						plugin2Calls++
						if node.Attributes["mode"] == "p2" {
							return core.Text{TestID: "p2-text", Content: "p2:" + node.Text}
						}
						return nil
					},
				},
				{
					Extension: textview.Extension{Name: "fallback-only"},
					Render: func(_ *core.Scope, _ textview.Custom) core.Node {
						fallbackPluginCalls++
						return nil
					},
				},
			},
			RenderCustomLive: func(_ *core.Scope, name string, live func() textview.Custom) core.Node {
				if name != "diagram" {
					return nil
				}
				liveMounts++
				return core.Text{
					TestID:      "live-" + name,
					ContentFunc: func() string { return "live:" + live().Text },
				}
			},
			RenderCustom: func(_ *core.Scope, node textview.Custom) core.Node {
				if node.Name != "fallback-only" {
					return nil
				}
				staticMounts++
				return core.Text{TestID: "static-fallback", Content: "static:" + node.Text}
			},
		}
	}, nsgotest.Offscreen())

	// Block 0: both matching plugins returned nil, so RenderCustomLive took over.
	liveView := app.Find("id:live-diagram")
	if liveView.Text != "live:abc" {
		t.Fatalf("live text = %q, want live:abc", liveView.Text)
	}
	// Block 1: plugin 1 returned nil, plugin 2 handled it so RenderCustomLive was not used.
	if got := app.Find("id:p2-text").Text; got != "p2:init" {
		t.Fatalf("plugin 2 text = %q, want p2:init", got)
	}
	// Block 2: plugin returned nil and RenderCustomLive returned nil, so RenderCustom handled it.
	if got := app.Find("id:static-fallback").Text; got != "static:F1" {
		t.Fatalf("static fallback text = %q, want static:F1", got)
	}
	if liveMounts != 1 || staticMounts != 1 || fallbackPluginCalls != 1 {
		t.Fatalf("initial mounts: live=%d static=%d fallbackPluginCalls=%d, want 1/1/1", liveMounts, staticMounts, fallbackPluginCalls)
	}

	// Stream block 0 from "abc" to "abcdef", update plugin-rendered block 1, and update RenderCustom fallback block 2:
	// block 0 keeps its mounted view identity; block 1 updates via plugin 2; block 2 updates via RenderCustom.
	app.Post(func() { docSig.Set(makeDoc("live", "abcdef", "p2", "updated", "F2")) })
	app.Settle()
	if got := app.Find("id:live-diagram"); got != liveView || got.ID != liveView.ID {
		t.Fatalf("live custom block remounted on streaming continuation: %d -> %d", liveView.ID, got.ID)
	}
	if liveView.Text != "live:abcdef" {
		t.Fatalf("streamed live text = %q, want live:abcdef", liveView.Text)
	}
	if got := app.Find("id:p2-text").Text; got != "p2:updated" {
		t.Fatalf("plugin 2 did not update on payload change: %q", got)
	}
	if got := app.Find("id:static-fallback").Text; got != "static:F2" {
		t.Fatalf("static fallback did not update on payload change: %q", got)
	}
	if liveMounts != 1 || staticMounts != 2 {
		t.Fatalf("mounts = live:%d static:%d, want 1/2", liveMounts, staticMounts)
	}

	// Block 1 transitions from plugin-rendered to plugin-declined: hands off to RenderCustomLive
	// and subsequent streaming updates stay mounted in place while block 0 stays live.
	app.Post(func() { docSig.Set(makeDoc("live", "abcdef!", "live", "handoff1", "F2")) })
	app.Settle()
	if got := app.Find("text:live:abcdef!"); got != liveView || got.ID != liveView.ID {
		t.Fatalf("block 0 remounted during block 1 handoff: %d -> %d", liveView.ID, got.ID)
	}
	handoffView := app.Find("text:live:handoff1")
	if liveMounts != 2 {
		t.Fatalf("liveMounts after handoff = %d, want 2", liveMounts)
	}
	app.Post(func() { docSig.Set(makeDoc("live", "abcdef!", "live", "handoff2", "F2")) })
	app.Settle()
	if got := app.Find("text:live:handoff2"); got != handoffView || got.ID != handoffView.ID {
		t.Fatalf("handed-off live custom block remounted on update: %d -> %d", handoffView.ID, got.ID)
	}
	if liveMounts != 2 {
		t.Fatalf("unexpected live remount after handoff: liveMounts=%d, want 2", liveMounts)
	}
	_ = plugin1Calls
	_ = plugin2Calls

	// Static block context (Details, live == nil): a matching plugin returning nil falls through to RenderCustomLive.
	staticPluginCalls := 0
	staticApp := nsgotest.Start(t, func(_ *core.Scope) core.Node {
		return textview.TextView{
			Document: textview.Document{
				Blocks: []textview.Block{
					textview.Details{
						Open:    true,
						Summary: []textview.Inline{textview.Text{Text: "More"}},
						Children: []textview.Block{
							textview.Custom{Name: "diagram", Text: "S1"},
						},
					},
				},
			},
			Plugins: []textview.Plugin{{
				Extension: textview.Extension{Name: "diagram"},
				Render: func(_ *core.Scope, _ textview.Custom) core.Node {
					staticPluginCalls++
					return nil
				},
			}},
			RenderCustomLive: func(_ *core.Scope, name string, live func() textview.Custom) core.Node {
				return core.Text{TestID: "detail-live", Content: name + ":" + live().Text}
			},
		}
	}, nsgotest.Offscreen())
	if got := staticApp.Find("id:detail-live").Text; got != "diagram:S1" {
		t.Fatalf("static RenderCustomLive after nil plugin = %q, want diagram:S1", got)
	}
	if staticPluginCalls != 1 {
		t.Fatalf("staticPluginCalls = %d, want 1", staticPluginCalls)
	}
}

func TestTextViewRenderCustomLivePluginTakesOverOnCompletePayload(t *testing.T) {
	var docSig *core.Signal[textview.Document]
	var pluginInputs []string
	liveMounts := 0

	makeDoc := func(payload string) textview.Document {
		return textview.Document{
			Blocks: []textview.Block{
				textview.Custom{Name: "chart", Text: payload},
			},
		}
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		docSig = core.NewSignalFunc(cx, makeDoc("{"), nil)
		return textview.TextView{
			DocumentFunc:   docSig.Get,
			StreamingCaret: core.View{TestID: "caret", Style: core.Style{Width: core.Pt(6), Height: core.Pt(12)}},
			Plugins: []textview.Plugin{{
				Extension: textview.Extension{Name: "chart"},
				Render: func(_ *core.Scope, node textview.Custom) core.Node {
					pluginInputs = append(pluginInputs, node.Text)
					// Only render once the streamed JSON payload closes.
					if len(node.Text) >= 2 && node.Text[0] == '{' && node.Text[len(node.Text)-1] == '}' {
						return core.Text{TestID: "chart-rendered", Content: "chart:" + node.Text}
					}
					return nil
				},
			}},
			RenderCustomLive: func(_ *core.Scope, name string, live func() textview.Custom) core.Node {
				if name != "chart" {
					return nil
				}
				liveMounts++
				return core.Text{
					TestID:      "chart-preview",
					ContentFunc: func() string { return "preview:" + live().Text },
				}
			},
		}
	}, nsgotest.Offscreen())

	// Incomplete payload "{": plugin returns nil, RenderCustomLive previews in place.
	preview := app.Find("id:chart-preview")
	if preview.Text != "preview:{" {
		t.Fatalf("initial preview = %q, want preview:{", preview.Text)
	}
	if liveMounts != 1 || len(app.Query("id:caret")) != 1 {
		t.Fatalf("initial state: liveMounts=%d carets=%d, want 1/1", liveMounts, len(app.Query("id:caret")))
	}

	// Still incomplete payload "{\"a\":1": plugin is re-checked, still returns nil,
	// and the mounted RenderCustomLive node stays in place with the exact same identity.
	app.Post(func() { docSig.Set(makeDoc(`{"a":1`)) })
	app.Settle()
	if got := app.Find("id:chart-preview"); got != preview || got.ID != preview.ID {
		t.Fatalf("live preview remounted while plugin continued returning nil: %d -> %d", preview.ID, got.ID)
	}
	if preview.Text != `preview:{"a":1` {
		t.Fatalf("streamed preview = %q, want preview:{\"a\":1", preview.Text)
	}
	if liveMounts != 1 {
		t.Fatalf("liveMounts while incomplete = %d, want 1", liveMounts)
	}

	// Completed payload "{\"a\":1}": plugin now returns a chart node and takes over cleanly.
	app.Post(func() { docSig.Set(makeDoc(`{"a":1}`)) })
	app.Settle()
	if app.Exists("id:chart-preview") {
		t.Fatal("live preview stayed mounted after plugin took over")
	}
	if got := app.Find("id:chart-rendered").Text; got != `chart:{"a":1}` {
		t.Fatalf("rendered chart = %q, want chart:{\"a\":1}", got)
	}
	if len(app.Query("id:caret")) != 1 {
		t.Fatalf("carets after plugin takeover = %d, want 1", len(app.Query("id:caret")))
	}

	// Further update to completed payload keeps rendering via the plugin without remounting live preview.
	app.Post(func() { docSig.Set(makeDoc(`{"a":2}`)) })
	app.Settle()
	if app.Exists("id:chart-preview") {
		t.Fatal("live preview mounted while plugin handled update")
	}
	if got := app.Find("id:chart-rendered").Text; got != `chart:{"a":2}` {
		t.Fatalf("updated chart = %q, want chart:{\"a\":2}", got)
	}
	if liveMounts != 1 {
		t.Fatalf("liveMounts = %d, want 1", liveMounts)
	}
	if len(pluginInputs) != 4 {
		t.Fatalf("plugin saw %d frames (%v), want 4", len(pluginInputs), pluginInputs)
	}
}
