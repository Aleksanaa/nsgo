---
title: Widgets
description: Show the app's views on the Home Screen, the Lock Screen, the Mac's desktop and Android's launcher.
group: Platform features
order: 74
---

Widgets show a glance of the app, whether it runs or not, on iPhone, iPad, Mac and Android.

## A kind of widget

Declare each kind in `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` compiles the Apple widget extension with Xcode's Swift compiler; Android draws the same content as App Widgets. `name` and `description` can be catalog keys, to translate them.

A Mac App Store build needs `apple.app_group` and the profiles `sign.macos_profile` and `sign.widgets_profile` ([stores](building/stores.md)).

## A timeline

`widget.Update` sets what a kind shows, as entries the system switches between at their dates, without the app:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- A zero `Date` means now.
- `Entry.Families` gives a family its own view; `Entry.URL` opens the app on a tap.
- In the background, iOS allows a few dozen updates a day.
- `widget.Available` says whether widgets work; it can run before `nsgo.Run`.

## Views

Widget views lay out as SwiftUI does: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge` and `Date`, whose `Timer` and `Relative` formats count by themselves:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary` and `Accent` follow the appearance.

## Buttons

`widget.Button` runs `widget.OnAction` without opening the app, on iOS 17 and macOS 14 and later. Register the handler in `main`, before `nsgo.Run`, and call `widget.Update` before it returns:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

The launcher picks a family from the widget's size. Links open the app through a scheme in `url_schemes`. Future entries may arrive late in the background. Use `Image` for artwork, as only common symbols are drawn. Embedded hosts get no widgets.
