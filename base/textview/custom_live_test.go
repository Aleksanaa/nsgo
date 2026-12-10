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
