---
title: Application addresses
description: Read and update a web app's address through browser history.
group: Core concepts
order: 34
---

## Read and set the address

`cx.AppURL()` reads the app's address, such as `/films/42`. On the web it is the page's URL, so a reload or a shared link can open the same view. The app decides which view an address shows.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` replaces the current browser entry; `HistoryPush` adds one.
- `cx.OnAppURLChange` hears back, forward and address edits.
- The browser's back button still closes modals and pops stacks.

On other platforms, `AppURL` keeps the last link the app was opened with.

## Serving deep links

For paths such as `/films/42`, set where the app is deployed, and have the server answer app routes with `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
