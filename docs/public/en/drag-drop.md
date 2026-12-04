---
title: Drag and drop
description: Transfer application values between views in one window, and drag files out of the app.
group: Core concepts
order: 87
---

`base/dragdrop` connects a source and a target in the same `Area`, in one window. The app keeps its views, styles, selection and the action that handles the value. A source starts after four points of movement by default, leaving an ordinary press intact.

```go
import "github.com/nsgo-dev/nsgo/base/dragdrop"

dragdrop.Area{Children: []core.Node{
	dragdrop.Source{
		View: core.View{
			Label: "Film", TestID: "poster",
			Style: core.Style{Width: core.Pt(80), Height: core.Pt(80)},
			Children: []core.Node{core.Text{Content: "Poster"}},
		},
		Data: func() any { return filmID },
		Preview: func(any) core.Node { return core.Text{Content: "Film"} },
	},
	dragdrop.Target{
		View: core.View{
			TestID: "playlist",
			Style: core.Style{Width: core.Pt(160), Height: core.Pt(80)},
			Children: []core.Node{core.Text{Content: "Playlist"}},
		},
		Accept: func(value any) bool { _, ok := value.(string); return ok },
		OnDrop: func(e dragdrop.Event) { addToPlaylist(e.Data.(string)) },
	},
}}
```

`Data` runs once when the drag starts. Return a slice to carry several selected items together; copy mutable data there if it must remain a snapshot. A nil `Data` disables dragging. `Threshold` sets the movement needed. `Activation: dragdrop.AfterLongPress` first waits for `View.DelayLongPress` (500 ms by default), then movement; choose it explicitly where a swipe should scroll first.

`View` retains its ordinary props, including press handlers and accessibility. A source owns `View.Responder`; leave it unset. Its children may include a button with its normal action. `Preview` follows the pointer without taking input or remounting the source; without one, the source's label is shown. Give a source a label or preview. Nested areas operate independently.

Targets need `OnDrop` to accept a value. The innermost target gets the first chance; when `Accept` rejects it, an accepting ancestor may take it. `OnEnter`, `OnMove` and `OnLeave` can update the target's appearance. Each event carries `Data`, `Position` in the target and `PagePosition` in the surface. Disabling or removing the active target clears its entered state; release checks acceptance again. A target behind another view, clipped, disabled or below a modal cannot receive the drop.

`OnStart` and `OnEnd` describe the source's session. `OnEnd` receives `Result{Data, Dropped, Target}`. Escape, native touch cancellation, disabling or removing the source, or releasing outside an accepting target ends without dropping. Target placement uses the last committed geometry; native animations between commits are not sampled. This transfers values within the window; files from other apps arrive through `OnFileDrop`, and files leave through `Desktop.DragFiles` below.

Keep a menu, keyboard command or accessible action that performs the same operation. Dragging is a shortcut to that action. Tests use `app.DragTo("id:poster", "id:playlist")`, or a selected surface's `DragTo`. Both views must already fit in the visible window; the step sends a touch sequence through the responder without synthesizing a drop or scrolling during the drag. See [Testing](testing.md).

## Files out of the app

On macOS, Windows and Linux a view drags files the app made out to Finder, Explorer, a file manager, a mail draft, a chat window or any other app that takes files. `Desktop.DragFiles` returns their absolute paths; the drag starts once the press moves past the platform's drag distance, so a shorter press stays a press:

```go
core.View{
	Label: "Recording", OnPress: func(core.PressEvent) { open(rec) },
	Desktop: core.DesktopViewProps{
		DragFiles:      func() []string { return []string{rec.Path} },
		OnDragFilesEnd: func(op core.DragOperation) { status.Set(op.String()) },
	},
	Children: []core.Node{thumbnail(rec)},
}
```

The destination copies the files, or links to them when the user asks for an alias or a shortcut; `DragFilesMove` lets it move them, as Finder and Explorer do within one volume. `OnDragFilesEnd` receives `core.DragCopied`, `DragMoved`, `DragLinked` or `DragCancelled`, for example to remove a moved item from a list. While `DragFiles` returns none, or the view is disabled, the view drags nothing out and keeps its pan. A drop back on the app's own `OnFileDrop` view delivers the files' `file:` URLs. Mobile platforms and the web ignore `DragFiles`. Offer a press, menu item or keyboard command for the same action, such as `desktop.RevealFile`.

`app.DragFilesOut("id:recording", core.DragCopied)` returns the paths the nearest view around the match offers and ends the drag with the operation given; a view's `Props.DragFileList()` shows what it offers.
