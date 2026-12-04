---
title: Unstyled components
description: NSGo's own controls without a look, to style part by part or to build a styled library on.
group: Writing components
order: 73
---

`base` holds every control `ui` has, with its behavior, state and accessibility but no look. Each part takes a `Class`, a `Style` and a `StyleFunc` ([Parts and states](parts.md)), so a library or an app with a design of its own uses them instead of `ui`, or wraps them as `ui` does ([Looks and themes](looks.md)). This page covers the controls of the [component reference](../ui.md); the gallery shows every one beside its `ui` form.

Controls such as `Button`, `Checkbox`, `Select`, `Slider` and `NumberInput` accept `Invalid: rejected.Get` to follow a validation signal. Style that state with `Class: "aria-invalid:border-red-500"` or `Style.AriaInvalid`. It updates accessibility and styles without disabling the control. Composite fields pass it to their real input and decorative parts; `ColorPicker` shares it with its controls.

A component whose root is a view of its own takes a `Ref` for it and embeds `base.Hooks`, which a library wrapping it uses instead of rewriting the view it renders: `ClassFunc` adds classes that follow signals after the component's own, `PartStates` adds states such as `data-*` ones to its own, `OnFocus` and `OnBlur` run after its own, and `OnKeyDown` runs first and keeps a key from the component by returning true. A popup's or a menu's hooks go on its trigger, as its `Class` does. `Tree`, `Command`, `OtpInput`, `EmojiPicker` and `List`, whose `Ref` is a handle or their rows', and `Slider`, whose thumbs take refs of their own, take the root's as `ViewRef`.

```go
base.Tab{Label: "Files", Selected: isFiles, OnPress: showFiles,
	Hooks: base.Hooks{
		PartStates: func() core.PartStates { return core.PartStates{Data: []string{"slot=tabs-tab"}} },
		OnKeyDown: func(e core.KeyEvent) bool { return e.Key == "down" && openPanel() },
	}}
```

`core.Text`, `core.Image` and `core.Scroll` take `PartStates` as a view does, so a part a library renders as text, a picture or a scroll view shows its `data-*` states too. `base.Input` (`core.Input`) has the hooks' fields itself, `ClassFunc`, `PartStates`, `OnFocus`, `OnBlur` and `OnKeyDown`, single line or multiline, so a text field or a text area shows its `data-*` states and `data-slot` on the field and hears its keys with no view around it.

### Parts the app places

With `Parts: true`, `Progress`, `Avatar`, `Pagination` and `Scrollbar` leave out the parts they build in, and the app places them among `Children`, each with its own `Ref`, `Hooks`, classes and children:

- `Progress`: `ProgressTrack` with a `ProgressIndicator` inside it, filled from `Min` to `Max` (0 to 100 by default); the indicator's own length wins unless `FillWins`, which keeps it for while it is indeterminate.
- `Avatar`: `AvatarImage` and `AvatarFallback`. `KeepPrevious` keeps the last picture while a new source loads, and `LabelFunc` names an avatar that follows a signal. An `AvatarImage` may bring a source of its own, `Src` or `SrcFunc`, of any kind a `core.Image` takes, pixels and data included, and hears its loading with `OnLoad`, `OnError` and the image's other handlers.
- `Pagination`: `PaginationControl`s of each `Kind`, previous, next, first, last, a page or an ellipsis, laid out from `base.PaginationItems(page, total, visible, boundaries)`, or from `base.PaginationRange(page, total, siblings, boundaries)` to count the pages on each side of the current one, a list that keeps its length as the page moves. The built-in row takes `FirstLast` and `Boundaries` too.
- `Scrollbar`: `ScrollbarThumb`. `PageOnTrackPress` scrolls a page toward a press on the track, animated, rather than putting the thumb there, and Escape ends a drag of the thumb where it started. `AreaHovered` shows the bar while the pointer is over the area it belongs to, and `ForceMount` keeps it shown so the app hides it from the `data-overflowing`, `data-scrolling`, `data-hovering` and `data-dragging` states its root shows.

```go
base.Progress{Value: copied.Get, Max: total, Parts: true, Label: "Copying",
	Children: []core.Node{base.ProgressTrack{Class: "h-1 rounded-full bg-gray-200",
		Children: []core.Node{base.ProgressIndicator{Class: "rounded-full bg-blue-500"}}}}}
```

A `Carousel`'s `State`, from `base.NewCarouselState(cx)`, reads which slide shows and moves it from controls anywhere, and `CarouselPrevious`, `CarouselNext`, `CarouselPagination` and `CarouselPaginationItem` take it to work outside the carousel. `SlidesPerPage`, or `FitPages` to page by as many slides as fit, `Align`, `DragFree`, `SkipSnaps` and `Autoplay`, which waits while the pointer or the focus is on the carousel, set how it moves. `OnChanging` hears each move before it is made, with its `CarouselReason` (drag, key, autoplay or control), and cancels it by returning false; the state's `Offset` and `Progress` follow the content as it scrolls, `Pages` and `PageOf` say how the slides group into pages, `Disabled` keeps the user from moving it, and `Playing` with `OnPlayingChange` makes whether autoplay runs the app's, which the state's `SetPlaying` asks to change.

Without `Panels`, a `ResizablePanelGroup`'s `ResizablePanel`s and the `ResizableHandle`s between them are its `Children`. A panel takes a share with `SizePercent`, `MinPercent` and `MaxPercent`, collapses to `CollapsedSize`, or `CollapsedPercent` of the room, when `Collapsible`, its `Collapsed` the app's or its own, and `AutoSave` keeps the layout in the app's storage. Panels share the room inside the group's padding that its handles and `Gap` leave. A handle with `TakesRoom` takes its thickness in the layout, and `OnDoublePress` and `Disabled` are a handle's own; the group's `HandleValuePercent` and `HandleValueText` set what assistive technology reads for its handles, ranging over the sizes Home and End reach. `OnDragStart` and `OnDragEnd` hear each drag of a handle start and end, the end after its `OnResize`. `OnResizing` hears every change of the layout before it is made, each step of a drag included, with its `ResizeReason`, and cancels it by returning false; with `Keyboard` the handles are Tab stops that the arrows move by `Step`, Shift, Page Up and Page Down by `LargeStep`, Home and End as far as they go and Enter collapses or restores the panel beside them; the steps stop at a collapsible panel's minimum, or with `StepCollapses` collapse one already there. Escape during a drag puts the layout back.

`base/toast`'s `Toast` takes a `Ref` and `Hooks`, `SwipeDirections` to swipe it away more ways than one, `SwipeValues` to read the swipe's movement and `NoAnnounce` to leave announcing it to the app. `SwipeDirectionsFunc` lets the directions, or none, follow state, such as whether the toast can be dismissed, `OnSwipeStart` and `OnSwipeEnd` follow a swipe, so the app holds its timer meanwhile, and `SwipeOnRoot` moves the root itself rather than a view around it; `Manager.Pause` holds one toast's timeout.

For application values dragged between views, use [`base/dragdrop`](../drag-drop.md): an area connects sources and targets while the app supplies their content, preview and appearance.

## Button

`base.Button` takes its look from `Style` and its content from `Children`. `OnPress` runs on a completed press; `OnPressDown` and `OnPressUp` follow a press starting and ending, for feedback of your own.

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` and `Expanded` report a state to the app, the style and assistive technology: an action still running uses `Busy` (styled with `aria-busy:`), a toggle or the current item of a list `Selected`, a disclosure `Expanded`. `NoFocus` takes a button out of the Tab stops when a row or a list reaches it another way.

## Checkbox

`base.Checkbox` takes a style for the box, one for the indicator and your mark inside it, shown from the value the app owns.

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

The indicator takes its state from the box through `PartStates`, so `checked:` classes style it without making it a second stop. Like every part of `Checkbox`, `Switch` and `Slider`, it takes a ref (`IndicatorRef`) and `base.Hooks` (`IndicatorHooks`), so a library adds its own classes and states to it, and `NoIndicator` leaves it out for one you draw among the children.

For modifiers, set `OnChangeEvent func(checked bool, press core.PressEvent)`. It replaces `OnChange` and leaves the value with the app; `press.Modifiers.Shift` lets a list select a range. Space/Return activation on desktops, the web, Android and iOS/tvOS preserves modifiers unless an app shortcut handles the key first; on Windows, Alt with Space or Return goes to the window menu instead. In TSX, `onChangeEvent` receives `{ checked, press }`.

## Switch

`base.Switch` is a track, a thumb inside it, then its children as the label. A press reports the value it asks for, the opposite of `Checked`.

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

The track and thumb take `StyleFunc`s of their own, and their state styles follow `Checked`; `TrackRef`, `TrackHooks`, `ThumbRef` and `ThumbHooks` reach their views, and `NoTrack` or `NoThumb` leaves one out. `OnChangeEvent` reports the press beside the value, as `Checkbox`'s does.

## Slider

`base.Slider` takes a `base.SliderValue`, its values in order, a thumb each: one, two for a range, or more. It styles the track, the indicator, the range and the thumbs apart.

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SliderValue{level.Get()} },
	OnChange:   func(v base.SliderValue) { level.Set(v[0]) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Min`, `Max` and `Step` are reactive getters: changing their signals updates the mounted slider and its accessible range, including during a drag. `Axis` makes it vertical and `Inverted` puts its minimum at the far end, as `base.Progress`'s do; `Marks` places your own ticks on the indicator, and `OnChangeEnd` reports the value once a drag stops. A controlled slider's thumbs follow `Value` during a drag too, so a value the app holds back or rewrites shows at once.

`Thumbs` gives each thumb its `Ref`, `Hooks`, `Label` and `TestID`; a thumb without a label takes the slider's. `MinStepsBetweenThumbs` keeps the thumbs that many steps apart, and `LargeStep` is how far Page Up, Page Down and Shift with an arrow move one, a tenth of the range when unset. `TrackRef`, `IndicatorRef` and `RangeRef` take the parts' refs, with `…Hooks` beside them, and `NoTrack` or `NoRange` leaves a part out: without a track, the indicator takes the presses.

## Rating

`base.Rating` is a score in stars with no look: you draw each star in `Star` from how full it is, 0 to 1, following the score or the score the pointer previews.

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

A press on a star gives its score, or its half with `Half`, and a press on the score clears it unless `NoClear` is set. It is one adjustable Tab stop for the arrows, Home and End, read with `ValueText`, "3.5 of 5 stars" by default; a `Readonly` rating is an image named by that text. Each star's view is `checked:` when full and `indeterminate:` when part full, with `data-preview:` while the pointer previews.

## Select

`base.Select` takes `base.SelectItem`s and a `*string` value, so “none” is `nil`. You style the trigger, the popup, its rows and its groups.

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   func(c base.SelectChange) { choice.Set(c.Value) },
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Adjacent items with the same `Group` share a header, typeahead matches the items' titles, `SearchField` draws a search field of your own, and `Cleanable` shows a clear button. `OnChange` hears a `base.SelectChange`: the value, its `Reason` (a row's press, Return, typeahead, the clear button or select all) and the `Press` that made it, whose `Keyboard` says a key did. `OnCancel` hears Escape, back and a press outside, with the reason. On desktops the trigger opens the list as the button goes down, and a drag onto a row chooses it where the button comes up. `Multiple` holds several values in `Values`, which a choice toggles, leaving the list open. `Loading`, `Error` and `OnLoadMore` follow items that load as the list nears its end, and `ValueTitle` names a value whose item has not come yet.

With `Parts: true` the app places a `SelectTrigger` with a `SelectValue` inside, a `SelectClear` and a `SelectContent` holding a `SelectSearch`, a `SelectList`, a `SelectEmpty`, a `SelectStatus`, `SelectSeparator`s and, with `Multiple`, a `SelectAll`. `SelectList.Item` makes each row, a `SelectOption`, whose content reads its value, title, highlight, selection and the parts of its title the query matched through `base.SelectItemStateOf(cx)`. Each part takes a `Ref` and `Hooks`; a row's highlighted, selected and disabled states and the trigger's `data-placeholder` are part states. `KeepMounted`, `PopupRef` and `OnPosition`, which reports the side, the alignment and the sizes the popup took, set the popup, and `NoItemAlign` places it by `Placement` and `Align` rather than over the selected row.

`base.Combobox` is a field over the same list, with the same popup parts beside `ComboboxInput`, `ComboboxTrigger` and `ComboboxClear`. `Filter` is how typing matches the titles (contains, word start, prefix, fuzzy or none), and `Match` the app's own way. With `Autocomplete` the typed text is the value: `InlineComplete` completes the first match's title in the field, End or Right taking it, `SubmitOnSelect` reports a choice to `OnSubmit`, and `OpenOnFocus` opens the list as the field takes the focus. Screen readers hear how many items match once typing pauses.

## Tabs

`base.Tabs` holds `base.Tab`s and draws the indicator from `IndicatorStyle`; the app keeps which tab is selected. `base.Tab.OnPress` runs on every press, the selected one's included.

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

The tab list is one Tab stop, whose arrows, Home and End move between the tabs and select the one they reach. `Orientation` keeps the arrows to Left and Right or Up and Down, `ManualActivation` has them only move the focus, leaving Return, Space or a press to select, and `FocusableWhenDisabled` lets them reach disabled tabs. `Tab.OnActivate`, when set, replaces `OnPress` and says what selected the tab: `base.ActivationPress`, with the press, or `base.ActivationNavigation`, the arrows. `Radio.OnChangeEvent` and `Toggle.OnChangeEvent` say the same. `RadioGroup` takes `NoLoop` and `FocusableWhenDisabled`; `Toolbar` those too; and `ToggleGroup` `Orientation` beside them, and `Single`, which makes it a radio group of toggles, as a segmented control is, whose arrows press the toggle they reach unless `ManualActivation`.

### Roving focus

`base.NewRovingGroup` makes such a group of your own views, with `RovingOptions` for the arrows, Home and End, looping, manual activation, remembering the last item and disabled items the arrows reach, and its `Keys` among the views; `base.UseRovingGroup` finds the one a `Tabs`, `RadioGroup`, `Toolbar` or `ToggleGroup` around makes. `Join` puts a view in it, with what is current, what disables it and what the arrows reaching it do; `KeepFocusable` leaves a view, such as a text field among a toolbar's items, a Tab stop of its own that only moves with the group. `Move`, `Focus`, `Stop`, `Current` and `Focused` move the focus in it and read where it is.

```go
group := base.UseRovingGroup(cx)
return group.Join(cx, core.View{Ref: ref, OnPress: open, Children: icon}, base.RovingItem{Activate: preview})
```

## Dialog

`base.Dialog` takes its backdrop, layer and popup styles, an `Animation` or a `TransitionShader`, and your children. `Open`, `DefaultOpen` and `OnOpenChange` control it; `OnOpen`, `OnClose` and `OnCancel` report what happened, `OnCancel` with the `Reason`, and `MayClose` may refuse an attempt to close it. `Modality` leaves the app usable with `DialogTrapFocus`, which keeps the focus in the popup, or `DialogNonModal`, which frees it too, and `ModalWhen` makes the dialog modal only while it holds. `KeepMounted` keeps the content, with its state, while it is closed. The popup takes the focus as it opens and gives it back as it closes, unless `InitialFocus` and `FinalFocus` name other views; `PopupRef`, `PopupHooks`, `PopupLabelledBy` and `PopupDescribedBy` are its view's. A `base.PopupState` given as `State`, or read in the content with `base.PopupStateOf`, says whether it is open, why, its `MotionPhase` and the popups nested in it, which close with it. `OnConfirm` is the default action: Return runs it, unless the keyboard focus is on a button or a field that takes Return itself or another modal covers the dialog, then the dialog closes with `ReasonSelect`. `Role` and `AccessibilityDescription` are what screen readers announce, `RoleAlertDialog` for a confirmation. `NoCloseOnSwipe` keeps iOS's swipe from closing it, `Presentation` chooses the iOS presentation, and `StatusBar` changes the bar while it is open.

`base.Sheet` is a panel at any edge, with a backdrop and your content; with `CloseOnSwipe` it follows a drag toward its edge and closes past a threshold, `OnProgress` hearing how far in it is, and `EdgeSwipe` opens it from a drag in from the window's edge. It takes `OnConfirm`, `Role`, `AccessibilityDescription`, `ModalWhen`, `KeepMounted`, `MayClose`, `State` and the popup's props as `base.Dialog` does. `base.Popover`, `base.HoverCard` and `base.Tooltip` take them too where they apply, an `Anchor` of yours to show against instead of their trigger, and `OnPosition`, which hears a `base.PopupPosition` with the side, the alignment and the offset of an `ArrowRef`; `base.Popover` also takes `Disabled` for its trigger and `OnPress`, which keeps it closed by returning false. `base.ShowAlertDialog` shows the system's alert or action sheet with buttons by role:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` opens `base.MenuItem`s from a trigger of your own, and `base.ContextMenu` at the pointer. An item reports `OnSelect` and closes the menu unless `NoCloseOnSelect`; `Checked` makes it a checkable item, `Indicator` draws your mark before its content, and `Role` chooses what assistive technology hears: a menu item, a checkbox or a radio item. A `base.Submenu` holds more items.

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

`Placement`, `Align`, `Offset` and `Margin` place the popup on desktops, and `PopupStyle` and `BackdropStyle` style it.

## EmojiPicker

`base.EmojiPicker` searches every Unicode emoji by its localized CLDR names, keywords and shortcodes in the app's languages (or explicit `Languages` / `LanguagesFunc`), with category tabs, optional `Recent` entries, skin tone selection, keyboard navigation and a virtualized grid. All default labels and category names come from `base/locales`, and the emoji dataset links only into apps that use `EmojiPicker` or its helpers (`base.SearchEmojis`, `base.EmojisInCategory`, `base.EmojiByString`).

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`Category` and `DefaultCategory` choose the browse group. Category tabs and skin tone choices are each one Tab stop with arrow navigation. `EmojiPickerRef` provides `Focus`, `Query`, `SetQuery`, `SetCategory` and `MatchedCount`; the styled picker uses the same query state. `LabelFunc`, `SearchLabelFunc` and `PlaceholderFunc` update words in place. `Emoji.WithSkinTone` applies the chosen tone to both people in a pair, and the default tone restores its neutral form; searching by an emoji preserves its exact sequence.

Use `ui.EmojiPicker` for the themed picker with Lucide category icons, a clearable search field, highlighted emoji preview and skin tone swatches.
