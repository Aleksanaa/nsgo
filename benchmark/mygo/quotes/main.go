// Command quotes is the quotes case on MyGo: a table of 40 quotes, ten of
// which change every display frame.
package main

import (
	"log"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/nsgo-dev/nsgo/benchmark/internal/bench"
)

var widths = [5]s.Length{80, 90, 80, 80, 100}

var (
	ink   = s.Hex("#111111")
	muted = s.Hex("#6b7280")
	up    = s.Hex("#1a7f37")
	down  = s.Hex("#cf222e")
	zebra = s.Hex("#f6f7f9")
	rule  = s.Hex("#e5e7eb")
	white = s.Hex("#ffffff")

	pageStyle   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(white), s.Padding(16), s.Gap(bench.QuoteGap))
	titleStyle  = s.Of(s.FontSize(18), s.FontWeight(s.Weight(600)), s.TextColor(ink))
	headerStyle = s.Of(s.Gap(12), s.Height(24), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(rule))
	tableStyle  = s.Gap(bench.QuoteGap)
	rowEven     = s.Of(s.Gap(12), s.Height(bench.QuoteRowH), s.Align(s.Center), s.Background(white), s.Radius(4))
	rowOdd      = s.Of(s.Gap(12), s.Height(bench.QuoteRowH), s.Align(s.Center), s.Background(zebra), s.Radius(4))
	symStyle    = s.Of(s.Width(widths[0]), s.FontSize(13), s.FontWeight(s.Weight(600)), s.TextColor(ink))
	priceStyle  = s.Of(s.Width(widths[1]), s.FontSize(13), s.TextColor(ink), s.TextAlign(s.End))
	chgStyle    = s.Of(s.Width(widths[2]), s.FontSize(13), s.TextAlign(s.End))
	pctStyle    = s.Of(s.Width(widths[3]), s.FontSize(13), s.TextAlign(s.End))
	volStyle    = s.Of(s.Width(widths[4]), s.FontSize(13), s.TextColor(muted), s.TextAlign(s.End))
)

func tone(v float64) s.Color {
	if v < 0 {
		return down
	}
	return up
}

func view() {
	market := bench.NewQuotes()
	rows := make([]*ui.Signal[bench.Quote], len(market.Rows))
	for i, q := range market.Rows {
		rows[i] = ui.NewSignal(q)
	}
	ticks := ui.NewSignal(0)
	ui.OnFrame(func(ui.Frame) bool {
		bench.Frame()
		for _, i := range market.Tick() {
			rows[i].Set(market.Rows[i])
		}
		ticks.Update(func(n int) int { return n + 1 })
		return true
	})

	ui.Column().Style(pageStyle).Children(func() {
		ui.Textf("Streaming quotes · tick %d", ticks).Style(titleStyle)
		ui.Row().Style(headerStyle).Children(func() {
			for i, label := range []string{"Symbol", "Price", "Change", "%", "Volume"} {
				align := s.End
				if i == 0 {
					align = s.Start
				}
				ui.Text(label).Style(s.Width(widths[i]), s.FontSize(12), s.TextColor(muted), s.TextAlign(align))
			}
		})
		ui.Column().Style(tableStyle).Children(func() {
			for i, row := range rows {
				rs := rowEven
				if i%2 == 1 {
					rs = rowOdd
				}
				ui.Row().Style(rs).Children(func() {
					ui.Text(market.Rows[i].Symbol).Style(symStyle)
					ui.Text(func() string { return strconv.FormatFloat(row.Get().Price, 'f', 2, 64) }).Style(priceStyle)
					ui.Text(func() string { return strconv.FormatFloat(row.Get().Change(), 'f', 2, 64) }).Style(chgStyle, s.TextColor(func() s.Color { return tone(row.Get().Change()) }))
					ui.Text(func() string { return strconv.FormatFloat(row.Get().Percent(), 'f', 2, 64) + "%" }).Style(pctStyle, s.TextColor(func() s.Color { return tone(row.Get().Change()) }))
					ui.Text(func() string { return strconv.Itoa(row.Get().Volume) }).Style(volStyle)
				})
			}
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Quotes", Width: 560, Height: 860, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
