package web_test

import (
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/web"
)

func TestLoadTimings(t *testing.T) {
	got := web.LoadTimings()
	if runtime.GOOS != "js" || runtime.GOARCH != "wasm" {
		if got != (web.Timings{}) {
			t.Fatalf("LoadTimings() on %s/%s = %+v, want zero", runtime.GOOS, runtime.GOARCH, got)
		}
		return
	}
	if got.FetchStart <= 0 || got.ResponseEnd <= 0 || got.CompileEnd <= 0 || got.MainStart <= 0 {
		t.Fatalf("LoadTimings() = %+v, want all positive", got)
	}
	if got.FetchStart > got.ResponseEnd || got.ResponseEnd > got.CompileEnd || got.CompileEnd > got.MainStart {
		t.Fatalf("LoadTimings() = %+v, want non-decreasing milestones", got)
	}
}
