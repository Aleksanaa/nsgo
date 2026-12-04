---
title: Components and state
description: Elements, components, signals and styles.
group: Core concepts
order: 50
---

## Elements

The screen is a tree of elements, which are Go struct values. `core` has the primitives: `View`, `Text`, `Image`, `Scroll`, `Input` and more. `ui` has the controls an app uses, such as `Button`, `Select`, `DatePicker` and `EmojiPicker`, in a look that follows the theme. (`base` holds the same controls without a look, for [component authors](authoring/index.md).)

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

`core.WebView` shows web content; an empty `WebSource` loads `about:blank` and reports the usual load and navigation events. Set `SourceFunc` to an empty source or call `Ref.Load(core.WebSource{})` to clear the previous page. Set `InjectedJavaScriptBeforeContentFunc` when the script before the page's own scripts follows a signal: when it changes, the view loads its source again with the new script, in place of the page it shows, even one the user or `Ref.Load` navigated to. Set `UserAgentSuffix` (TSX `userAgentSuffix`) to add a token, such as `Version/26.0 Safari/605.1.15`, after the platform's own user agent, or after `UserAgent` when that is set; on macOS and iOS a suffix to the platform's own takes effect only as the view is first made, and the web keeps its own user agent. Attach a `core.Ref` to call `Reload`, `GoBack` and `GoForward`. On native targets these commands keep the app's own HTML and data sources exempt from `core.AccessWebSchemes`; pages that create new navigations still follow the access policy.

On tvOS and in mini programs, `cx.Env().HasWebView()` is false. Mounting a `WebView` reports a `*core.WebError` through `OnError` (wrapping `errors.ErrUnsupported` in mini programs, where `<web-view>` fills a page of its own and `Ref.Evaluate` also answers with `errors.ErrUnsupported`) without loading a host web view; provide app content for those targets. In mini programs, `core.Native` and `core.Shader` also report `errors.ErrUnsupported` through `OnError`, and `core.CompileShader` and `core.CompileWGSL` return `errors.ErrUnsupported`.

On macOS, iOS, Windows, Linux and HarmonyOS, `OnNavigationStateChange` also reports same-document URL, history and title changes.

Set `WebView.Media` to `core.WebMicrophone`, `core.WebCamera` or both to allow a page’s `getUserMedia` requests. Declare the usage descriptions in `apple.info`, `RECORD_AUDIO` or `CAMERA` in `android.permissions`, and `microphone` or `camera` in `harmonyos.permissions`; the system still asks the user. On Android and HarmonyOS, a pending request is refused if the app removes one of its requested devices, the page leaves or the view closes while the system prompt is open. The page must request access again after such a change.

Set `WebView.Subresources` to a `core.WebSubresources` to let the pages load only what it allows, such as HTML the app did not write: `&core.WebSubresources{Schemes: []string{"data"}}` keeps a page from loading any remote script, stylesheet, image, font, media, `fetch`, WebSocket or frame while its `data:` images still show, and `Hosts` takes host patterns as `Access.WebHosts` does for the http, https, ws and wss URLs it allows. The top-level page is not held to it. It is read when the view is made, and holds on macOS and iOS (WebKit content rules), Linux (WebKitGTK content filters), Windows and Android, which always load `data:` and `blob:` URLs and, on Android, WebSockets. On the web it holds HTML sources through a Content-Security-Policy, while a URL source reports an error and loads nothing, as a view with a policy does on HarmonyOS. [Subresources](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/native-views.md#subresources)

`WebView.Muted` and `MutedFunc` (TSX `muted`) silence all page audio on Windows, Linux and HarmonyOS, including Web Audio and embedded frames. macOS 12 and iOS 15 or later suspend media playback while muted. Other hosts keep their usual playback. Updates apply to the current page and carry across navigations.

In TSX, a change of `injectedJavaScriptBeforeContentLoaded` loads the source again with the new script in the same web view, as `InjectedJavaScriptBeforeContentFunc` does; a change of `injectedJavaScript` makes a new web view, which loads the source anew, as a change of `userAgent`, `userAgentSuffix` or `mobile` does. On HarmonyOS, a change of either injected script makes a new web view and starts a new native history. On Windows and HarmonyOS each injected script runs in the main frame inside a block, so its top-level `let`, `const` and `class` declarations stay local to it; assign to `window` for a global the page should see.

Set `Mobile` (TSX `mobile`) to show a page as a phone sees it on Windows, macOS and Linux, for sites such as YouTube Shorts that switch videos with vertical swipes only on phones: the page gets a phone's user agent unless `UserAgent` is set and a touch screen without hover, and a drag with the mouse, or a wheel or trackpad scroll over what does not scroll, reaches it as a finger's swipe. Windows emulates a phone as Chrome's device mode does. macOS and Linux do it with a script, so their pages' stylesheets still see a mouse, and the touch events are untrusted, which a page may ignore. iOS, Android, HarmonyOS, the web and mini programs show pages as they are.

On macOS, iOS, Windows and Linux, `OnOpenWindow` receives new-window requests from a web page (and on the web from restricted HTML pages). The view creates no popup. Use the request's `URL` and `UserInitiated` to decide whether to navigate the same view with `Ref.Load`, open the URL elsewhere or ignore it. A restricted view sends refused requests to `OnError`, and on the web enforces `webview` host and scheme grants on initial sources, `Ref.Load`, `HTML` and `data:text/html` pages while blocking popups, downloads and top-level escapes in the iframe sandbox (cross-origin `http(s)` pages hide subsequent in-frame navigations behind the browser's same-origin policy).

Set `OnDownload` to save files that a web view's pages download on macOS, iOS, Linux, Windows and Android. Downloads save to `downloads/<id>/<file name>` inside the app's data directory and report their start, completion with byte count, or failure; views without `OnDownload`, or restricted views, cancel downloads.

`core.Video` plays a file or URL in the platform's player. On macOS, iOS and tvOS, set `Video.AudioSource` to a separate file or URL containing sound for a finite video clip. The player's audio comes from that source. The picture and sound start together, and `Ref.Seek` moves both on the same timeline. The video sets the playback duration, and shorter audio falls silent when it ends.

A transparent clip shows what is behind it as HEVC with alpha in a `.mov` on macOS (iOS uses the same non-opaque player layer), as VP9 with alpha in WebM on Linux with GStreamer's codecalpha plug-in (`gstreamer1.0-plugins-bad`, which a Linux package can recommend in `nsgo.yaml`, including with `Controls`), and in supporting browsers on the web (`<video>` with VP9 alpha WebM or HEVC with alpha). On macOS, iOS, Windows and Linux, a local clip whose alpha cannot be kept (WebM on Apple platforms, HEVC on Linux, and any on Windows until Media Foundation's alpha output has been checked on a Windows machine) makes `OnError` say so instead of the video showing in an opaque box: the error is a `*core.MediaError` whose `Reason` is `core.MediaErrorAlphaUnsupported`, so the app can decode that clip itself instead. Android (on a non-opaque `TextureView`) and the web, and remote URLs on every platform, play such clips as their decoder outputs them, which may be opaque.

`OnPause` and `OnPlay` follow the built-in controls on Apple, Android, Windows, Linux and the web. `OnPause` gives `VideoPauseControls` for a control’s pause. `Paused` applies when a source opens or its value changes. Volume, rate and layout changes keep a native pause or play, including a controls play while `Paused` remains true. Bind `PausedFunc` to your state and update it in those callbacks when your app shows its own play button.

`Rate` sets playback speed and `RateFunc` can change it during playback. Use `VideoInfo.RateChangeable` from `OnLoad` to show a speed control. Linux can change the rate of seekable videos when GstPlay and GStreamer's `scaletempo` filter are installed. The fallback player uses 1×.

Set `Video.Headers` to send HTTP request headers such as `Referer`, `User-Agent` or `Cookie` on Android and for direct HTTP files such as MP4 or MOV on Linux, macOS, iOS and tvOS.

```go
core.Video{
    Source:  "https://video.example/clip.mp4",
    Headers: map[string]string{"Referer": "https://video.example/player"},
}
```

The video copies the map when it mounts and uses the same headers if `SourceFunc` supplies a new URL. On Apple platforms, use a source with a known byte length and range support for seeking. The player sends the configured headers through same-origin redirects. The same headers also apply to a direct HTTP `AudioSource` file on Apple platforms. Playlist URLs ending in `.m3u` or `.m3u8` use the native loader.

On Linux, install GstPlay and GStreamer's `scaletempo` and `souphttpsrc` plug-ins. Use the final media URL if you set `User-Agent` or your `souphttpsrc` lacks the `location-trusted` property. With that property and the default user agent, GStreamer keeps app headers on same-origin redirects. The app's headers apply to the source file, and adaptive media segments use their own requests.

`core.CameraPreview` shows a camera's live picture inside the app's own view, on macOS with an `AVCaptureVideoPreviewLayer`. `Device` names one of `cx.Env().Cameras()` by its `ID`, or the system's default camera when empty; the list follows cameras as they connect and disconnect. It holds built-in and external cameras; Continuity and Desk View cameras need `NSCameraUseContinuityCameraDeviceType` and are not listed. `Mirrored` flips the picture as a mirror does, and `ResizeMode` fits it, `core.Cover` by default; `core.ScaleDown` shows as `core.Contain` and `core.Center` as `core.Cover`. The preview clips the picture to its box and corners, so a `CornerRadius` of half its size shows a round feed, which a panel can float over other apps as a camera bubble.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

The first time it shows, the preview asks for `core.PermissionCamera`, which needs `NSCameraUsageDescription` in `apple.info`. Refused, it shows nothing and `OnError` receives a `*core.Error` whose `Code` is `core.CodeDenied`. Without the usage description it reports the same without prompting, and `cx.PermissionStatus` stays not asked. A device that is not connected gives `core.CodeNotFound`, also when the shown camera is unplugged; the preview resumes when it comes back, and with an empty `Device` it follows the system's default camera. A session that fails while it runs gives a plain error. `cx.Env().CanPreviewCamera()` says whether the platform shows a camera: elsewhere, and headless in `nsgotest`, the preview is an empty box of its style. A test gives it the component with `nsgotest.Environment(core.Environment{OS: core.OSMacOS, CameraPreview: true})` and reports its failures with `App.Emit(selector, "error", core.CameraPreviewError{Reason: "denied"})`.

## Components

A component is a function that takes a scope and returns an element. It runs once; what changes later is driven by signals.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

A component with props is a type with a `Render` method:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

`ui.ToastContent` can omit its close button with `NoClose`, add a `Trailing` node, and dismiss the toast through `OnPress`. An `Action` whose label needs more than 40% of the row moves under the title and description, at the trailing edge, so long or translated labels need no shortening. `Toasts.NoClose` hides close buttons across the stack.

`Toaster.Limit` makes the toasts a queue: the oldest show, an error and one that stays until dismissed first unless `ToastContent.Priority` sets `PriorityNormal` (and `PriorityHigh` puts any toast ahead of waiting normal ones), those beyond the limit waiting in their place with their timeout starting when they show, and `Toaster.Waiting` counts them for a stack's own count. A toast's timeout also waits while the app is in the background. `Toasts.Polite` reads them as a polite status region instead of an alert, an error keeping its alert, and `Toasts.Motion` sets their entering and leaving, Sonner's where a field is zero and none under `ReduceMotion`.

`ui.Toasts.Style` and `StyleFunc` customize every toast surface, including its background, border, corners and padding. The stack's style merges over the theme, followed by each `ToastContent.Style` and `StyleFunc`. Each `StyleFunc` runs after its corresponding `Style` and updates when its signals change. A `Color` in these styles colors the title, and the description at reduced opacity, so text stays legible on a dark or colored surface. The entry, exit and swipe phases still apply their motion styles. In TSX, set the `style` prop of `Toasts` and pass `style` or `styleFunc` to `show` for one toast.

## Signals

A signal holds a value. Reading it inside a function an element calls, such as `ContentFunc`, subscribes that part of the screen, and only that part updates when the value changes.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

A signal of a whole slice updates every row that reads it. `core.NewCollection` holds items by key, each in a signal of its own, so a row follows its own item and changing one item runs one row:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Other state is built on signals the same way:

- `core.NewSelector` tells whether a key is the selected one, and runs only the rows a selection leaves and reaches.
- `core.NewHistory` keeps a value with undo and redo, its `CanUndo` and `CanRedo` signals for an Edit menu.
- `core.NewPersisted` keeps a typed value in the app's storage as versioned JSON, migrating what older versions wrote.
- `core.From` follows a source outside the graph, such as a subscription that delivers on another goroutine.

## Styles

`core.Style` follows CSS: flexbox and grid, paddings and margins, corners, borders, shadows, gradients, transforms and states such as `Active`. Elements also take Tailwind classes through `Class`:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Themes give `ui`'s components their look in light and dark.

## Desktop apps

`nsgo.Run(Root)` shows one root view. A desktop app can open what it shows itself instead: `nsgo.Run(App)` runs `func App(app *core.Scope)` once, and it opens windows, panels, tray icons and global shortcuts with `desktop`, which share its signals. This works on macOS, Windows and Linux; on macOS `examples/tray` keeps out of the Dock and lives in the menu bar. `nsgo.Run(App, nsgo.StartHidden())` opens the main window without showing it, so a tray app, or one the system launched at login (`desktop.LaunchedAtLogin`), does not flash it; the app shows it with `app.MainWindow().Show()`. Phones and the web show the app as they launch it.

A window opened with `desktop.WindowOptions{Maximized: true}`, or the main window with `nsgo.WindowMaximized()`, opens maximized, zoomed on macOS, without showing at its size first, and `desktop.Maximized` reads true in it from its first frame; restoring it gives back its size. `desktop.SetMaximized` sets the state later, and called as the content mounts it opens the window so too, where `desktop.ToggleMaximize` flips whatever the state is.

To reopen the main window where the user left it, keep its frame in the app's storage and pass it to `desktop.SetMainWindowFrame` in the app function before `nsgo.SetMainView`, so the window opens there rather than showing at its default size and then moving. `nsgo.WindowFrame` does the same as a `Run` option, but a `Run` option can't read storage. Save `desktop.Frame` as it changes. macOS and Windows restore the position and size, and keep a window that no screen would show within reach. Linux restores the size, and the position under X11.

```go
func App(app *core.Scope) {
	frame := core.NewPersisted(app, "window.frame", core.WindowFrame{}, core.PersistOptions{})
	desktop.SetMainWindowFrame(app, core.Untracked(app, frame.Get))
	nsgo.SetMainView(app, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			if f := desktop.Frame(cx); f.Width > 0 {
				_ = frame.Set(f)
			}
		})
		return Root(cx)
	})
}
```

A window opened with `desktop.WindowOptions{TitleBar: desktop.TitleBarHidden, TitleBarHeight: 40}`, or the main window with `nsgo.WindowTitleBar(core.TitleBarHidden, 40)`, opens without the system's title bar, as a game or an immersive app wants, and never shows it first: the content fills the window up to its top edge at the size asked for, and the platform centers its window controls in the bar's height, 0 being its own. `desktop.TitleBar` reads the bar's height on top as the content mounts, and the area the controls keep, macOS's traffic lights on the left and Windows' caption buttons on the right, from the first frame the window shows; Linux draws no controls and reports the height alone. Mark the bar's background with `Desktop.WindowDrag` so the window still moves, as with `desktop.SetTitleBar`, which changes it later. `WindowDrag` is a view's: what a canvas draws has no drag regions of its own, so a canvas app puts a view with `Desktop.WindowDrag` over the strip `desktop.TitleBar` reports. In full screen the window has no title bar and `desktop.TitleBar` reads zero, macOS showing its own with the traffic lights while the pointer is at the screen's top; leaving full screen hides it again.

`desktop.SetWindowLevel` keeps a window above the others, as a timer or a desktop pet does, or below them, and `desktop.SetWindowFrame` moves and sizes it. `desktop.CanSetWindowLevel` and `desktop.CanPlaceWindows` say whether they take effect in a window's scope: both do on macOS, Windows and Linux under X11, and neither for an ordinary Wayland toplevel, whose compositor stacks and places it.

A window opened with `desktop.WindowOptions{Transparent: true}`, or the main window with `nsgo.WindowTransparent()`, has no background or frame, so the desktop shows wherever the app draws nothing, as for a desktop pet or a widget; a view with `Desktop.WindowDrag` moves it. `NoShadow` drops the system's shadow and `SkipTaskbar` keeps the window off the Windows taskbar and Alt+Tab and the X11 task list, and `desktop.SetWindowTransparent`, `SetWindowShadow` and `SetSkipTaskbar` change them later. Windows changes transparency only in a window opened transparent, which has no shadow, and Wayland has no hint to keep a window off its task list. `desktop.CanMakeWindowsTransparent` and `desktop.CanSkipTaskbar` say in a window's scope whether these take effect: transparency needs DirectComposition on Windows and a compositor on Linux, as X11 without one has none, and on macOS `desktop.SetDockVisible` takes the app off the Dock.

A window or panel opened with `ExcludeFromCapture: true` in `desktop.WindowOptions` or `desktop.PanelOptions`, or the main window with `nsgo.WindowExcludedFromCapture()`, stays out of screenshots, screen recordings and screen sharing from its first frame, as a recorder's controls, a countdown or a password prompt need, and `desktop.SetWindowExcludedFromCapture` turns it on or off later. `desktop.CanExcludeWindowsFromCapture` says in a window's scope whether it takes effect: on macOS, and on Windows 10 version 2004 and later, where the capture shows what is behind the window. Linux, phones and the web have no such setting. macOS sets the window's sharing type to none, which AppKit documents as keeping other processes from reading the window; whether a recorder honours it depends on the capture API it uses, so check the recorders that matter to the app. macOS 26 was seen, in a session without a display, to keep a window's sharing type at none when it was turned back on for capture; the window then stays excluded and the app's log says so. While a window is excluded, `Scope.Capture` of it reports an error rather than an image.

## Terminal

Import `base/terminal` and create a session with `terminal.New(terminal.Options{Conn: conn})` for a remote stream, or set `Command` for a local program on macOS, Linux or Windows. Render `terminal.View{Terminal: session}` and call `Close` when the session ends. `Options.ImageLimit` bounds Kitty graphics storage in bytes: zero uses 64 MiB, a negative value disables images. Programs can send RGB, RGBA or PNG images and Unicode placeholder placements.

Call `Search(text)` to highlight matches in the screen and scrollback, `SearchNext` and `SearchPrevious` to select them, and `EndSearch` to clear them. `Options.OnSearch` reports `SearchStatus`; `Theme.Search`, `SearchText`, `SearchSelected` and `SearchSelectedText` set match colors. Shells that emit OSC 133 markers support Alt/Option-click within their active command input to move the cursor. NSGo does not install shell integration scripts.
