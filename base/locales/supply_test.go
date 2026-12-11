package locales_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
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

func TestJapaneseCatalogResolution(t *testing.T) {
	i18n.SetApp(i18n.NewCatalog("en", "ja", "zh-Hans"))
	defer i18n.SetApp(nil)

	var (
		sortBy, unchanged, expandAll, cmdPlaceholder string
		flow, rating, resultsZero, resultsMany       string
		smileys, eyeDropper                          string
	)
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sortBy = locales.SortBy(cx, "名前")
		unchanged = locales.DiffUnchangedLines(cx, 5)
		expandAll = locales.DiffExpandAll(cx)
		cmdPlaceholder = locales.CommandSearchPlaceholder(cx)
		flow = locales.FlowLabel(cx, 3, 2)
		rating = locales.RatingValue(cx, "4.5", 5)
		resultsZero = locales.ListResults(cx, 0)
		resultsMany = locales.ListResults(cx, 12)
		smileys = locales.EmojiCategorySmileys(cx)
		eyeDropper = locales.ColorEyeDropper(cx)
		return core.View{}
	}, nsgotest.Environment(core.Environment{Locale: "ja-JP"}))

	for _, c := range []struct {
		name, got, want string
	}{
		{"SortBy", sortBy, "名前で並べ替え"},
		{"DiffUnchangedLines", unchanged, "未変更の 5 行"},
		{"DiffExpandAll", expandAll, "すべて展開"},
		{"CommandSearchPlaceholder", cmdPlaceholder, "コマンドを検索…"},
		{"FlowLabel", flow, "3 個のノード、2 本のエッジ"},
		{"RatingValue", rating, "5 つ星のうち 4.5"},
		{"ListResults(0)", resultsZero, "結果なし"},
		{"ListResults(12)", resultsMany, "12 件の結果"},
		{"EmojiCategorySmileys", smileys, "スマイリーと感情"},
		{"ColorEyeDropper", eyeDropper, "画面から色を取得"},
	} {
		if c.got != c.want {
			t.Errorf("%s in ja-JP = %q, want %q", c.name, c.got, c.want)
		}
	}
}
