package widget

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// read returns the timeline written in dir, and the names of the images
// beside it.
func read(t *testing.T, dir string) (timeline, []string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, timelineFile))
	if err != nil {
		t.Fatal(err)
	}
	var tl timeline
	if err := json.Unmarshal(data, &tl); err != nil {
		t.Fatal(err)
	}
	var images []string
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if strings.HasPrefix(f.Name(), imagePrefix) {
			images = append(images, f.Name())
		} else if f.Name() != timelineFile {
			t.Errorf("%s left in the kind's directory", f.Name())
		}
	}
	return tl, images
}

func TestTimeline(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "counter")
	now := time.Unix(1_800_000_000, 500_000_000)
	later := now.Add(time.Hour)
	err := writeTimeline(dir, []Entry{
		{Date: later, View: Text{Content: "later"}, URL: "https://example.com/later"},
		{
			View: Column{
				Style: Style{FontSize: 20, FontDesign: Rounded, Gap: 2, AlignItems: AlignStart, Padding: core.All(8), FillWidth: true, FillHeight: true},
				Children: []View{
					Text{Content: "Count", Style: Style{TextStyle: Caption}},
					Text{Content: "42", Style: Style{FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
					Row{Style: Style{Gap: 4}, Children: []View{Symbol{Name: "star.fill"}, Text{Content: "x", Style: Style{FontSize: 12}}}},
					nil,
				},
			},
			Families:   map[Family]View{Small: Text{Content: "small"}, Large: nil},
			Background: Rectangle{Fill: RGB(0x336699).Dark(RGB(0x000000))},
		},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	tl, images := read(t, dir)
	if tl.V != timelineVersion || len(tl.Entries) != 2 || len(images) != 0 {
		t.Fatalf("timeline = %+v, images %v", tl, images)
	}
	first, second := tl.Entries[0], tl.Entries[1]
	if first.Date != 1_800_000_000.5 || second.Date != 1_800_003_600.5 || second.URL != "https://example.com/later" {
		t.Errorf("entries out of order, or zero date not now: %+v", tl.Entries)
	}
	if len(first.Families) != 1 || first.Families[Small].Text != "small" {
		t.Errorf("families = %+v, want small alone", first.Families)
	}
	col := first.View
	if col.T != "column" || col.Font != nil || *col.Gap != 2 || col.Items != "start" || !col.FillW || !col.FillH || *col.Padding != [4]float64{8, 8, 8, 8} {
		t.Errorf("column = %+v", col)
	}
	if len(col.Children) != 3 {
		t.Fatalf("children = %d, want the nil view left out", len(col.Children))
	}
	label, count, row := col.Children[0], col.Children[1], col.Children[2]
	// Texts take the font of the views holding them.
	if f := label.Font; f.Size != nil || f.Style != "caption" || f.Design != "rounded" {
		t.Errorf("label font = %+v, want caption, rounded", f)
	}
	if f := count.Font; *f.Size != 20 || f.Weight != 700 || !f.Digits || f.Design != "rounded" {
		t.Errorf("count font = %+v, want 20 bold rounded with tabular digits", f)
	}
	if f := row.Children[0].Font; *f.Size != 20 || f.Weight != 0 {
		t.Errorf("symbol font = %+v, want the column's", f)
	}
	if f := row.Children[1].Font; *f.Size != 12 {
		t.Errorf("small text font = %+v", f)
	}
	if bg := first.BG; bg.T != "rectangle" || bg.Color == nil || bg.Color.Dark == nil {
		t.Errorf("background = %+v", bg)
	}
}

func TestImages(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "photo")
	png := []byte("\x89PNG one")
	file := filepath.Join(t.TempDir(), "two.jpg")
	if err := os.WriteFile(file, []byte("\xff\xd8 two"), 0o644); err != nil {
		t.Fatal(err)
	}
	pic := Image{Data: png, Cover: true}
	if err := writeTimeline(dir, []Entry{{View: Stack{Children: []View{pic, Image{File: file}, pic}}}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	tl, images := read(t, dir)
	kids := tl.Entries[0].View.Children
	if len(images) != 2 || kids[0].Image != kids[2].Image || kids[0].Image == kids[1].Image || !slices.Contains(images, kids[1].Image) {
		t.Fatalf("images %v for %+v, want one file per picture", images, kids)
	}
	if !kids[0].Cover || kids[1].Cover {
		t.Errorf("covers = %v, %v", kids[0].Cover, kids[1].Cover)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, kids[1].Image)); string(data) != "\xff\xd8 two" {
		t.Errorf("image file holds %q", data)
	}

	// A new timeline takes away the images it no longer shows.
	if err := writeTimeline(dir, []Entry{{View: pic}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, images := read(t, dir); !slices.Equal(images, []string{kids[0].Image}) {
		t.Errorf("images after the update = %v, want %s alone", images, kids[0].Image)
	}
	if err := writeTimeline(dir, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if tl, images := read(t, dir); len(tl.Entries) != 0 || len(images) != 0 {
		t.Errorf("an empty timeline left %+v and %v", tl, images)
	}

	if err := writeTimeline(dir, []Entry{{View: Image{File: filepath.Join(dir, "missing")}}}, time.Now()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an image that cannot be read = %v", err)
	}
}

func TestWriteTimelineConcurrent(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "nowplaying")
	otherDir := filepath.Join(root, "weather")
	const workers = 8
	const iters = 25

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	recordErr := func(err error) {
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}
	}

	for w := range workers {
		wg.Go(func() {
			for i := range iters {
				imgA := []byte(fmt.Sprintf("\x89PNG worker=%d iter=%d primary", w, i))
				imgB := []byte(fmt.Sprintf("\x89PNG worker=%d iter=%d bg", w, i))
				err := writeTimeline(dir, []Entry{{
					View:       Image{Data: imgA},
					Background: Image{Data: imgB, Cover: true},
				}}, time.Unix(1_800_000_000+int64(i), 0))
				recordErr(err)
			}
		})
	}
	// Also update an independent kind directory concurrently to verify per-kind isolation.
	wg.Go(func() {
		for i := range iters {
			err := writeTimeline(otherDir, []Entry{{
				View: Image{Data: []byte(fmt.Sprintf("\x89PNG weather=%d", i))},
			}}, time.Unix(1_800_000_000+int64(i), 0))
			recordErr(err)
		}
	})
	wg.Wait()

	if len(errs) > 0 {
		t.Fatalf("concurrent writeTimeline returned %d errors, first: %v", len(errs), errs[0])
	}

	for _, d := range []string{dir, otherDir} {
		tl, images := read(t, d)
		if len(tl.Entries) != 1 {
			t.Fatalf("%s: entries = %d, want 1", d, len(tl.Entries))
		}
		referenced := map[string]bool{}
		var collect func(n *node)
		collect = func(n *node) {
			if n == nil {
				return
			}
			if n.Image != "" {
				referenced[n.Image] = true
			}
			for _, c := range n.Children {
				collect(c)
			}
		}
		collect(tl.Entries[0].View)
		collect(tl.Entries[0].BG)
		if len(referenced) == 0 {
			t.Fatalf("%s: final timeline referenced no images", d)
		}
		for name := range referenced {
			if !slices.Contains(images, name) {
				t.Errorf("%s: timeline references missing image %s (present: %v)", d, name, images)
			}
			if _, err := os.Stat(filepath.Join(d, name)); err != nil {
				t.Errorf("%s: stat %s: %v", d, name, err)
			}
		}
		if len(images) != len(referenced) {
			t.Errorf("%s: directory has %d images %v, want %d referenced", d, len(images), images, len(referenced))
		}
	}
}

func TestValues(t *testing.T) {
	e := &encoder{images: map[string][]byte{}}
	for _, c := range []struct {
		v    View
		want float64
	}{{Progress{Value: 2}, 1}, {Gauge{Value: -1}, 0}, {Progress{Value: 0.25}, 0.25}} {
		n, _ := e.node(c.v, nil)
		if *n.Value != c.want {
			t.Errorf("%+v = %v, want %v", c.v, *n.Value, c.want)
		}
	}
	n, _ := e.node(Date{Time: time.Unix(10, 0), Format: Timer}, nil)
	if *n.Date != 10 || n.DateStyle != "timer" {
		t.Errorf("date = %+v", n)
	}
	n, _ = e.node(Text{Content: "a", Style: Style{TextAlign: core.TextAlignCenter, MaxLines: 2, MinScale: 0.5, Link: "https://example.com", Accented: true}}, nil)
	if n.TextAlign != "center" || *n.MaxLines != 2 || *n.MinScale != 0.5 || n.Link != "https://example.com" || !n.Accent {
		t.Errorf("text = %+v", n)
	}
}

func TestColors(t *testing.T) {
	for _, c := range []struct {
		c    Color
		want string
	}{
		{Color{}, `null`},
		{RGB(0xffffff), `{"r":1,"g":1,"b":1,"a":1}`},
		{RGB(0x336699), `{"r":0.2,"g":0.4,"b":0.6,"a":1}`},
		{RGBA(0x000000, 0.5), `{"r":0,"g":0,"b":0,"a":0.502}`},
		{RGBA(0xff0000, 0.5).Dark(RGB(0x00ff00)), `{"r":1,"g":0,"b":0,"a":0.502,"dark":{"r":0,"g":1,"b":0,"a":1}}`},
		{Secondary, `{"r":0,"g":0,"b":0,"a":1,"name":"secondary"}`},
		{Primary.Dark(RGB(0xffffff)), `{"r":0,"g":0,"b":0,"a":1,"name":"primary","dark":{"r":1,"g":1,"b":1,"a":1}}`},
	} {
		got, err := json.Marshal(encodeColor(c.c))
		if err != nil || string(got) != c.want {
			t.Errorf("%+v = %s, %v, want %s", c.c, got, err, c.want)
		}
	}
}

func TestUpdate(t *testing.T) {
	if err := Update("no/slash"); err == nil {
		t.Error("Update took a kind with a slash")
	}
	err := Update("counter", Entry{View: Text{Content: "1"}})
	switch runtime.GOOS {
	case "darwin", "ios", "android":
		// A test is no app built with its widgets.
		if !errors.Is(err, ErrNoWidgets) || Available() {
			t.Errorf("Update outside an app = %v, want ErrNoWidgets", err)
		}
	default:
		if !errors.Is(err, errors.ErrUnsupported) || Available() {
			t.Errorf("Update on %s = %v, want ErrUnsupported", runtime.GOOS, err)
		}
	}
}

// TestCurrentEntry checks the entry a HarmonyOS card shows: the last whose date passed, with zero dates as now, or the earliest when every one is still to come.
func TestCurrentEntry(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	text := func(s string) View { return Text{Content: s} }
	cases := []struct {
		name    string
		entries []Entry
		want    string
	}{
		{"future first", []Entry{{Date: now.Add(time.Hour), View: text("kickoff")}, {View: text("live")}}, "live"},
		{"several past", []Entry{{Date: now.Add(-5 * time.Minute), View: text("current")}, {Date: now.Add(-time.Hour), View: text("old")}}, "current"},
		{"zero dates", []Entry{{View: text("first")}, {View: text("second")}, {Date: now.Add(-time.Minute), View: text("earlier")}}, "second"},
		{"all future", []Entry{{Date: now.Add(2 * time.Hour), View: text("later")}, {Date: now.Add(time.Hour), View: text("sooner")}}, "sooner"},
	}
	for _, c := range cases {
		got, ok := currentEntry(c.entries, now)
		if !ok {
			t.Errorf("%s: no entry", c.name)
			continue
		}
		if s := got.View.(Text).Content; s != c.want {
			t.Errorf("%s: current entry %q, want %q", c.name, s, c.want)
		}
	}
	if _, ok := currentEntry(nil, now); ok {
		t.Error("no entries gave a current entry")
	}
}
