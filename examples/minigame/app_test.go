package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain hands the main thread to the platform under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestARoundScoresHitsAndKeepsTheBest(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(390, 760))
	if app.Exists("id:star") {
		t.Fatal("the star shows before the round starts")
	}
	app.Press("id:start")
	for range 3 {
		app.Press("id:star")
	}
	if got := app.Find("id:score").Text; got != "Score 3" {
		t.Fatalf("score = %q, want Score 3", got)
	}
	app.Advance(round + time.Second)
	if app.Exists("id:star") {
		t.Error("the star stays after the round")
	}
	if got := app.Find("id:result").Text; got != "You scored 3" {
		t.Errorf("result = %q", got)
	}
	if got := app.Find("id:best").Text; got != "Best 3" {
		t.Errorf("best = %q", got)
	}
	if got, _ := app.Storage().GetItem(bestKey); got != "3" {
		t.Errorf("stored best = %q", got)
	}
}
