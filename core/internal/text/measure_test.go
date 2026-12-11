package text

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type stubPrepared struct {
	measures *int
	size     driver.Size
}

func (p stubPrepared) Measure(width driver.Points) driver.Size {
	*p.measures++
	if !width.IsAuto() && width < p.size.Width {
		return driver.Size{Width: width, Height: p.size.Height * 2}
	}
	return p.size
}

func (stubPrepared) Layout(driver.Size) driver.TextLayout { return nil }
func (stubPrepared) Release()                             {}

type stubEngine struct {
	prepares *int
	measures *int
}

func (e stubEngine) Prepare(at *driver.AttributedText) driver.PreparedText {
	*e.prepares++
	return stubPrepared{
		measures: e.measures,
		size:     driver.Size{Width: driver.Points(len(at.Text) * 8), Height: 14},
	}
}

func TestMeasureCacheCachesAndPromotes(t *testing.T) {
	c := NewMeasureCache()
	measures := 0
	p := stubPrepared{measures: &measures, size: driver.Size{Width: 40, Height: 14}}
	h := c.Hash(&driver.AttributedText{Text: "hello"})

	s1 := c.Size(h, p, 100)
	s2 := c.Size(h, p, 100)
	if s1 != s2 || measures != 1 {
		t.Fatalf("second lookup measured %d times (%v vs %v), want 1", measures, s1, s2)
	}

	// Auto width uses a distinct key (handling NaN safely).
	sAuto := c.Size(h, p, driver.Auto)
	if sAuto != s1 || measures != 2 {
		t.Fatalf("Auto lookup measured %d times (%v), want 2", measures, sAuto)
	}

	// Rotate into old generation, then promote back to current generation.
	for i := range MeasureCacheSize {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprintf("fill-%d", i)}), p, 100)
	}
	beforePromote := measures
	if got := c.Size(h, p, 100); got != s1 || measures != beforePromote {
		t.Fatalf("old-gen hit remeasured: %d -> %d", beforePromote, measures)
	}
	// Another full rotation must preserve the promoted entry.
	for i := range MeasureCacheSize {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprintf("fill2-%d", i)}), p, 100)
	}
	beforeSecond := measures
	if got := c.Size(h, p, 100); got != s1 || measures != beforeSecond {
		t.Fatalf("promoted entry was evicted: %d -> %d", beforeSecond, measures)
	}
}

func TestMeasureCacheIsBounded(t *testing.T) {
	c := NewMeasureCache()
	measures := 0
	p := stubPrepared{measures: &measures, size: driver.Size{Width: 10, Height: 10}}
	for i := range MeasureCacheSize * 3 {
		c.Size(c.Hash(&driver.AttributedText{Text: fmt.Sprint(i)}), p, 100)
	}
	if n := c.Len(); n > 2*MeasureCacheSize {
		t.Fatalf("cache holds %d entries, want <= %d", n, 2*MeasureCacheSize)
	}
}

func TestMeasureCacheWordCachesPreparations(t *testing.T) {
	c := NewMeasureCache()
	prepares, measures := 0, 0
	eng := stubEngine{prepares: &prepares, measures: &measures}
	st := driver.TextStyle{Font: driver.Font{Size: 14}}

	w1 := c.Word(eng, "world", st)
	w2 := c.Word(eng, "world", st)
	if w1 != 40 || w2 != 40 || prepares != 1 || measures != 1 {
		t.Fatalf("Word = (%v, %v), prepares=%d measures=%d; want 40, 1, 1", w1, w2, prepares, measures)
	}
}

func TestMeasureCacheHashIgnoresColorsAndTracksLayoutProps(t *testing.T) {
	c := NewMeasureCache()
	base := driver.AttributedText{
		Text:  "price",
		Style: driver.TextStyle{Font: driver.Font{Size: 14}, Color: 0x111111ff, DecorationColor: 0x222222ff},
	}
	recolored := base
	recolored.Style.Color = 0xff0000ff
	recolored.Style.DecorationColor = 0x00ff00ff
	if c.Hash(&base) != c.Hash(&recolored) {
		t.Fatal("Hash differed for color-only change")
	}

	diffLines := base
	diffLines.MaxLines = 2
	if c.Hash(&base) == c.Hash(&diffLines) {
		t.Fatal("Hash ignored MaxLines")
	}

	diffFeatures := base
	diffFeatures.Style.Font.Features = map[string]int{"tnum": 1}
	if c.Hash(&base) == c.Hash(&diffFeatures) {
		t.Fatal("Hash ignored Font.Features")
	}
}
