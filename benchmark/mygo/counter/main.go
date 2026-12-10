// Command counter is the counter case on MyGo: a count and two buttons.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/nsgo-dev/nsgo/benchmark/internal/bench"
)

var (
	page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16))
	big  = s.Of(s.FontSize(56), s.FontWeight(s.Bold))
	row  = s.Gap(8)
)

func view() {
	n := ui.NewSignal(0)
	// The first frame after the first commit is ready.
	ui.OnFrame(func(ui.Frame) bool {
		bench.Frame()
		return false
	})
	ui.Column().Style(page).Children(func() {
		ui.Textf("%d", n).Style(big)
		ui.Row().Style(row).Children(func() {
			ui.Button("−1").OnClick(func() { n.Update(func(v int) int { return v - 1 }) })
			ui.PrimaryButton("+1").OnClick(func() { n.Update(func(v int) int { return v + 1 }) })
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Counter", Width: 360, Height: 260, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
