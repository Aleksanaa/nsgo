package locales_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
)

func TestSupplyConcurrent(t *testing.T) {
	day := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)
	langs := []string{"qaa", "qab", "qac", "qad"}

	var wg sync.WaitGroup
	for id := range 4 {
		wg.Go(func() {
			for i := range 200 {
				lang := langs[(id+i)%len(langs)]
				locales.Supply(lang, locales.Translation{
					Texts: map[string]string{
						"diffExpandAll": fmt.Sprintf("expand-%s-%d", lang, i),
						"diffStage":     fmt.Sprintf("stage-%s-%d", lang, i),
					},
					SortBy: func(column string) string {
						return fmt.Sprintf("sort-%s-%s", lang, column)
					},
					CalendarMonth: func(hc string, d time.Time) string {
						return fmt.Sprintf("month-%s-%d", lang, d.Month())
					},
				})
			}
		})
	}
	for id := range 4 {
		wg.Go(func() {
			for i := range 400 {
				lang := langs[(id+i)%len(langs)]
				msgs := locales.In(lang)
				if got := msgs.DiffExpandAll(); got == "" {
					t.Errorf("empty DiffExpandAll for %s", lang)
				}
				if got := msgs.SortBy("Name"); got == "" {
					t.Errorf("empty SortBy for %s", lang)
				}
				if got := msgs.CalendarMonth(day); got == "" {
					t.Errorf("empty CalendarMonth for %s", lang)
				}
			}
		})
	}
	wg.Wait()

	for _, lang := range langs {
		msgs := locales.In(lang)
		if got := msgs.SortBy("Size"); got != "sort-"+lang+"-Size" {
			t.Errorf("In(%q).SortBy(Size) = %q, want %q", lang, got, "sort-"+lang+"-Size")
		}
		if got := msgs.DiffExpandAll(); got == "Expand all" {
			t.Errorf("In(%q).DiffExpandAll() fell back to source after Supply", lang)
		}
	}
}
