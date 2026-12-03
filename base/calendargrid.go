package base

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
)

type calendarMode uint8

const (
	calendarDays calendarMode = iota
	calendarMonths
	calendarYears
)

// calendarOptions are what a Calendar adds to the grid a date picker
// shares.
type calendarOptions struct {
	multiple     bool
	dates        func() []time.Time
	deselectable bool
	readOnly     func() bool
	month        func() time.Time
	defaultMonth time.Time
	onMonth      func(month time.Time, reason CalendarReason)
	onRangeStart func(start time.Time)
}

// calendarGrid is a calendar's state: the shown page, the view and where
// the keyboard is. Its days are one Tab stop, the cursor's.
type calendarGrid struct {
	cx     *core.Scope
	config CalendarConfig
	opts   calendarOptions
	// value is the committed value, and shown the value as the days show
	// it, with half a range; picked is shown's of Multiple.
	value    func() DateValue
	shown    *core.Signal[DateValue]
	picked   *core.Signal[[]time.Time]
	view     *core.Signal[calendarMode]
	ownPage  *core.Signal[time.Time]
	page     *core.Memo[time.Time]
	yearPage *core.Signal[int]
	today    time.Time
	min, max time.Time
	// cursor is the day the keyboard is on, focusTo where it goes next,
	// and hover the day under the pointer.
	cursor, focusTo, hover *core.Signal[time.Time]
	// preview is the range a half range would make with the day hovered
	// or focused, its ends in order, zero for none.
	preview     *core.Memo[[2]time.Time]
	lit         [calendarLit]*core.Signal[time.Time]
	daysFocused *core.Signal[bool]
	// focusedCell is the cell with the focus, -1 none, and moving says
	// the keyboard goes from one to another.
	focusedCell int
	moving      bool
}

func monthOf(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
}

// addMonths is t n months on, at the end of a month too short for its day.
func addMonths(t time.Time, n int) time.Time {
	first := monthOf(t).AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// calendarToday is the day a calendar marks today: config's, else the
// wall time's day in its time zone.
func calendarToday(cx *core.Scope, config CalendarConfig) time.Time {
	if !config.Today.IsZero() {
		return midnight(config.Today)
	}
	now := cx.WallTime()
	if config.TimeZone != nil {
		now = now.In(config.TimeZone)
	}
	return midnight(now)
}

func newCalendarGrid(cx *core.Scope, config CalendarConfig, value func() DateValue, opts calendarOptions) *calendarGrid {
	if config.FirstDayOfWeek == 0 {
		config.FirstDayOfWeek = core.Untracked(cx, func() int { return i18n.Regional(cx).FirstDayOfWeek })
	}
	if opts.dates == nil {
		opts.dates = func() []time.Time { return nil }
	}
	start := core.Untracked(cx, value)
	dates := core.Untracked(cx, opts.dates)
	g := &calendarGrid{cx: cx, config: config, opts: opts, value: value, shown: core.NewSignal(cx, start),
		picked: core.NewSignalFunc(cx, dates, sameDays), view: core.NewSignal(cx, calendarDays), yearPage: core.NewSignal(cx, 0),
		today: calendarToday(cx, config), min: midnight(config.Min), max: midnight(config.Max),
		cursor: core.NewSignal(cx, time.Time{}), focusTo: core.NewSignal(cx, time.Time{}), hover: core.NewSignal(cx, time.Time{}),
		daysFocused: core.NewSignal(cx, false), focusedCell: -1}
	page := g.today
	switch {
	case !opts.defaultMonth.IsZero():
		page = opts.defaultMonth
	case start.IsSet():
		page = start.Start
	case len(dates) > 0:
		page = dates[0]
	}
	g.ownPage = core.NewSignal(cx, g.clampPage(monthOf(page)))
	g.page = core.NewMemo(cx, func() time.Time {
		if opts.month != nil {
			return monthOf(opts.month())
		}
		return g.ownPage.Get()
	})
	for i := range g.lit {
		g.lit[i] = core.NewSignal(cx, time.Time{})
	}
	first := true
	cx.Effect(func() {
		date, days := value(), opts.dates()
		if first {
			first = false
			return
		}
		cx.Untrack(func() {
			g.picked.Set(days)
			g.show(date, CalendarReasonValue)
		})
	})
	// The stop's two days wake, however many are shown.
	var was time.Time
	cx.Effect(func() {
		stop := g.stop()
		if stop == was {
			return
		}
		old := was
		was = stop
		cx.Untrack(func() {
			cx.Batch(func() {
				if !old.IsZero() {
					g.litOf(old).Set(time.Time{})
				}
				g.litOf(stop).Set(stop)
			})
		})
	})
	// Leaving the days forgets where the keyboard was.
	cx.Effect(func() {
		if !g.daysFocused.Get() {
			cx.Untrack(func() { g.cursor.Set(time.Time{}) })
		}
	})
	g.preview = core.NewMemo(cx, func() [2]time.Time {
		v := g.shown.Get()
		if !v.half() {
			return [2]time.Time{}
		}
		to := g.hover.Get()
		if to.IsZero() && g.daysFocused.Get() {
			to = g.cursor.Get()
		}
		if to.IsZero() || g.disabled(to) || g.unavailable(to) || !g.rules().ends(v.Start, to) {
			return [2]time.Time{}
		}
		return [2]time.Time{earlier(v.Start, to), later(v.Start, to)}
	})
	return g
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func (g *calendarGrid) litOf(day time.Time) *core.Signal[time.Time] {
	return g.lit[int(day.Unix()/86400%calendarLit+calendarLit)%calendarLit]
}

// show shows date, turning the months to its start when they do not show
// it.
func (g *calendarGrid) show(date DateValue, reason CalendarReason) {
	g.shown.Set(date)
	if date.IsSet() {
		g.reveal(date.Start, reason)
	}
}

func (g *calendarGrid) months() int { return max(g.config.NumberOfMonths, 1) }

// clampPage is month, or the nearest first month that shows no month
// wholly outside Min and Max.
func (g *calendarGrid) clampPage(month time.Time) time.Time {
	if !g.max.IsZero() {
		if last := monthOf(g.max).AddDate(0, 1-g.months(), 0); month.After(last) {
			month = last
		}
	}
	if !g.min.IsZero() && month.Before(monthOf(g.min)) {
		month = monthOf(g.min)
	}
	return month
}

// turn shows the months from month's, as far as Min and Max allow,
// reporting why, and has the screen reader say them when the user turned
// them.
func (g *calendarGrid) turn(month time.Time, reason CalendarReason) {
	month = g.clampPage(monthOf(month))
	if month == g.page.GetUntracked() {
		return
	}
	if g.opts.month == nil {
		g.ownPage.Set(month)
	}
	if g.opts.onMonth != nil {
		g.opts.onMonth(month, reason)
	}
	if reason != CalendarReasonValue {
		g.cx.Announce(g.monthsText(month))
	}
}

// monthsText is the months shown from page, by name.
func (g *calendarGrid) monthsText(page time.Time) string {
	names := make([]string, g.months())
	for m := range names {
		names[m] = locales.CalendarMonth(g.cx, page.AddDate(0, m, 0))
	}
	return strings.Join(names, " – ")
}

// step is how many months Previous and Next turn.
func (g *calendarGrid) step() int {
	if g.config.PageBy == CalendarPageByVisible {
		return g.months()
	}
	return 1
}

// canTurn reports whether the months may turn by n.
func (g *calendarGrid) canTurn(n int) bool {
	page := g.page.Get()
	return g.clampPage(page.AddDate(0, n, 0)) != page
}

// reveal turns the months to day's when they do not show it.
func (g *calendarGrid) reveal(day time.Time, reason CalendarReason) {
	if g.shows(day) {
		return
	}
	month := monthOf(day)
	if day.Before(g.page.GetUntracked()) {
		g.turn(month, reason)
	} else {
		g.turn(month.AddDate(0, 1-g.months(), 0), reason)
	}
}

func (g *calendarGrid) years() [2]int {
	if r := g.config.YearRange; r != [2]int{} {
		return r
	}
	return [2]int{g.today.Year() - 50, g.today.Year() + 50}
}

// disabled reports whether day takes no focus and no press: one
// DisabledMatcher matches, or outside Min and Max.
func (g *calendarGrid) disabled(day time.Time) bool {
	return !g.min.IsZero() && day.Before(g.min) || !g.max.IsZero() && day.After(g.max) ||
		g.config.DisabledMatcher != nil && g.config.DisabledMatcher(day)
}

// unavailable reports whether day takes the focus but no press.
func (g *calendarGrid) unavailable(day time.Time) bool {
	return g.config.UnavailableMatcher != nil && g.config.UnavailableMatcher(day)
}

func (g *calendarGrid) rules() rangeRules {
	r := rangeRules{minDays: g.config.MinDays, maxDays: g.config.MaxDays, deselectable: g.opts.deselectable}
	if !g.config.AllowUnavailable {
		r.blocked = g.unavailable
	}
	return r
}

// pick picks day, reporting the value once it is complete, or cleared.
func (g *calendarGrid) pick(day time.Time, reason CalendarReason, changed func(CalendarChange)) {
	if core.Untracked(g.cx, func() bool { return g.disabled(day) || g.unavailable(day) || is(g.opts.readOnly) }) {
		return
	}
	if g.opts.multiple {
		next := toggledDay(g.picked.GetUntracked(), day)
		g.cx.Batch(func() {
			g.picked.Set(next)
			g.reveal(day, reason)
		})
		changed(CalendarChange{Dates: next, Reason: reason})
		return
	}
	next := core.Untracked(g.cx, func() DateValue { return g.shown.GetUntracked().picked(day, g.rules()) })
	g.show(next, reason)
	switch {
	case next.Complete() || !next.IsSet():
		changed(CalendarChange{Value: next, Reason: reason})
	case next.half() && g.opts.onRangeStart != nil:
		g.opts.onRangeStart(next.Start)
	}
}

// cancel drops a half range.
func (g *calendarGrid) cancel() { g.shown.Set(core.Untracked(g.cx, g.value)) }

// toggledDay is days, sorted, with day added, or taken out when it holds it.
func toggledDay(days []time.Time, day time.Time) []time.Time {
	at, found := slices.BinarySearchFunc(days, day, time.Time.Compare)
	if found {
		return slices.Delete(slices.Clone(days), at, at+1)
	}
	return slices.Insert(slices.Clone(days), at, day)
}

func sameDays(a, b []time.Time) bool { return slices.EqualFunc(a, b, time.Time.Equal) }

// sortedDays is days at midnight, in order, each once.
func sortedDays(days []time.Time) []time.Time {
	out := make([]time.Time, 0, len(days))
	for _, d := range days {
		if !d.IsZero() {
			out = append(out, midnight(d))
		}
	}
	slices.SortFunc(out, time.Time.Compare)
	return slices.Compact(out)
}

func (g *calendarGrid) shows(day time.Time) bool {
	first := g.page.GetUntracked()
	return !day.Before(first) && day.Before(first.AddDate(0, g.months(), 0))
}

// stop is the day Tab reaches: the cursor's, else a selected one shown,
// else today, else the first that can be picked, else the first that
// takes the focus, else the page's first.
func (g *calendarGrid) stop() time.Time {
	if day := g.cursor.Get(); !day.IsZero() {
		return day
	}
	page := g.page.Get()
	last := page.AddDate(0, g.months(), 0)
	stops := func(d time.Time) bool { return !d.IsZero() && !d.Before(page) && d.Before(last) && !g.disabled(d) }
	if g.opts.multiple {
		for _, d := range g.picked.Get() {
			if stops(d) {
				return d
			}
		}
	} else if start := g.shown.Get().Start; stops(start) {
		return start
	}
	if stops(g.today) {
		return g.today
	}
	for d := page; d.Before(last); d = d.AddDate(0, 0, 1) {
		if !g.disabled(d) && !g.unavailable(d) {
			return d
		}
	}
	for d := page; d.Before(last); d = d.AddDate(0, 0, 1) {
		if !g.disabled(d) {
			return d
		}
	}
	return page
}

func (g *calendarGrid) focusDays() { g.focusTo.Set(core.Untracked(g.cx, g.stop)) }

// moveTo moves the keyboard to day, or the nearest day past it that takes
// the focus, stopping at Min and Max and turning the months.
func (g *calendarGrid) moveTo(day time.Time) {
	from := core.Untracked(g.cx, g.stop)
	dir := 1
	if day.Before(from) {
		dir = -1
	}
	if !g.min.IsZero() && day.Before(g.min) {
		day = g.min
	}
	if !g.max.IsZero() && day.After(g.max) {
		day = g.max
	}
	inside := func(d time.Time) bool {
		return (g.min.IsZero() || !d.Before(g.min)) && (g.max.IsZero() || !d.After(g.max))
	}
	disabled := func(d time.Time) bool { return core.Untracked(g.cx, func() bool { return g.disabled(d) }) }
	for i := 0; i < 366 && disabled(day); i++ {
		next := day.AddDate(0, 0, dir)
		if !inside(next) {
			break
		}
		day = next
	}
	if disabled(day) {
		return
	}
	g.cx.Batch(func() {
		g.reveal(day, CalendarReasonKeyboard)
		// The keyboard's day is the preview's, over the pointer's.
		g.hover.Set(time.Time{})
		g.cursor.Set(day)
		g.focusTo.Set(day)
	})
}

// keys binds the days' keys while one has the focus: the arrows, Home and
// End along the week, Page keys by a month, with Shift by a year, turning
// the months past the shown ones, and Escape dropping half a range.
func (g *calendarGrid) keys(changed func(CalendarChange)) core.Node {
	back := func(d time.Time) int { return (int(d.Weekday()) + 7 - g.config.FirstDayOfWeek%7) % 7 }
	step := func(by func(time.Time) time.Time) func() {
		return func() { g.moveTo(by(core.Untracked(g.cx, g.stop))) }
	}
	days := func(n int) func() { return step(func(d time.Time) time.Time { return d.AddDate(0, 0, n) }) }
	months := func(n int) func() { return step(func(d time.Time) time.Time { return addMonths(d, n) }) }
	pick := func() { g.pick(core.Untracked(g.cx, g.stop), CalendarReasonKeyboard, changed) }
	return core.Group{
		bindWhile(g.daysFocused.Get, core.KeyNotEditing, true,
			controlKey{"left", true, days(-1)}, controlKey{"right", true, days(1)}),
		bindWhile(g.daysFocused.Get, core.KeyNotEditing, false,
			controlKey{"up", true, days(-7)}, controlKey{"down", true, days(7)},
			controlKey{"home", true, step(func(d time.Time) time.Time { return d.AddDate(0, 0, -back(d)) })},
			controlKey{"end", true, step(func(d time.Time) time.Time { return d.AddDate(0, 0, 6-back(d)) })},
			controlKey{"pageup", true, months(-1)}, controlKey{"pagedown", true, months(1)},
			controlKey{"shift+pageup", true, months(-12)}, controlKey{"shift+pagedown", true, months(12)},
			controlKey{"enter", false, pick}, controlKey{"space", false, pick}),
		bindWhile(func() bool { return g.daysFocused.Get() && g.shown.Get().half() }, core.KeyNotEditing, false,
			controlKey{"escape", false, g.cancel}),
	}
}

// grow shares a row equally.
var calendarGrow = core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0)}

var calendarRow = core.Style{Direction: core.Row}

// calendarPickerRow is a row of months or years, which share a body's height.
var calendarPickerRow = calendarRow.Merge(calendarGrow)

// nodes are the header, the body and the keys of a calendar without
// parts.
func (g *calendarGrid) nodes(changed func(CalendarChange)) []core.Node {
	cfg := g.config
	header := []core.Node{g.nav(CalendarPrevious, g.configLook(CalendarPrevious, func() CalendarEntry { return CalendarEntry{Kind: CalendarPrevious} }))}
	if g.months() == 1 {
		header = append(header, g.toggle(CalendarMonthToggle), g.toggle(CalendarYearToggle))
	} else {
		for m := range g.months() {
			header = append(header, g.title(m))
		}
	}
	header = append(header, g.nav(CalendarNext, g.configLook(CalendarNext, func() CalendarEntry { return CalendarEntry{Kind: CalendarNext} })))
	mode := core.NewMemo(g.cx, g.view.Get)
	look := calendarGridLook{class: cfg.MonthClass, style: calendarGrow.Merge(cfg.MonthStyle), rowClass: cfg.RowClass, rowStyle: cfg.RowStyle,
		headerCell: func(time.Weekday) core.Node { return CalendarHeaderCell{configured: true} },
		cell:       func(func() CalendarDayState) core.Node { return CalendarCell{configured: true} }}
	body := core.Dynamic(func(*core.Scope) core.Node {
		switch mode.Get() {
		case calendarMonths:
			items := make([]core.Node, 12)
			for m := range items {
				items[m] = g.pickerItem(CalendarMonth, m+1)
			}
			return g.rows(items, monthsPerRow)
		case calendarYears:
			return g.yearView()
		}
		months := make([]core.Node, g.months())
		for m := range months {
			months[m] = core.Func(func(cx *core.Scope) core.Node { return g.grid(cx, m, look, changed) })
		}
		return core.View{Class: cfg.BodyClass, Style: calendarRow.Merge(cfg.BodyStyle), Children: months}
	})
	return []core.Node{
		core.View{Class: cfg.HeaderClass, Children: header,
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween}.Merge(cfg.HeaderStyle)},
		body, g.keys(changed),
	}
}

func (g *calendarGrid) rows(items []core.Node, perRow int) core.Node {
	cfg := g.config
	var rows []core.Node
	for len(items) > 0 {
		n := min(perRow, len(items))
		row := append([]core.Node(nil), items[:n]...)
		items = items[n:]
		// A short last row keeps the columns of the others.
		for len(row) < perRow {
			row = append(row, core.View{Style: calendarGrow})
		}
		rows = append(rows, core.View{Class: cfg.RowClass, Style: calendarPickerRow.Merge(cfg.RowStyle), Children: row})
	}
	return core.View{Class: cfg.BodyClass, Style: cfg.BodyStyle, Children: rows}
}

func (g *calendarGrid) yearView() core.Node {
	cfg := g.config
	holds := func(at int) bool { return g.yearPage.Get()+at < g.years()[1] }
	row := func(r int) core.Node {
		cells := make([]core.Node, yearsPerRow)
		for i := range cells {
			at := r*yearsPerRow + i
			cells[i] = core.Show{When: func() bool { return holds(at) },
				Then: func(*core.Scope) core.Node { return g.pickerItem(CalendarYear, at) },
				Else: func(*core.Scope) core.Node { return core.View{Style: calendarGrow} }}
		}
		return core.View{Class: cfg.RowClass, Style: calendarPickerRow.Merge(cfg.RowStyle), Children: cells}
	}
	// A short page keeps its empty rows, so that its years stay the same size.
	rows := make([]core.Node, yearsPerPage/yearsPerRow)
	for r := range rows {
		rows[r] = row(r)
	}
	return core.View{Class: cfg.BodyClass, Style: cfg.BodyStyle, Children: rows}
}

// calendarLook is how an item of a calendar looks: a part's, or the
// config's for its kind.
type calendarLook struct {
	class     string
	style     core.Style
	styleFunc func() core.Style
	// children are its content, the item's own when nil.
	children []core.Node
	// label is what assistive technology says, the item's own when "".
	label  string
	testID string
}

// configLook is the look the config gives an item of kind.
func (g *calendarGrid) configLook(kind CalendarItemKind, entry func() CalendarEntry) calendarLook {
	cfg := g.config
	l := calendarLook{class: cfg.ItemClass, style: cfg.ItemStyle}
	if cfg.ItemStyleOf != nil {
		l.styleFunc = func() core.Style { return cfg.ItemStyleOf(kind) }
	}
	if cfg.RenderItem != nil {
		l.children = []core.Node{core.Dynamic(func(*core.Scope) core.Node { return cfg.RenderItem(entry()) })}
	}
	return l
}

// calendarItem is an item of a calendar.
type calendarItem struct {
	selected func() bool
	disabled func() bool
	label    func() string
	// content is the text it shows by default, label when nil.
	content func() string
	style   core.Style
	press   func()
}

func (g *calendarGrid) item(i calendarItem, l calendarLook) core.View {
	children := l.children
	if children == nil {
		content := i.content
		if content == nil {
			content = i.label
		}
		children = []core.Node{core.Text{ContentFunc: content}}
	}
	label := i.label
	if l.label != "" {
		label = func() string { return l.label }
	}
	v := core.View{Role: core.RoleButton, Disabled: i.disabled, Selected: i.selected, LabelFunc: label,
		Class: l.class, Style: i.style.Merge(l.style), StyleFunc: l.styleFunc, TestID: l.testID, Children: children}
	if i.press != nil {
		v.OnPress = func(core.PressEvent) { i.press() }
	}
	return v
}

// nav is Previous or Next.
func (g *calendarGrid) nav(kind CalendarItemKind, l calendarLook) core.View {
	previous := kind == CalendarPrevious
	by := g.step()
	if previous {
		by = -by
	}
	disabled := core.NewMemo(g.cx, func() bool {
		switch g.view.Get() {
		case calendarMonths:
			return true
		case calendarYears:
			if previous {
				return g.yearPage.Get() <= g.years()[0]
			}
			return g.yearPage.Get()+yearsPerPage >= g.years()[1]
		}
		return !g.canTurn(by)
	})
	label, mark := g.config.NextLabel, "›"
	if previous {
		label, mark = g.config.PreviousLabel, "‹"
	}
	content := cmp.Or(label, mark)
	return g.item(calendarItem{disabled: disabled.Get,
		label: func() string {
			switch {
			case label != "":
				return label
			case previous:
				return locales.CalendarPrevious(g.cx)
			}
			return locales.CalendarNext(g.cx)
		},
		content: func() string { return content },
		press: func() {
			if disabled.GetUntracked() {
				return
			}
			if g.view.GetUntracked() == calendarDays {
				g.turn(g.page.GetUntracked().AddDate(0, by, 0), CalendarReasonPress)
			} else if previous {
				g.yearPage.Set(g.yearPage.GetUntracked() - yearsPerPage)
			} else {
				g.yearPage.Set(g.yearPage.GetUntracked() + yearsPerPage)
			}
		}}, l)
}

func (g *calendarGrid) toggle(kind CalendarItemKind) core.Node {
	month := kind == CalendarMonthToggle
	opens := calendarYears
	if month {
		opens = calendarMonths
	}
	entry := core.NewMemo(g.cx, func() CalendarEntry {
		page := g.page.Get()
		e := CalendarEntry{Kind: kind, Value: page.Year(), Year: page.Year()}
		if month {
			e.Value, e.Month = int(page.Month()), int(page.Month())
		}
		return e
	})
	return g.item(calendarItem{selected: func() bool { return g.view.Get() == opens },
		label: func() string {
			if month {
				return locales.CalendarMonthName(g.cx, g.page.Get())
			}
			return strconv.Itoa(entry.Get().Value)
		},
		press: func() {
			next := opens
			if g.view.GetUntracked() == opens {
				next = calendarDays
			}
			if next == calendarYears {
				// The page of years with the shown one.
				years := core.Untracked(g.cx, g.years)
				year := min(max(g.page.GetUntracked().Year(), years[0]), years[1]-1)
				g.yearPage.Set(years[0] + (year-years[0])/yearsPerPage*yearsPerPage)
			}
			g.view.Set(next)
		}}, g.configLook(kind, entry.Get))
}

// monthAt is the month shown at offset.
func (g *calendarGrid) monthAt(offset int) time.Time { return g.page.Get().AddDate(0, offset, 0) }

func (g *calendarGrid) title(offset int) core.Node {
	entry := core.NewMemo(g.cx, func() CalendarEntry {
		page := g.monthAt(offset)
		return CalendarEntry{Kind: CalendarMonthToggle, Value: int(page.Month()), Year: page.Year(), Month: int(page.Month())}
	})
	return g.item(calendarItem{disabled: func() bool { return true },
		label: func() string { return locales.CalendarMonth(g.cx, g.monthAt(offset)) }}, g.configLook(CalendarMonthToggle, entry.Get))
}

func (g *calendarGrid) pickerItem(kind CalendarItemKind, at int) core.Node {
	isMonth := kind == CalendarMonth
	value := func() int {
		if isMonth {
			return at
		}
		return g.yearPage.Get() + at
	}
	entry := func() CalendarEntry {
		v := value()
		if isMonth {
			return CalendarEntry{Kind: kind, Value: v, Year: g.page.Get().Year(), Month: v}
		}
		return CalendarEntry{Kind: kind, Value: v, Year: v}
	}
	// first and end are the days it holds, the end excluded.
	span := func() (time.Time, time.Time) {
		if isMonth {
			first := time.Date(g.page.Get().Year(), time.Month(at), 1, 0, 0, 0, 0, time.UTC)
			return first, first.AddDate(0, 1, 0)
		}
		first := time.Date(value(), 1, 1, 0, 0, 0, 0, time.UTC)
		return first, first.AddDate(1, 0, 0)
	}
	return g.item(calendarItem{style: calendarGrow,
		selected: func() bool {
			if isMonth {
				return int(g.page.Get().Month()) == value()
			}
			return g.page.Get().Year() == value()
		},
		disabled: func() bool {
			first, end := span()
			return !g.min.IsZero() && !end.After(g.min) || !g.max.IsZero() && first.After(g.max)
		},
		label: func() string {
			if isMonth {
				return locales.CalendarMonthName(g.cx, time.Date(2000, time.Month(at), 1, 0, 0, 0, 0, time.UTC))
			}
			return strconv.Itoa(value())
		},
		press: func() {
			v, p := core.Untracked(g.cx, value), g.page.GetUntracked()
			if isMonth {
				g.turn(time.Date(p.Year(), time.Month(v), 1, 0, 0, 0, 0, time.UTC), CalendarReasonSelect)
			} else {
				g.turn(time.Date(v, p.Month(), 1, 0, 0, 0, 0, time.UTC), CalendarReasonSelect)
			}
			g.view.Set(calendarDays)
		}}, g.configLook(kind, entry))
}

// firstShown is the first day month's weeks show.
func firstShown(month time.Time, firstDay int) time.Time {
	return month.AddDate(0, 0, -((int(month.Weekday()) + 7 - firstDay%7) % 7))
}

// weeksOf is how many weeks month spans.
func weeksOf(month time.Time, firstDay int) int {
	lead := int(month.Sub(firstShown(month, firstDay)).Hours() / 24)
	days := month.AddDate(0, 1, -1).Day()
	return (lead + days + 6) / 7
}

// calendarGridLook is how a month looks: a CalendarGrid's, or the config's.
type calendarGridLook struct {
	class      string
	style      core.Style
	styleFunc  func() core.Style
	rowClass   string
	rowStyle   core.Style
	testID     string
	headerCell func(weekday time.Weekday) core.Node
	cell       func(state func() CalendarDayState) core.Node
}

// calendarWeekdayCell is what a CalendarHeaderCell finds of its column.
type calendarWeekdayCell struct {
	g       *calendarGrid
	weekday time.Weekday
}

var calendarWeekdayKey = core.NewKey[*calendarWeekdayCell]("base.calendarWeekday", nil)

// grid is the weekdays and the weeks of the month at offset: 42 days made
// once, a turn of the months changing what they show.
func (g *calendarGrid) grid(cx *core.Scope, offset int, look calendarGridLook, changed func(CalendarChange)) core.View {
	first := g.config.FirstDayOfWeek
	page := core.NewMemo(cx, func() time.Time { return g.monthAt(offset) })
	start := core.NewMemo(cx, func() time.Time { return firstShown(page.Get(), first) })
	weeks := core.NewMemo(cx, func() int { return weeksOf(page.Get(), first) })
	row := func(children []core.Node, styleFunc func() core.Style) core.Node {
		return core.View{Class: look.rowClass, Style: calendarRow.Merge(look.rowStyle), StyleFunc: styleFunc, Children: children}
	}
	weekdays := make([]core.Node, 7)
	for at := range weekdays {
		day := time.Weekday((first + at) % 7)
		weekdays[at] = core.Func(func(cx *core.Scope) core.Node {
			calendarWeekdayKey.Provide(cx, &calendarWeekdayCell{g: g, weekday: day})
			return look.headerCell(day)
		})
	}
	nodes := []core.Node{row(weekdays, nil)}
	for w := range calendarWeeks {
		days := make([]core.Node, 7)
		for d := range days {
			at := w*7 + d
			days[d] = core.Func(func(cx *core.Scope) core.Node {
				day := g.newDay(cx, dayCell{page: page, start: start, at: at, id: offset*42 + at}, changed)
				calendarDayKey.Provide(cx, day)
				return look.cell(day.state.Get)
			})
		}
		var hide func() core.Style
		if g.config.FitWeeks && w >= 4 {
			hide = func() core.Style {
				if w >= weeks.Get() {
					return core.Style{Display: core.DisplayNone}
				}
				return core.Style{}
			}
		}
		nodes = append(nodes, row(days, hide))
	}
	return core.View{Class: look.class, Style: look.style, StyleFunc: look.styleFunc, TestID: look.testID, Children: nodes}
}

// weekdayView is a weekday's heading.
func (g *calendarGrid) weekdayView(day time.Weekday, l calendarLook) core.View {
	// 2023-01-01 is a Sunday.
	date := time.Date(2023, 1, 1+int(day), 0, 0, 0, 0, time.UTC)
	return g.item(calendarItem{disabled: func() bool { return true }, style: calendarGrow,
		label:   func() string { return locales.CalendarWeekdayName(g.cx, date) },
		content: func() string { return locales.CalendarWeekday(g.cx, date) }}, l)
}

// dayMarks is what the value makes of a day.
type dayMarks struct{ selected, start, end, middle, preview bool }

func marksOf(v DateValue, day time.Time) dayMarks {
	if !v.Range {
		return dayMarks{selected: v.Start == day}
	}
	if v.Start.IsZero() || v.End.IsZero() {
		// Half a range: its start is selected, and no range shows.
		return dayMarks{selected: v.Start == day}
	}
	inside := !day.Before(v.Start) && !day.After(v.End)
	start, end := day == v.Start, day == v.End
	return dayMarks{selected: inside, start: start, end: end, middle: inside && !start && !end}
}

type dayCell struct {
	page, start *core.Memo[time.Time]
	at, id      int
}

// calendarDay is a day of a grid, which its CalendarCell shows.
type calendarDay struct {
	g        *calendarGrid
	cell     dayCell
	changed  func(CalendarChange)
	date     *core.Memo[time.Time]
	own      *core.Memo[bool]
	hidden   *core.Memo[bool]
	disabled *core.Memo[bool]
	state    *core.Memo[CalendarDayState]
	entry    *core.Memo[CalendarEntry]
}

var calendarDayKey = core.NewKey[*calendarDay]("base.calendarDay", nil)

func (g *calendarGrid) newDay(cx *core.Scope, c dayCell, changed func(CalendarChange)) *calendarDay {
	d := &calendarDay{g: g, cell: c, changed: changed}
	d.date = core.NewMemo(cx, func() time.Time { return c.start.Get().AddDate(0, 0, c.at) })
	// Not a day of the month around it, which that month shows as its own.
	d.own = core.NewMemo(cx, func() bool { return d.date.Get().Month() == c.page.Get().Month() })
	d.hidden = core.NewMemo(cx, func() bool { return g.config.HideOutsideDays && !d.own.Get() })
	d.disabled = core.NewMemo(cx, func() bool { return d.hidden.Get() || g.disabled(d.date.Get()) })
	unavailable := core.NewMemo(cx, func() bool { return !d.hidden.Get() && g.unavailable(d.date.Get()) })
	// A pick checks every day and changes those it changed only.
	marks := core.NewMemo(cx, func() dayMarks {
		day := d.date.Get()
		if d.hidden.Get() {
			return dayMarks{}
		}
		var m dayMarks
		if g.opts.multiple {
			_, m.selected = slices.BinarySearchFunc(g.picked.Get(), day, time.Time.Compare)
		} else {
			m = marksOf(g.shown.Get(), day)
		}
		p := g.preview.Get()
		m.preview = !p[0].IsZero() && !day.Before(p[0]) && !day.After(p[1])
		return m
	})
	d.state = core.NewMemo(cx, func() CalendarDayState {
		day, m := d.date.Get(), marks.Get()
		return CalendarDayState{Date: day, Selected: m.selected, Today: day == g.today, Outside: !d.own.Get(),
			RangeStart: m.start, RangeMiddle: m.middle, RangeEnd: m.end, Disabled: d.disabled.Get(), Unavailable: unavailable.Get(), Preview: m.preview}
	})
	d.entry = core.NewMemo(cx, func() CalendarEntry {
		day, p := d.date.Get(), c.page.Get()
		return CalendarEntry{Kind: CalendarDay, Value: day.Day(), Date: ISODate(day), Year: p.Year(), Month: int(p.Month()),
			Today: day == g.today, Outside: !d.own.Get()}
	})
	return d
}

// view is the day's view, with ref.
func (d *calendarDay) view(cx *core.Scope, l calendarLook, ref *core.Ref) core.View {
	g, c, date := d.g, d.cell, d.date
	isStop := core.NewMemo(cx, func() bool { day := date.Get(); return d.own.Get() && g.litOf(day).Get() == day })
	laidOut := core.NewSignal(cx, false)
	// The keyboard comes here once the day is laid out.
	cx.Effect(func() {
		if !laidOut.Get() || !isStop.Get() || g.focusTo.Get() != date.GetUntracked() {
			return
		}
		cx.Untrack(func() {
			g.focusTo.Set(time.Time{})
			held := g.focusedCell
			if held == c.id {
				// The months turned under the cell with the focus.
				return
			}
			if held >= 0 && !d.disabled.GetUntracked() {
				g.moving = true
			}
			ref.Focus()
		})
	})
	if l.children == nil {
		l.children = []core.Node{core.Text{ContentFunc: func() string {
			if d.hidden.Get() {
				return ""
			}
			return strconv.Itoa(date.Get().Day())
		}}}
	}
	if g.config.HideOutsideDays {
		children := l.children
		l.children = []core.Node{core.Show{When: func() bool { return !d.hidden.Get() },
			Then: func(*core.Scope) core.Node { return core.Group(children) }}}
	}
	v := g.item(calendarItem{selected: func() bool { return d.state.Get().Selected }, disabled: d.disabled.Get,
		label: func() string { return locales.CalendarDay(g.cx, date.Get()) }, style: calendarGrow,
		press: func() { g.pick(date.GetUntracked(), CalendarReasonPress, d.changed) }}, l)
	v.Ref = ref
	v.AccessibilityElementsHidden = d.hidden.Get
	v.PartStates = func() core.PartStates {
		s := d.state.Get()
		var data []string
		for _, f := range []struct {
			on   bool
			name string
		}{{s.RangeStart, "range-start"}, {s.RangeEnd, "range-end"}, {s.RangeMiddle, "range-middle"}, {s.Today, "today"},
			{s.Outside, "outside"}, {s.Unavailable, "unavailable"}, {s.Preview, "preview"}} {
			if f.on {
				data = append(data, f.name)
			}
		}
		return core.PartStates{Data: data}
	}
	v.OnLayout = func(core.Bounds) {
		if !laidOut.GetUntracked() {
			laidOut.Set(true)
		}
	}
	v.OnMouseEnter = func(core.MouseEvent) {
		if !d.disabled.GetUntracked() {
			g.hover.Set(date.GetUntracked())
		}
	}
	v.OnMouseLeave = func(core.MouseEvent) {
		if g.hover.GetUntracked() == date.GetUntracked() {
			g.hover.Set(time.Time{})
		}
	}
	v.Focusable = func() bool { return isStop.Get() && !d.disabled.Get() }
	v.OnFocus = func() {
		g.moving = false
		g.focusedCell = c.id
		g.cx.Batch(func() {
			g.daysFocused.Set(true)
			g.cursor.Set(date.GetUntracked())
		})
	}
	v.OnBlur = func() {
		if g.focusedCell != c.id && g.focusedCell >= 0 {
			return // another day has the focus already
		}
		g.focusedCell = -1
		// The keyboard moves to another day: the keys stay bound.
		if g.moving {
			g.moving = false
			return
		}
		g.daysFocused.Set(false)
	}
	return v
}
