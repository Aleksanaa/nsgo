---
title: Platform services
description: Alerts, the clipboard, opening links and files, menu icons, the app’s lifecycle, the battery, orientation and system gestures.
group: Platform features
order: 64
---

## Alerts and the clipboard

`cx.ShowAlert` shows the platform's alert or action sheet. Its `Actions` come back by index, and a role draws the cancel and destructive buttons the platform's way. On macOS, alerts and file pickers use a sheet while their window is visible. A hidden, minimized or offscreen window, or a tray app without a window, opens the dialog separately instead. Closing the requesting window cancels its dialogs.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

A test answers an alert as a user does; see [Testing](testing.md).

`SetClipboard` writes text and `SetClipboardImage` an image. `ReadClipboard`, `ReadClipboardImage` and `ReadClipboardFiles` answer asynchronously, and `HasClipboardText` and `HasClipboardImage` read what the clipboard holds without a paste notice. `core.FileFromURL` opens the URLs `ReadClipboardFiles` and `View.OnFileDrop` give as a `core.File`: `file:` URLs, and on the web `blob:` URLs.

tvOS has no public pasteboard. Clipboard writes are ignored, reads return no content, and presence checks return false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

On macOS, Windows and Linux, `WriteClipboardFiles` puts files on the clipboard as a file manager's copy does, so pasting into Finder, Explorer or a Linux file manager copies them, and `ReadClipboardFiles` answers their `file:` URLs. It takes absolute paths and an optional callback that receives the write error; other platforms report `CodeUnavailable`.

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

On macOS and Windows, `ReadClipboardItems` gives a snapshot of all available byte representations up to 48 MiB. Each item carries ordered `ClipboardRepresentation` values with a native `Type` and its raw `Data`, including presence-only formats with empty data. `ClipboardFormats` lists native format names without copying their payloads. To restore a snapshot, pass it to `WriteClipboardItems` together with an optional callback that receives the write error. An empty slice clears the clipboard. Compare values from `ClipboardChangeCount` for equality to detect a new copy, including when the copied text is identical.

macOS keeps the item boundaries and pasteboard type names. Windows uses one item and preserves byte-backed Win32 names such as `CF_HDROP` and registered formats such as `Rich Text Format`. It combines items with distinct formats on write and uses a zero byte for an empty payload. GDI handles, owner-display formats and private numeric format IDs are omitted. On other platforms, the read and write callbacks receive `CodeUnavailable` and the count callback receives `-1`.

## Opening links and files

`cx.OpenURL` opens a URL in the system's browser or app, and `core.CheckURL` says what it refuses: no scheme, over 16 KiB, spaces, a web address without a host, and `javascript:`, `data:`, `blob:`, `file:`, `about:` and `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` opens a file the app has in the app associated with its type, and `cx.Share` shows the system's share sheet for files, text or both across macOS, iOS, Android, Windows, Linux (through the desktop portal or file manager) and the web (`navigator.share`). A `core.SharedFile` is a path on disk — or, for `Share` on the web and anywhere a file is held in memory, its `Data` bytes — with the name and type the other app sees. On Android, an existing `content://` URI the app already holds can be passed in `URI` to `OpenFile` or `Share`; other targets reject that field. On desktops, `desktop.RevealFile` shows a file or folder selected in Finder, Explorer or the file manager, and `desktop.TrashFile` moves it to the Trash or Recycle Bin; it never deletes permanently, answering `core.ErrNoTrash` and leaving the item in place where the volume has no trash or the trash would not keep it, such as a file larger than the Recycle Bin.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` receives text and files for [`android.share_types`](building/integration.md#incoming-shares-on-android) or [`apple.share_types`](building/integration.md#incoming-shares-on-ios). Android shares can start the app; iOS queues them in an App Group until the app is active or the user next opens it. Pending shares wait for the first handler. iOS retains the inbox batch until the callback returns; delivery is at least once across a process exit. Text arrives in `Text`, and files arrive as readable cache copies with `Path`, `Name` and `MIME`. Move or copy a file to persistent storage if it needs to outlive the cache.

`desktop.LookUp` shows the system's dictionary panel for a text, as a three-finger tap does on macOS, drawn over a box in a view: a selection's text and box with its `Selectable` view's `Ref`. `desktop.CanLookUp` says whether it can, in a window on macOS; Windows, Linux and the web have no such panel. In tests, `nsgotest.App.LookUps` lists the panels shown where `nsgotest.Environment` sets `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` asks for file previews, starting at an index, and updates the files when called again while the panel is open. `desktop.CanQuickLook` reports availability in an app's own window on macOS and Windows, and on Linux when the session exposes GNOME Sushi's running or activatable D-Bus service. Windows uses the file type's registered preview handler; supported formats depend on the installed handlers or previewer. A true result means the platform was asked, not that it rendered the file.

Space or Escape closes the panel. Arrow keys select files in the request on Windows and in Sushi versions that report selection and ownership on X11. On Wayland, Linux currently opens an unparented preview; automatic owner-close and arrow selection are unavailable. KDE-specific previewers and the web are unsupported.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Native menu icons

`desktop.MenuItem.Icon` shows an icon beside an item in application, Dock, tray and popup menus on macOS, Windows and Linux. A `desktop.MenuIcon` takes a parsed vector icon (`SVG`, such as `lucide.Folder()`), encoded image bytes (`Data`, PNG, JPEG, GIF, WebP or SVG) or a local/asset/pixel `core.ImageSource` (`Source`). Setting `Template` tints a monochrome image with the menu's text color, following light and dark appearance (and highlight state on macOS); monochrome `SVG` icons are treated as templates by default.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Icons load synchronously from local sources; remote URLs and invalid images leave the item without an icon. Menu labels, shortcuts and check/radio indicators keep their native behavior.

In tests, `nsgotest.MenuItem.Icon` records each item's icon in `app.Menu`, `app.DockMenu` and `app.PopupMenu`.

## Lifecycle and the device

`cx.Env().Lifecycle()` says whether the app is active, inactive or in the background: on desktops the window `cx` is in, so a minimized window's content can pause while another window shows, and in the app's own scope all its windows together. `desktop.Minimized(cx)` says whether that window is minimized, and `desktop.FrontmostApp(cx)` which application is in front on the desktop, the app itself included, and whether its window is in full screen, as a desktop pet or a time tracker follows it; `desktop.CanReadFrontmostApp(cx)` says whether it is followed, on macOS, Windows, X11 and supported Wayland compositors. `cx.OnQuit` cleans up as it quits, however it does, with 200 ms for its work. `desktop.OnQuitRequest` can cancel or defer a desktop Quit menu item or `desktop.RequestQuit(cx)`. On macOS, Windows and Linux it also runs after `OnClosing` when closing a window would end the app. `desktop.RequestRestart(cx)` asks the same handlers before restarting; `desktop.Restart(cx)` remains immediate. Updater relaunches on Linux and Windows also ask, so saving can cancel or defer them. When the system reports logout, restart or shutdown, `q.Forced()` is true and the app proceeds through `OnQuit`. Check `Forced()` before asking the user for a decision. `cx.SetAppearance` forces light or dark, `cx.SetLocale` chooses the language, `cx.OnKey` binds a keyboard shortcut, which rests while what its owner shows is hidden or under a dialog unless `core.KeyOptions{OverModals: true}` keeps it, which takes its key before the application menu does unless `YieldsToMenu` leaves it to an enabled menu item taking the same shortcut where the focus is (while a text field or web view has the focus, a `MenuNotEditing` item leaves the binding its key and keeps the key from later items with the same shortcut, and Linux's menu takes no key pressed without Control, Alt or a logo key, so the binding keeps such a key there), which works in the window `cx` is in unless `AllSurfaces` binds it in every window and panel of the app, those opened later too, for an app-wide shortcut, which rests in all of them while what its owner shows is hidden in the window it is bound in, and which leaves a focused control the keys it uses, a button its Return and Space and a slider, tab bar or radio group its arrows, unless bound with `core.KeyAlways` or `core.KeyNotEditing`; `cx.OnOpenFiles` hears documents opened on macOS, Windows, Linux and iOS. iOS imports regular files into app-owned temporary storage; move them to `cx.DataDir()` to retain them. On macOS, closing the window that supplied the application menu restores the most recent surviving window's menu, or the default when none remains.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

On Wayland, frontmost-app tracking requires version 2 or later of the compositor's wlr foreign-toplevel protocol; other compositors report `CanReadFrontmostApp` false. Its ID is the Wayland application ID, its name comes from the desktop entry when available, and its PID is 0. Packaged Windows apps use their AUMID instead of a frame-host path. macOS follows AppKit's fullscreen presentation state rather than inferring it from window size.

`cx.Env().DeviceName()` is the name the user gave the device, and `cx.Env().DeviceModel()` its hardware model, such as `Mac15,7`, `iPhone15,2` or `Google Pixel 8`, so an app can tell two paired devices apart. macOS, Android, Windows and Linux give both; iOS gives the model, and the name only to an app with Apple's user-assigned device name entitlement. watchOS gives its hardware identifier, HarmonyOS its market name or product model, and mini programs the platform's brand and model; those targets leave the user-assigned name empty. The web gives neither. Tests set them with `nsgotest.Environment`.

`cx.Env().ThermalState()` reports `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` or `ThermalCritical` on Apple platforms and Android API 29 or later. `cx.Env().LowPowerMode()` reports `core.LowPowerOn` or `LowPowerOff` on Apple platforms, Android, Windows and Linux sessions with power-profiles-daemon. Where the system gives no value, the reads return `ThermalUnknown` and `LowPowerUnknown`. Each read follows changes independently, so an app can adjust its workload while it runs. In tests set `ThermalState` and `LowPowerMode` on `core.Environment` through `nsgotest.Environment` or `app.SetEnvironment`.

## Battery

`cx.Env().Battery()` reads the device's charge from 0 to 1 (or `-1` where the platform reports no level) and its state: `core.BatteryUnplugged`, `BatteryCharging` or `BatteryFull`, or `BatteryUnknown` where the target reports none. A view that reads it follows each change, and `cx.OnBatteryChange(func(b core.Battery) { … })` hears them without one. macOS, iOS, watchOS, Windows, Linux and Android report the battery, and the web where the browser exposes `navigator.getBattery`; tvOS, HarmonyOS and mini programs report unknown. In tests set `Battery` on `core.Environment`.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Keeping the display awake

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` holds the display on until the returned release function runs or the current scope is disposed. On Android the hold applies while the app is visible. On the web it works in a secure context with Screen Wake Lock support, and the page requests the lock again when it becomes visible. Safari can require a press or key before granting the first request. Computer-only holds have no effect on these two platforms.

## Interface orientation

Call `cx.RequestOrientation(core.OrientationLandscape)` in a full-screen player's scope to ask iOS, Android, HarmonyOS or the browser for landscape. The latest request whose scope is alive takes effect. When that scope ends, the previous request resumes or the app returns to its usual orientation policy.

On iOS 16 and later the request can rotate the interface immediately. On older iOS versions it restricts the next system rotation. A presented modal's `IOS.SupportedOrientations` takes precedence. On Android and HarmonyOS, a mix of portrait and landscape directions that the system cannot represent is reduced to one allowed direction, preferring the one already shown. Android may disregard orientation requests in large-screen or multi-window modes.

In a web app, call `desktop.ToggleFullScreen(cx)` from a press handler that opens the player's scope. The browser enters full screen from the press, then NSGo applies the player's orientation request. Leaving full screen releases the lock. The browser console reports unsupported operations and refusals.

`nsgotest.App.Orientation` records the latest requested mask, with zero for the usual orientation policy.

## System edge gestures

A game with touch controls at the edge of the screen can call `mobile.DeferSystemGestures` while the controls are active. Use the returned function to release the request early. It also ends when its scope is cleaned up. Requests from multiple scopes in the same window combine.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS uses physical screen edges. Android 10 and later use rectangles in surface points measured from the top-left. Keep the rectangles around the controls that need them. Android reserves its home gesture and caps the area an app can exclude from Back. `nsgotest.App.SystemGestures` gives tests the current combined request on their main surface. Use `Surface.SystemGestures()` for another window.

## Overlays on Android

`mobile.OpenOverlay` shows a view of the app's over other apps on Android, a tree of its own that shares the app's signals, and a foreground service keeps the app running while it shows. The app lists `SYSTEM_ALERT_WINDOW` under `android.permissions`, and the user grants it in the system's settings, which `mobile.RequestOverlayPermission` opens; without it the overlay ends at once and `OnEnd` hears why. It takes touches but leaves the keys and the touches around it to the app in front, unless it is `Focusable` or `Passive`, and moves with `desktop.SetWindowFrame` from its content. Other platforms open none.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Next

- [Notifications](notifications.md): permission, badges and presses.
- [Forms](forms.md): text fields and the keyboard.
- [Embedding](embedding.md): services a host app gives its embedded app.
- [nsgo.yaml](building/configuration.md): the permissions and files a package needs.
