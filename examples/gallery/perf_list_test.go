package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const (
	perfVariableListID   = "perf-variable-list"
	perfVariableListRows = 1000
)

var perfVariableBodyClauses = []string{
	"Recycled rows change line count dynamically as items scroll into the viewport.",
	"Fast flings and immediate direction reversals stress layout measurement, text shaping, and native view reuse.",
	"Android 60 Hz and 120 Hz frame pacing depends on keeping Go commits, pipe IPC, Java UI work, and GPU submission within one vsync.",
	"Variable-height text paragraphs avoid uniform slot geometry and require accurate prefix-sum height updates.",
	"Comparing NSGo against native RecyclerView and NSH isolates engine, IPC, and platform rendering overhead.",
	"Consistent datasets allow reproducible P50, P95, and P99 frame-interval and jank checks across hardware profiles.",
}

// perfVariableRowBody returns deterministic multi-line text for row index so
// recycled slots vary between 1 and 6 wrapped paragraphs.
func perfVariableRowBody(index int) string {
	lines := (index % len(perfVariableBodyClauses)) + 1
	parts := make([]string, lines)
	for i := range lines {
		parts[i] = perfVariableBodyClauses[(index+i)%len(perfVariableBodyClauses)]
	}
	return strings.Join(parts, " ")
}

// perfVariableHeightListRoot builds the fixed 1,000-row recycled variable-height
// text list used for list frame-pacing and fling benchmarks (#3771, #3822).
func perfVariableHeightListRoot(cx *core.Scope) core.Node {
	return core.View{
		Style: core.Style{
			Width:      core.Pct(100),
			Height:     core.Pct(100),
			Background: core.RGB(0xf8fafc),
		},
		Children: []core.Node{
			core.List{
				TestID:        perfVariableListID,
				Count:         func() int { return perfVariableListRows },
				EstimatedSize: 88,
				Gap:           8,
				Style: core.Style{
					FlexGrow: 1,
					Padding:  core.Symmetric(12, 16),
				},
				Row: func(cx *core.Scope, r core.ListRow) core.Node {
					return core.View{
						Style: core.Style{
							Padding:      core.All(12),
							Gap:          4,
							CornerRadius: 10,
							Background:   core.RGB(0xffffff),
							BorderWidth:  1,
							BorderColor:  core.RGB(0xe2e8f0),
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									JustifyContent: core.JustifySpaceBetween,
									AlignItems:     core.AlignCenter,
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return fmt.Sprintf("Row %04d", r.Index()) },
										Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: core.RGB(0x0f172a)},
									},
									core.Text{
										ContentFunc: func() string { return fmt.Sprintf("%d clauses", (r.Index()%len(perfVariableBodyClauses))+1) },
										Style:       core.Style{FontSize: 12, Color: core.RGB(0x64748b)},
									},
								},
							},
							core.Text{
								ContentFunc: func() string { return perfVariableRowBody(r.Index()) },
								Style:       core.Style{FontSize: 14, LineHeight: 20, Color: core.RGB(0x334155)},
							},
						},
					}
				},
			},
		},
	}
}

func TestVariableHeightListFlingWorkload(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("headless checks the fixed variable-height list fling workload")
	}
	for _, hz := range []float64{60, 120} {
		t.Run(fmt.Sprintf("%.0fHz", hz), func(t *testing.T) {
			app := nsgotest.Start(t, perfVariableHeightListRoot,
				nsgotest.Size(390, 844),
				nsgotest.DisplayRate(hz),
			)
			list := app.Find("id:" + perfVariableListID)
			if list.Offset.Y != 0 {
				t.Fatalf("initial offset = %v, want 0", list.Offset.Y)
			}

			// Measure Y gaps between consecutive row headers to verify non-uniform row heights.
			headers := app.Query("text:Row ")
			if len(headers) < 4 {
				t.Fatalf("expected at least 4 visible row headers, got %d", len(headers))
			}
			distinctGaps := map[int]bool{}
			for i := 1; i < len(headers); i++ {
				gap := int(headers[i].Bounds().Origin.Y - headers[i-1].Bounds().Origin.Y)
				if gap > 0 {
					distinctGaps[gap] = true
				}
			}
			if len(distinctGaps) < 2 {
				t.Fatalf("expected variable row heights across visible rows, got gaps %v", distinctGaps)
			}

			// Phase 1: rapid downward fling.
			for range 3 {
				app.Fling("id:"+perfVariableListID, 1200)
			}
			afterDown := app.Find("id:" + perfVariableListID).Offset.Y
			if afterDown < 2000 {
				t.Fatalf("offset after downward fling = %v, want >= 2000", afterDown)
			}

			// Phase 2: immediate direction reversals.
			app.Fling("id:"+perfVariableListID, -900)
			afterRevUp := app.Find("id:" + perfVariableListID).Offset.Y
			if afterRevUp >= afterDown {
				t.Fatalf("reversal up did not decrease offset: before=%v after=%v", afterDown, afterRevUp)
			}
			app.Fling("id:"+perfVariableListID, 900)
			afterRevDown := app.Find("id:" + perfVariableListID).Offset.Y
			if afterRevDown <= afterRevUp {
				t.Fatalf("reversal down did not increase offset: before=%v after=%v", afterRevUp, afterRevDown)
			}

			// Phase 3: upward return fling.
			for range 4 {
				app.Fling("id:"+perfVariableListID, -1200)
			}
			afterUp := app.Find("id:" + perfVariableListID).Offset.Y
			if afterUp >= afterRevDown {
				t.Fatalf("offset after upward fling = %v, want < %v", afterUp, afterRevDown)
			}
			app.Find("text:Row 0000")
		})
	}
}

// TestPerfVariableHeightListFling runs the fixed 1,000-row variable-height list
// rapid-fling and mid-glide direction-reversal scenario under nsgo test -target -fps
// for #3771 and #3822. On touch targets implementing testhost.SwipeSurface (Android),
// App.Fling dispatches high-velocity swipes that trigger native OverScroller flings
// and mid-fling braking/reversal; other targets fall back to App.Scroll.
func TestPerfVariableHeightListFling(t *testing.T) {
	perfScenarios(t)
	var opts []nsgotest.Option
	if target := nsgotest.Target(); target == "ios_simulator" || target == "android" {
		opts = []nsgotest.Option{nsgotest.Measure()}
	} else {
		opts = []nsgotest.Option{nsgotest.Size(driver.Points(412), driver.Points(915)), nsgotest.Measure()}
	}
	app := nsgotest.Start(t, perfVariableHeightListRoot, opts...)
	app.Find("text:Row 0000")
	app.Advance(time.Second)

	app.Mark("list-variable-fling:fling-down")
	for range 4 {
		app.Fling("id:"+perfVariableListID, 2400)
		app.Advance(450 * time.Millisecond)
	}

	app.Mark("list-variable-fling:reversal")
	for range 4 {
		app.Fling("id:"+perfVariableListID, -1800)
		app.Advance(180 * time.Millisecond)
		app.Fling("id:"+perfVariableListID, 1800)
		app.Advance(180 * time.Millisecond)
	}

	app.Mark("list-variable-fling:fling-up")
	for range 4 {
		app.Fling("id:"+perfVariableListID, -2400)
		app.Advance(450 * time.Millisecond)
	}
	app.Advance(500 * time.Millisecond)
	app.Mark("-")
}
