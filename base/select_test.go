package base_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// partsSelect is s laid out by parts: a trigger with its value, and a
// popup with a search field, the rows and what shows with none.
func partsSelect(s base.Select) base.Select {
	s.Parts, s.Label = true, "Fruit"
	if s.Items == nil {
		s.Items = fruit
	}
	s.Children = append([]core.Node{
		base.SelectTrigger{TestID: "trigger", Class: "data-placeholder:opacity-50", Style: core.Style{Width: core.Pt(120), Height: core.Pt(24)},
			Children: []core.Node{base.SelectValue{Placeholder: "Pick", TestID: "value"}}},
		base.SelectContent{TestID: "content", Children: []core.Node{
			base.SelectList{TestID: "list", Item: func(item func() base.SelectItemState) core.Node {
				return base.SelectOption{TestID: "row-" + item().Value, Class: "focus:opacity-50 selected:opacity-25",
					Style: core.Style{Height: core.Pt(20)}}
			}},
			base.SelectEmpty{Children: []core.Node{core.Text{Content: "None"}}},
			base.SelectStatus{TestID: "status", Loading: core.Text{Content: "Loading"}},
		}},
	}, s.Children...)
	return s
}

func TestSelectPartsPlacedByTheApp(t *testing.T) {
	var changes []base.SelectChange
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return partsSelect(base.Select{OnChange: func(c base.SelectChange) { changes = append(changes, c) }})
	}, desktop)
	if got := app.Find("id:value").Text; got != "Pick" {
		t.Fatalf("value shows %q, not the placeholder", got)
	}
	if app.Find("id:trigger").Style.Opacity != 0.5 {
		t.Fatal("the trigger is not in its placeholder state")
	}
	app.Key("Tab")
	app.Key("down")
	if !app.Exists("id:row-apple") || !app.Exists("id:content") {
		t.Fatal("Down did not open the app's popup")
	}
	if app.Find("id:row-apple").Style.Opacity != 0.5 {
		t.Fatal("the highlighted row is not in its focused state")
	}
	app.Press("id:row-plum")
	if len(changes) != 1 || *changes[0].Value != "plum" || changes[0].Reason != base.SelectChangeItemPress || changes[0].Press.Keyboard {
		t.Fatalf("changes = %+v", changes)
	}
	if app.Exists("id:row-apple") {
		t.Fatal("a choice left the list open")
	}
	if got := app.Find("id:value").Text; got != "Plum" {
		t.Fatalf("value shows %q", got)
	}
	if app.Find("id:trigger").Style.Opacity == 0.5 {
		t.Fatal("the trigger kept its placeholder state")
	}
}

func TestSelectRowsReadTheirState(t *testing.T) {
	var states = map[string]base.SelectItemState{}
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return base.Select{Parts: true, DefaultValue: "plum", DefaultOpen: true, Items: fruit, Children: []core.Node{base.SelectContent{Children: []core.Node{
			base.SelectSearch{TestID: "search"},
			base.SelectList{Item: func(func() base.SelectItemState) core.Node {
				return base.SelectOption{Children: []core.Node{core.Func(func(cx *core.Scope) core.Node {
					state := base.SelectItemStateOf(cx)
					return core.Text{ContentFunc: func() string {
						s := state()
						states[s.Value] = s
						return s.Title
					}}
				})}}
			}},
		}}}}
	}, desktop)
	if s := states["plum"]; !s.Selected || !s.Highlighted || s.Index != 2 {
		t.Fatalf("plum = %+v, want selected and highlighted", s)
	}
	if !states["pear"].Disabled {
		t.Fatal("pear is not disabled")
	}
	app.Type("id:search", "l")
	if m := states["plum"].Matches; !slices.Equal(m, []base.SelectMatch{{1, 2}}) {
		t.Fatalf("plum's matches = %v", m)
	}
}

func TestSelectMultipleAndSelectAll(t *testing.T) {
	var changes []base.SelectChange
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		s := partsSelect(base.Select{Multiple: true, OnChange: func(c base.SelectChange) { changes = append(changes, c) }})
		content := s.Children[1].(base.SelectContent)
		content.Children = append([]core.Node{base.SelectAll{TestID: "all", Children: []core.Node{core.Text{Content: "All"}}}}, content.Children...)
		s.Children[1] = content
		return s
	}, desktop)
	app.Press("id:trigger")
	app.Press("id:row-plum")
	app.Press("id:row-apple")
	if !app.Exists("id:row-apple") {
		t.Fatal("a choice of several closed the list")
	}
	if got := changes[len(changes)-1].Values; !slices.Equal(got, []string{"plum", "apple"}) {
		t.Fatalf("values = %v", got)
	}
	if got := app.Find("id:value").Text; got != "Plum, Apple" {
		t.Fatalf("value shows %q", got)
	}
	app.Press("id:row-plum")
	if got := changes[len(changes)-1].Values; !slices.Equal(got, []string{"apple"}) {
		t.Fatalf("a second press kept plum: %v", got)
	}
	app.Press("id:all")
	last := changes[len(changes)-1]
	if !slices.Equal(last.Values, []string{"apple", "plum"}) || last.Reason != base.SelectChangeSelectAll {
		t.Fatalf("select all = %+v, past the disabled pear", last)
	}
	app.Press("id:all")
	if last := changes[len(changes)-1]; len(last.Values) != 0 {
		t.Fatalf("select all again kept %v", last.Values)
	}
}

func TestSelectPressDragRelease(t *testing.T) {
	var value *string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return partsSelect(base.Select{NoItemAlign: true, OnChange: func(c base.SelectChange) { value = c.Value }})
	}, desktop)
	app.MouseDown("id:trigger", driver.MouseButtonLeft)
	if !app.Exists("id:row-plum") {
		t.Fatal("the button going down did not open the list")
	}
	app.Hover("id:row-plum")
	app.MouseUp("id:row-plum", driver.MouseButtonLeft)
	if value == nil || *value != "plum" {
		t.Fatalf("the release on plum chose %v", value)
	}
	if app.Exists("id:row-plum") {
		t.Fatal("the release left the list open")
	}
	// Released back on the trigger, it stays open.
	app.MouseDown("id:trigger", driver.MouseButtonLeft)
	app.Hover("id:row-apple")
	app.Hover("id:trigger")
	app.MouseUp("id:trigger", driver.MouseButtonLeft)
	app.Press("id:trigger")
	if !app.Exists("id:row-apple") || *value != "plum" {
		t.Fatalf("the release on the trigger closed the list or chose %v", *value)
	}
}

func TestSelectChangesSayWhy(t *testing.T) {
	var changes []base.SelectChange
	var cancels []base.Reason
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return partsSelect(base.Select{OnChange: func(c base.SelectChange) { changes = append(changes, c) },
			OnCancel: func(r base.Reason) { cancels = append(cancels, r) },
			Children: []core.Node{base.SelectClear{TestID: "clear", Children: []core.Node{core.Text{Content: "×"}}}}})
	}, desktop)
	app.Key("Tab")
	app.Key("p")
	if len(changes) != 1 || *changes[0].Value != "plum" || changes[0].Reason != base.SelectChangeTypeahead {
		t.Fatalf("typeahead = %+v", changes)
	}
	app.Key("down")
	app.Key("escape")
	if !slices.Equal(cancels, []base.Reason{base.ReasonCancel}) {
		t.Fatalf("cancels = %v", cancels)
	}
	app.Key("up")
	app.Key("up")
	app.Key("enter")
	if last := changes[len(changes)-1]; *last.Value != "apple" || last.Reason != base.SelectChangeKey || !last.Press.Keyboard {
		t.Fatalf("Return = %+v", last)
	}
	app.Press("id:clear")
	if last := changes[len(changes)-1]; last.Value != nil || last.Reason != base.SelectChangeClear {
		t.Fatalf("clear = %+v", last)
	}
	if app.Exists("id:clear") {
		t.Fatal("the clear button shows with no value")
	}
}

func TestSelectPopupStaysMountedAndSaysWhereItWent(t *testing.T) {
	popup := new(core.Ref)
	var at []base.SelectPosition
	makes := 0
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return base.Select{Parts: true, Items: fruit, KeepMounted: true, NoItemAlign: true, PopupRef: popup,
			OnPosition: func(p base.SelectPosition) { at = append(at, p) },
			Children: []core.Node{
				base.SelectTrigger{TestID: "trigger", Style: core.Style{Width: core.Pt(120), Height: core.Pt(24)}},
				base.SelectContent{Children: []core.Node{core.Func(func(*core.Scope) core.Node {
					makes++
					return base.SelectList{}
				})}},
			}}
	}, desktop, nsgotest.Size(400, 300))
	app.Press("id:trigger")
	if _, ok := popup.Bounds(); !ok {
		t.Fatal("PopupRef is not on the popup")
	}
	if len(at) == 0 {
		t.Fatal("OnPosition heard nothing")
	}
	p := at[len(at)-1]
	if p.Placement != core.PlaceBottom || p.Align != core.AlignStart || p.Anchor.Width != 120 || p.Available.Height <= 0 {
		t.Fatalf("position = %+v", p)
	}
	app.Key("escape")
	app.Press("id:trigger")
	if makes != 1 {
		t.Fatalf("the content was made %d times", makes)
	}
}

func TestSelectItemsLoadAndKeepTheirValue(t *testing.T) {
	more := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		pages := core.NewSignal(cx, 1)
		items := func() []base.SelectItem { return fruit()[:pages.Get()] }
		return partsSelect(base.Select{Items: items, DefaultValue: "kiwi", ValueTitle: func(v string) string { return strings.ToUpper(v) },
			OnLoadMore: func() {
				more++
				pages.Set(min(pages.GetUntracked()+1, 3))
			}})
	}, desktop)
	if got := app.Find("id:value").Text; got != "KIWI" {
		t.Fatalf("a value no item has shows %q", got)
	}
	app.Press("id:trigger")
	if more == 0 {
		t.Fatal("the list asked for no more")
	}
	if !app.Exists("id:row-plum") {
		t.Fatal("the items loaded did not show")
	}
}

func TestSelectStatusSaysItLoadsOrFailed(t *testing.T) {
	var loading, failure *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		loading, failure = core.NewSignal(cx, "yes"), core.NewSignal(cx, "")
		return partsSelect(base.Select{DefaultOpen: true, Items: func() []base.SelectItem { return nil },
			Loading: func() bool { return loading.Get() != "" }, Error: failure.Get})
	}, desktop)
	if !app.Exists("text:Loading") || app.Exists("text:None") {
		t.Fatal("loading shows no status, or the empty list")
	}
	app.Post(func() {
		loading.Set("")
		failure.Set("Offline")
	})
	app.Settle()
	if !app.Exists("text:Offline") || !app.Exists("role:status") {
		t.Fatal("the failure is not the status")
	}
	app.Post(func() { failure.Set("") })
	app.Settle()
	if !app.Exists("text:None") || app.Exists("id:status") {
		t.Fatal("the empty list did not show once the items came")
	}
}

func TestComboboxPartsPlacedByTheApp(t *testing.T) {
	var changes []base.SelectChange
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return base.Combobox{Parts: true, Items: fruit, Label: "Fruit", OnChange: func(c base.SelectChange) { changes = append(changes, c) }, Children: []core.Node{
			base.ComboboxInput{TestID: "input", Placeholder: "Pick"},
			base.ComboboxTrigger{TestID: "open", Children: []core.Node{core.Text{Content: "▾"}}},
			base.ComboboxClear{TestID: "clear", Children: []core.Node{core.Text{Content: "×"}}},
			base.SelectContent{Children: []core.Node{base.SelectList{Item: func(item func() base.SelectItemState) core.Node {
				return base.SelectOption{TestID: "row-" + item().Value}
			}}}},
		}}
	}, desktop)
	app.Press("id:open")
	app.Press("id:row-plum")
	if len(changes) != 1 || changes[0].Values[0] != "plum" || app.Find("id:input").Text != "Plum" {
		t.Fatalf("changes = %+v, input %q", changes, app.Find("id:input").Text)
	}
	app.Press("id:clear")
	if last := changes[len(changes)-1]; len(last.Values) != 0 || last.Reason != base.SelectChangeClear {
		t.Fatalf("clear = %+v", last)
	}
}

// autocomplete is a combobox whose value is its text.
func autocomplete(c base.Combobox) base.Combobox {
	c.Autocomplete, c.Label = true, "Fruit"
	if c.Items == nil {
		c.Items = fruit
	}
	return c
}

func TestComboboxAutocompleteTakesFreeText(t *testing.T) {
	var queries, submits []string
	changed := false
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return autocomplete(base.Combobox{SubmitOnSelect: true, OpenOnFocus: true, Filter: base.FilterPrefix,
			OnChange:      func(base.SelectChange) { changed = true },
			OnQueryChange: func(q string) { queries = append(queries, q) },
			OnSubmit:      func(text string) { submits = append(submits, text) }})
	}, desktop)
	app.Key("Tab")
	if !app.Exists("role:option Plum") {
		t.Fatal("the focus did not open the list")
	}
	app.Type("label:Fruit", "pl")
	if app.Exists("role:option Apple") || !app.Exists("role:option Plum") {
		t.Fatal("a prefix filter showed what does not start with the text")
	}
	app.Key("enter")
	if !slices.Equal(submits, []string{"pl"}) || changed {
		t.Fatalf("Return with nothing highlighted submitted %v (changed %v)", submits, changed)
	}
	app.Key("down")
	app.Key("down")
	app.Key("enter")
	if got := app.Find("label:Fruit").Text; got != "Plum" {
		t.Fatalf("the choice left %q", got)
	}
	if !slices.Equal(submits, []string{"pl", "Plum"}) || queries[len(queries)-1] != "Plum" {
		t.Fatalf("submits %v, queries %v", submits, queries)
	}
}

func TestComboboxInlineCompletion(t *testing.T) {
	var queries []string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return autocomplete(base.Combobox{InlineComplete: true, OnQueryChange: func(q string) { queries = append(queries, q) }})
	}, desktop)
	app.Type("label:Fruit", "a")
	field := app.Find("label:Fruit")
	if field.Text != "apple" || field.Selection != (driver.TextRange{Start: 1, End: 5}) {
		t.Fatalf("field %q selecting %+v", field.Text, field.Selection)
	}
	app.Key("end")
	if field := app.Find("label:Fruit"); field.Text != "apple" || queries[len(queries)-1] != "apple" {
		t.Fatalf("End left %q, queries %v", field.Text, queries)
	}
	app.Clear("label:Fruit")
	app.Type("label:Fruit", "p")
	if got := app.Find("label:Fruit").Text; got != "plum" {
		t.Fatalf("field %q", got)
	}
	// Backspace drops the completion and keeps what was typed.
	app.KeyPress("label:Fruit", "Backspace")
	if got := app.Find("label:Fruit").Text; got != "p" {
		t.Fatalf("Backspace left %q", got)
	}
}

// Typing completes to the item starting with the text, not the first
// match, whether typing opens the list or it is open, and whether the
// query is the combobox's own or the app's.
func TestComboboxInlineCompletesTheItemStartingWithTheText(t *testing.T) {
	cities := func() []base.SelectItem {
		return []base.SelectItem{{Value: "a", Title: "Amsterdam"}, {Value: "t", Title: "Tokyo"}}
	}
	for _, controlled := range []bool{false, true} {
		for _, open := range []bool{false, true} {
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				c := autocomplete(base.Combobox{InlineComplete: true, Items: cities, DefaultOpen: open})
				if controlled {
					query := core.NewSignal(cx, "")
					c.Query = func() *string { q := query.Get(); return &q }
					c.OnQueryChange = query.Set
				}
				return c
			}, desktop)
			app.Type("label:Fruit", "t")
			if field := app.Find("label:Fruit"); field.Text != "tokyo" || field.Selection != (driver.TextRange{Start: 1, End: 5}) {
				t.Errorf("controlled %v, open %v: field %q selecting %+v", controlled, open, field.Text, field.Selection)
			}
		}
	}
}

func TestComboboxFiltersAsTheAppSays(t *testing.T) {
	items := func() []base.SelectItem {
		return []base.SelectItem{{Value: "a", Title: "Green Apple"}, {Value: "b", Title: "Pineapple"}, {Value: "c", Title: "Grape"}}
	}
	cases := []struct {
		name  string
		c     base.Combobox
		typed string
		shows []string
	}{
		{"contains", base.Combobox{}, "apple", []string{"Green Apple", "Pineapple"}},
		{"word start", base.Combobox{Filter: base.FilterWordStart}, "apple", []string{"Green Apple"}},
		{"prefix", base.Combobox{Filter: base.FilterPrefix}, "gr", []string{"Green Apple", "Grape"}},
		{"fuzzy", base.Combobox{Filter: base.FilterFuzzy}, "pnpl", []string{"Pineapple"}},
		{"none", base.Combobox{Filter: base.FilterNone}, "zzz", []string{"Green Apple", "Pineapple", "Grape"}},
		{"match", base.Combobox{Match: func(item base.SelectItem, q string) bool { return item.Value == q }}, "b", []string{"Pineapple"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.c
			c.Items, c.Label = items, "Fruit"
			app := nsgotest.Start(t, func(*core.Scope) core.Node { return c }, desktop)
			app.Type("label:Fruit", tc.typed)
			var shows []string
			for _, v := range app.Query("role:option") {
				shows = append(shows, v.Props.Label)
			}
			if !slices.Equal(shows, tc.shows) {
				t.Fatalf("shows %v, want %v", shows, tc.shows)
			}
		})
	}
}

func TestComboboxAnnouncesHowManyMatch(t *testing.T) {
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return base.Combobox{Items: fruit, Label: "Fruit"}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS, ScreenReader: true}))
	app.Type("label:Fruit", "pl")
	app.Advance(time.Second)
	if n := len(app.Announced); n == 0 || app.Announced[n-1] != "2 results" {
		t.Fatalf("announced %q", app.Announced)
	}
}
