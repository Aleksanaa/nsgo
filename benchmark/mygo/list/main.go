// Command list is the list case on MyGo: 10,000 rows, scrolled a row
// further every display frame.
package main

import (
	"log"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/nsgo-dev/nsgo/benchmark/internal/bench"
)

var (
	tones    = [4]s.Color{s.Hex("#007aff"), s.Hex("#34c759"), s.Hex("#ff9500"), s.Hex("#af52de")}
	listFill = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0))
	rowPad   = s.Padding(0)
	rowStyle = s.Of(s.Height(bench.ListRowH), s.Align(s.Center), s.Gap(12), s.PaddingX(16))
	dotStyle = s.Of(s.Width(10), s.Height(10), s.Radius(5))
	txtStyle = s.Of(s.Grow(1), s.FontSize(14))
	numStyle = s.Of(s.FontSize(13), s.TextColor(s.Hex("#6b7280")))
)

func view() {
	items := make([]int, bench.ListRows)
	for i := range items {
		items[i] = i
	}
	l := ui.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) {
		ui.Row().Style(rowStyle).Children(func() {
			ui.Column().Style(dotStyle, s.Background(tones[i%len(tones)]))
			ui.Text("Row " + strconv.Itoa(i)).Style(txtStyle)
			ui.Text(strconv.Itoa(i * 7 % 1000)).Style(numStyle)
		})
	}).RowHeight(bench.ListRowH).RowStyle(rowPad).Style(listFill)
	top := 0
	ui.OnFrame(func(ui.Frame) bool {
		bench.Frame()
		top = (top + 1) % (bench.ListRows - 20)
		l.ScrollTo(top, s.Start)
		return true
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "List", Width: 480, Height: 800, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
