# Changelog

## [Unreleased]

## [0.5.0] - 2026-12-04

### Breaking changes

- A desktop window's default title bar now blends with the app instead of showing the system's opaque strip (#2852 by @houko): an app that wants the previous title bar calls

  ```go
  desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)
  ```
- Name a `chat.Composer`'s editor and suggestion list after its `TestID`, as `TestID-input` and `TestID-suggestions`, so two composers' editors differ; tests that find a composer with a `TestID` by `id:composer` find it by `id:<TestID>-input` instead (#2971 by @houko).
- `core.SuggestOptions` takes its triggers in `Triggers`, each a `core.SuggestTrigger` with the `Text`, `AllowSpaces` and `AllowedPrefixes` the options had (#3121 by @houko): replace `core.SuggestOptions{Trigger: "#", AllowSpaces: true}` with

  ```go
  core.SuggestOptions{Triggers: []core.SuggestTrigger{{Text: "#", AllowSpaces: true}}}
  ```
- `core.Style.FlexShrink` is a `core.FlexShrink` instead of a `float32`, and a box that grows, `core.Scroll`, `core.List` and the boxes around them now shrink by default: write `FlexShrink: core.NoShrink` for `FlexShrink: 0` where such a box must keep its size, `FlexShrink: core.Shrink(n)` for any other factor, and drop `FlexShrink: 1` beside `FlexGrow: 1`.
- In a `base/diff` `DiffView` with `Patch`, `Annotation.Line`, `Line.Line` and `LineRange`'s `Start` and `End` are lines of the file named by their new `File` field, as its numbers show them less one: `Annotation.Line` and `LineRange` were indices into every file's shown lines, and `Line.Line` from `OnLineNumberPress` an index into its file's shown lines, so `@@ -10` gave 0 for its first line where it now gives 9 (#3022 by @houko): give each annotation its file's path and that file's line, such as `diff.Annotation{ID: id, File: "b.go", Side: diff.New, Line: 0}` for b.go's line 1, and read `File` with the line in `OnLineNumberPress`, `OnLineSelectionChange`, `RenderAddAnnotation` and `Ref.SelectedLines`; `OldValue` and `NewValue` views leave `File` empty and count as before.
- `nsgo mcp` reserves the tool names `record` and `export`, so `automation.Register` now refuses an app-defined tool by either name (#3078 by @houko): rename such a tool.
- Remove `tsx.Limits.Stack` and the `stack` key of `-limits`, as TSX's native engine bounds every call at 4,096 frames: delete the field and the key; a recursion past that depth still throws a catchable `RangeError`.
- Move formulas out of NSGo into [NSGo Formula](https://github.com/nsgo-dev/nsgo-formula): `base/formula` and `tsx/formula` are gone, and TSX imports `Formula` from `nsgo-formula` rather than `nsgo/base`. Add the module with `go get github.com/nsgo-dev/nsgo-formula`, import `formula "github.com/nsgo-dev/nsgo-formula"` in place of `github.com/nsgo-dev/nsgo/base/formula` and `_ "github.com/nsgo-dev/nsgo-formula/tsx"` in place of `github.com/nsgo-dev/nsgo/tsx/formula`, and in TSX

  ```tsx
  import { Formula } from "nsgo-formula";
  ```

  A sandbox imports it once `Sandbox.Modules` lists `"nsgo-formula"`.
- Take back what the 0.4.1 nightlies added to `base` and `core` only for libraries wrapping `base`, restoring v0.4.0's API, so apps on v0.4.0 change nothing (#3148 by @oneo-me): `base.Hooks` and the `Ref`s it came with; parts the app places (`Parts`, `CollapsibleTrigger`, `CollapsiblePanel`, `ProgressTrack`, `AvatarImage`, `PaginationControl`, `ScrollbarThumb`, `CalendarGrid`, `CalendarCell`, `TimeFieldSegment`, `DatePickerInput`, `SelectTrigger`, `SelectList`, `ResizablePanel` and `ResizableHandle` as children, and the rest); part refs and hooks on `Checkbox`, `Switch` and `Slider`; `core.Input`'s `ClassFunc`, `PartStates` and `OnKeyDown`, and `PartStates` on `core.Text`, `core.Image` and `core.Scroll` with `core.Scroll.ClassFunc`; the exported `RovingGroup`, `ListNav`, `Typeahead`, `PopupState`, `PopupStack`, `CarouselState`, `core.Ref.ListShownRows` and `ActivationReason`; `DateField` and the interactive `Table` (`Mode`, `RevealRow`, `TableRowHeader`); and the options no NSGo component used, such as `KeepMounted`, `PopupRef`, `Modality`, `Anchor`, `Multiple` on `Select`, `Autocomplete`, `CursorApart`, `SlidesPerPage`, `OnResizing`, `SwipeDirections` and `MinStepsBetweenThumbs`. An app built on a nightly goes back to v0.4.0's forms:
  - `base.SliderValue` is `base.SingleValue(v)` or `base.RangeValue(a, b)` again, read with `.End` and `.Start`, and each thumb's ref, label and test ID are `ThumbRef`, `StartThumbRef`, `StartLabel`, `ThumbTestID` and `StartThumbTestID`.
  - `base.TimeField` holds a `base.TimeOfDay`, not a pointer, and the segment looks are `base.TimeField`'s and `base.DatePicker`'s own fields again, not a `SegmentLook`.
  - `base.Collapsible` takes its `Content` and `Reveal` again, with its trigger among its children, and `AccordionPanel.Reveal` is a `func() bool`.
  - `OnChange` of `base.Accordion` drops the press, `OnChange` of `base.Select` and `base.Combobox` takes the value (`*string`, `[]string`), `List.OnSelectionChange` takes the `Selection` alone, as `ui.List`'s does, and the popups' `OnCancel` takes no `Reason`.
  - `base.Popover`'s and `base.HoverCard`'s `OnPosition` take a `core.OverlayPosition`, `base.Tooltip.Disabled` is a `bool`, and `base.TableRow` is a `base.TablePart` again.
- Skip hidden resources and reject symlinks and likely credentials in packages (#2720 by @J4ck1e2000): remove symlinks and secrets from packaged directories, and list exact safe exceptions under `build.allow_resources`.
- Make formulas and diagrams `TextView` plugins: `RenderMath`, `RenderDiagram`, `IsDiagram`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` are gone, and display formulas and diagrams share `PartDrawing` and `PartDrawingScroll` in place of `PartMathBlockScroll`, `PartDiagramBlock` and `PartDiagramBlockScroll`, `PartMathBlock` styling only a formula's TeX. Replace `RenderMath: formula.RenderMath, RenderDiagram: diagram.RenderDiagram` with

  ```go
  Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()}
  ```

  a custom `RenderMath` or `RenderDiagram` function with `textview.Plugin{RenderMath: f}` or `textview.Plugin{CodeLanguage: "mermaid", RenderCode: f}`, `NoMathBlockScrollbar` and `NoDiagramBlockScrollbar` with `NoDrawingScrollbar`, and in TSX `renderMath={f}` and `renderDiagram={f}` with `plugins={[{ renderMath: f }, { codeLanguage: "mermaid", renderCode: f }]}`.
- Move Mermaid diagrams out of NSGo into [NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram): `base/diagram` and `tsx/diagram` are gone, and TSX imports `Diagram` from `nsgo-diagram` rather than `nsgo/base` (#3056). Add the module with `go get github.com/nsgo-dev/nsgo-diagram`, import `diagram "github.com/nsgo-dev/nsgo-diagram"` in place of `github.com/nsgo-dev/nsgo/base/diagram` and `_ "github.com/nsgo-dev/nsgo-diagram/tsx"` in place of `github.com/nsgo-dev/nsgo/tsx/diagram`, and in TSX

  ```tsx
  import { Diagram } from "nsgo-diagram";
  ```

  A sandbox imports it once `Sandbox.Modules` lists `"nsgo-diagram"`.
- `ui.Command.Empty` is a `core.Node` that takes the no-match message's place, and the message's words moved to `EmptyText` (#3024): replace `Empty: "Nothing found"` with `EmptyText: "Nothing found"`.

### Highlights

- Build WeChat and Douyin mini games: new `minigame_wechat` and `minigame_douyin` targets paint every view onto the game's screen, with sound, shaders, networking, the keyboard, subpackages and `nsgo publish miniprogram`.
- TSX apps run on moejs instead of goja, two to seven times as fast with far fewer allocations.
- An agent driving an app through `nsgo mcp` can record its steps and export them as an `nsgotest` test.
- Desktop apps can drag files out to Finder, Explorer and Linux file managers, put files on the clipboard, open windows maximized or with a hidden title bar, and restore the main window's saved frame without a jump.
- Formulas and Mermaid diagrams moved into their own modules, NSGo Formula and NSGo Diagram, and the APIs added to `base` only for wrapping libraries were taken back: see Breaking changes for how to update.

### Features

- Build WeChat and Douyin mini games with the `minigame_wechat` and `minigame_douyin` targets, which paint every view onto the game's screen canvas (group opacity and blending, tinted and rounded images, spread shadows) and recognize touches in Go (taps, presses, scrolling, pull to refresh), with `nsgo.yaml`'s `minigame.orientation`, `minigame.appid` and `minigame.ios_high_performance` (Refs #2671).
- Run TSX apps on moejs instead of goja, which runs their JavaScript two to seven times as fast with far fewer allocations, and makes `tsx.Limits.Memory` bound what a sandboxed package keeps, objects and closures included; a built-in that knows its size, such as `new ArrayBuffer`, throws a catchable `RangeError` past the budget, and a budget cut drops the promise reactions queued in its slice.
- Record an agent's `nsgo mcp` steps as an `nsgotest` test: each step answers its Go line, `view:` refs become stable selectors, and `export` writes a `_test.go` file, starting the app at the main window's size and in the locale it ran in and advancing the clock between steps by as long as the live app ran, that `go tool nsgo test` replays headless (#3078 by @houko).
- Drag files out of the app to Finder, Explorer, a Linux file manager or another app with `core.View.Desktop.DragFiles`, learn whether they were copied, moved or linked through `OnDragFilesEnd`, and test it with `nsgotest`'s `DragFilesOut` (#2829 by @houko).
- `Env.Battery` and `Scope.OnBatteryChange` report the device's charge and charging state on macOS, iOS, watchOS, Windows, Linux and Android, and on the web where the browser exposes it (#2891 by @Laotree).
- `core.CameraPreview` shows a camera's live picture inside the app's own view on macOS, mirrored and fitted as asked and clipped to its corners for a round camera bubble, `Env.Cameras` lists the cameras it can show as they come and go, and `Env.CanPreviewCamera` says where it shows one; it asks for the camera permission and reports a refusal through `OnError` (#2864 by @houko).
- Support ordered multi-stroke keyboard shortcuts in `core.Scope.OnKey`, `OnKeyWith`, `OnKeySequence` and `OnKeySequenceWith`, with `core.KeySequenceTimeout` expiry, cancellation, conflict resolution and owner-lifecycle cleanup across all backends (#2930 by @houko).

### Bug fixes

- Start published web apps with dozens of resources, which showed a blank page because the loader put `nsgo.json` and the resource map in the Go environment, over the 8 KiB `wasm_exec.js` allows (#2894 by @houko).
- Go back on one Escape typed in a focused text field that does not take the key itself on macOS, Windows and the web, as on Linux and in headless tests, so a dialog with a field closes on the first Escape (#3120 by @houko).
- Prepare and measure text on macOS, iOS, tvOS and watchOS with fewer allocations and no reflection, so a table redrawn every frame lays out its cells about a fifth faster (#2939 by @Heyana).
- Scroll 40 points a mouse wheel line on macOS, as Safari and Chrome do, instead of 10, so a `Scroll` or `List` no longer crawls under a notched mouse wheel and moves as far as an `OnWheel` view does (#3038 by @houko).
- Ease mouse-wheel notches in Windows scroll views instead of jumping a notch at a time (#3003 by @XiaoMengXinX).
- Draw on the headless software GPU (`gpu.NewSoftwareRenderer`, `nsgotest`) on every core and without re-reading shader constants per fragment, so a lit 3D scene renders about seven times faster on a 12-core machine, with the same pixels (#3067 by @houko).

### Security

- Seed `crypto/rand` in mini programs from the host's secure `getRandomValues` into ChaCha20 instead of serving `Math.random`, falling back to weak entropy, with `Env.HasSecureRandom` false, on Alipay, in Douyin's sandbox and on a Douyin base library before 2.87.0 (#3061).

<details>
<summary>More changes</summary>

#### Features

- Preview back on Android through an app's own page layers with `Scope.OnBackPressWith` and `BackOptions`, and leave back to the system, with its preview of leaving the app, when no handler takes it (#2608).
- Add the `apple` package for apps calling Apple frameworks NSGo does not wrap: GC-safe Objective-C blocks (`NewBlock`, `NewBlockWithCleanup`), `OnMain` and `WithAutoreleasePool`, the backends' own implementations, on macOS, iOS, tvOS and watchOS (#2828 by @houko).
- Import VideoToolbox's NV12 and P010 frames as GPU textures without copying on macOS and iOS through `gpu.ExternalIOSurface`, which takes an IOSurface or a `CVPixelBuffer` (#2740 by @oneo-me).
- Give `ui.Badge` a `TestID` that names its capsule for tests and a `Style` merged over its own, colors included (#3025 by @houko).
- Add `Drawing.SetTextRendering(core.TextRenderingGeometricPrecision)` and TSX's `ctx.textRendering = "geometricPrecision"`, which place canvas text off the pixel grid so moving text glides and its fill stays on its stroke (#2953 by @oneo-me).
- Give `chat.Composer` its editor's `Ref`, `OnFocus`, `OnBlur`, `OnSelectionChange` and `OnCaretMove`, so an app can focus it and follow its caret (#2971 by @houko).
- Open and close a chat transcript's find bar from an app's own button or menu with `ConversationState.OpenSearch` and `CloseSearch`, which give the focus back as Mod+F and Escape do (#2974 by @houko).
- Sign a `chat.Turn`'s prompt and response with an avatar and a name through `User` and `Agent` (`chat.Author`), and stream the gallery's Conversation reply with its characters fading in.
- Put files on the clipboard on macOS, Windows and Linux with `core.Scope.WriteClipboardFiles`, so pasting into Finder, Explorer or a Linux file manager copies them, `ReadClipboardFiles` reads them back and `nsgotest` records them in `App.ClipboardFiles` (#2867 by @houko).
- Add `PasteBehavior` to `chat.Composer`, so `core.PasteReport` keeps a paste out of the draft for `OnPaste` to handle, such as attaching a large paste as a file (#3028 by @houko).
- Follow several triggers in one `core.Suggest`, each with its own rules, the one that opened in `Trigger`, and one `AtStart` only where it starts the text (#3121 by @houko).
- Give `chat.Composer` `Triggers` beside `Suggest`'s `@`, such as commands after `/` at the draft's start, skills after `$` and issues after `#`, each with its own rows, label and `OnAccept` (#3121 by @houko).
- Hear a `base.SuggestList`'s or `ui.SuggestList`'s accepted row with `OnAccept`, which returns the text it inserts, `""` for none, and name the list by trigger with `LabelFunc` (#2972 by @houko).
- Load older turns into a `chat.Conversation` or `chat.FloatingConversation` with `OnLoadMoreAtStart` and `LoadMoreAtStartThreshold`, keep the turn being read in place as they arrive with `core.Scroll`'s new `AnchorContent`, which both transcripts set, and stop following the end before revealing a turn with `ConversationState.StopFollowing` (#2973 by @houko).
- Read the time since the user's last input in any app with `desktop.IdleTime` and `desktop.CanReadIdleTime`, and hear them go idle and come back with `desktop.WatchIdle`, on macOS, Windows, and Linux under GNOME, X11 or KDE Plasma; `nsgotest.App.SetIdleTime` drives it in tests and `core.AccessIdleTime` gates it (#2977 by @houko).
- `desktop.WindowOptions.Maximized` and `nsgo.WindowMaximized()` open a window maximized, zoomed on macOS, without showing it at its size first, and `desktop.SetMaximized` sets the state instead of toggling it (#2816 by @houko).
- `desktop.WindowOptions.TitleBar` and `TitleBarHeight` and `nsgo.WindowTitleBar` open a window with a hidden title bar on macOS, Windows and Linux without showing the system's first, and `desktop.TitleBar` reads the bar's height from the content's first mount and the controls' area from the first frame the window shows (#2851 by @houko).
- Hold review comments per file in one multi-file `base/diff` patch view: annotations stay on their file's line as other files and hunks change and hide with a collapsed file, and lines selected on the numbers stay within one file (#3022 by @houko).
- `core.NewDrawing` records a drawing that measures its text with a given engine, and `Drawing.WrapText`, `FillTextBox` and `StrokeTextBox` wrap and align text at a width (#2741).
- Add reactive `LanguageFunc` to `base/editor.Editor` and `base/diff.DiffView`, and reactive `UnifiedFunc` to `base/diff.DiffView` and `ui/diff.View` (#2911 by @houko).
- Show a language server's inlay hints in `base/editor` and `ui/editor` with `Decoration.Inlay` and `InlaySide`: text at a position that takes its width, so the text after it moves, wraps and scrolls with it, while carets, presses, selections, copies and positions see only the document's text, and the hints follow their places through edits; `Styles.Inlay` styles them, in `ui` as muted text a point smaller on a faint rounded box (#3133 by @luckbyte).
- `Env.Network` follows connectivity on HarmonyOS, in mini programs and in mini games, where cellular types report as expensive (#3033 by @Laotree).
- Keep a window or panel out of screenshots, screen recordings and screen sharing on macOS and Windows 10 version 2004 and later with `ExcludeFromCapture` in `desktop.WindowOptions` and `desktop.PanelOptions`, `nsgo.WindowExcludedFromCapture` for the main window, `desktop.SetWindowExcludedFromCapture` and `desktop.CanExcludeWindowsFromCapture` (#2826 by @houko).
- Stop a test run at its first failing test with `nsgo test -failfast` (#2900 by @Laotree).
- `GPUReadPixels` reads a GPU view's pixels from a capture of its window under `nsgo test -target` (#2760 by @oneo-me).
- `i18n.RegionalOf`, `DatePattern`, `FormatDateToParts`, `MonthNames`, `WeekdayNames` and `DayPeriods` read a locale's first day of the week, date patterns, typed date parts and names of months, weekdays and day periods by its string (#2959 by @oneo-me).
- Draw `TrayOptions.View` into the tray icon on Linux, at the StatusNotifierItem icon sizes, updating it as the view changes (#2868).
- Open the main window at a frame the app keeps in its storage with `desktop.SetMainWindowFrame`, called in the app function before `nsgo.SetMainView`, so a restored window no longer shows at `WindowSize` and then jumps (#2981 by @houko).
- `nsgotest.Locale` starts a test's app in a locale, keeping the rest of its default environment (#3078 by @houko).
- List microphones on macOS with `microphone.Devices`, hear them connect, disconnect and change default with `WatchDevices`, and record from a chosen one with `RecordOptions.Device` or `CaptureFrom` while the system's default stays as it is, tested with `nsgotest.Microphone`'s `Devices` and `SetDevices` (#2865 by @houko).
- Play sounds, players and `audio.NewOutput` in WeChat and Douyin mini games through the host's WebAudioContext and InnerAudioContext, with no gesture to unlock them (Refs #2671).
- Add `examples/minigame`, Catch the Star, the smallest mini game to build for WeChat and Douyin and try on a phone.
- Draw shader views, shader effects, canvas shaders and `gpu.View` in mini games through the screen's WebGL 2 context, built with the shader compilers only when the game compiles shaders or links `gpu`, with `Env.SupportsGPU()` true where WebGL 2 exists (Fixes #3073).
- Reach WeChat's and Douyin's mini program and mini game host APIs with package `miniprogram`: launch options and `OnShow`, share cards and the share menu, group share tickets, hosted data and a friend ranking drawn by an open data context (`minigame.friend_ranking`) and shown through `miniprogram.RankingImage`, rewarded, interstitial and banner ads, virtual payments, subscribe messages and the game club button, each gated by `Env.HasMiniProgramAPI` (Fixes #2672).
- Tell whether an app runs as a mini game or a mini program, and on which platform, with `miniprogram.Current()`, for leaving out what a platform's review refuses, such as external links, without NSGo's internal build tags (#2672).
- Mini games type into text fields through the platform's keyboard (`wx.showKeyboard`, `tt.showKeyboard`), which follows the field's value, length limit, return key and submit behavior and closes as the field blurs, draw a caret in the focused field, and load app fonts (`nsgo.Fonts`, `Scope.RegisterFont`) with the game's `loadFont` (Refs #2671).
- Run `net/http`, `fetch` and `WebSocket` in WeChat and Douyin mini games over the platform's `request` and `connectSocket`, with a domain missing from the allow-list reported as the platform's error (Refs #2671).
- Move a mini game's resources out of its 4 MB main package with `nsgo.yaml`'s `minigame.subpackages`: `build` lays them out in subpackages, declares them in `game.json` (`subPackages` on Douyin), and checks the sizes after the layout, naming the biggest resources when the main package is too large; preloaded subpackages load before the game starts behind a progress bar, and the others the first time the game reads one of their files (Refs #2671).
- Add `minigame.webgl` to `nsgo.yaml`: `false` keeps a mini game's 2D screen and leaves the shader compilers out whatever packages it links, so a game that needs WeChat's iOS high-performance mode but draws no shader no longer draws through WebGL 2, and `true` takes WebGL 2 without a shader (Fixes #3119 by @houko).
- Add `Env.HasSecureRandom`, false only in a mini program or mini game on a host without a secure random source, such as Douyin mini games, whose API documents none, where `crypto/rand` is seeded from weak entropy (#3061).
- Add a daily Nightly workflow (`.github/workflows/nightly.yml`) that publishes a `vX.Y.(Z+1)-nightly.YYYYMMDD` prerelease with prebuilt `nsgo` archives from `main` at 00:00 UTC when new commits have landed.
- Add `nsgotest.ProcessMemory`, which reads the process's memory in tests: its physical footprint on Apple platforms, resident set on Linux and Android, and working set on Windows (#3074 by @oneo-me).
- Record in `nsgotest` the scrolls an app asks a scroll view for, to a point or by a distance and whether animated, in `View.Scrolls`, as `WebCommands` and `Seeks` record what a web view and a video were asked (#2643 by @iFwu).
- Frost the desktop and the windows behind a transparent panel or window on macOS through a view whose backdrop blur names an `IOS.BackdropMaterial`, within the view's corner radius and with nothing drawn outside it, as a recorder's controls or a launcher's card do (#2862 by @houko).
- Measure a `core.Path`, find the point and direction at a length along it, trim it to a part and read its segments, to draw paths on, move along them and morph between them (#2794 by @oneo-me).
- Add `core.Persisted.GetUntracked`, which reads the value without subscribing the running computation, as `Signal` and `Memo` do (#2979 by @houko).
- List pinned packaging downloads with `nsgo fetch -target` for offline caches seeded through `NSGO_DOWNLOADS_DIR` (#2860 by @J4ck1e2000, reported in #2815 by @houko).
- Support Google Play staged rollouts and localized release notes in the bundle's release edit (#2709 by @J4ck1e2000).
- Let a popover's trigger be disabled, still showing its tooltip, and add `OnPress` to `base.Popover` and `ui.Popover`, which runs before a press opens the popover and keeps it closed by returning false (#3122 by @houko).
- Measure cold startup with `core.ProcessStart()` and pin the launch time in tests with `nsgotest.PinProcessStart` (#2705 by @J4ck1e2000).
- Add `nsgo publish miniprogram`, which previews or uploads a built WeChat or Douyin mini game or mini program through `miniprogram-ci`, WeChat DevTools, `tmg` or `tma`, with a `-check` preflight that names the address a WeChat upload key's IP allowlist needs, a timeout on each step and keys redacted from errors (#2723 by @houko).
- Add `base.Rating`, the unstyled rating under `ui.Rating`, with half stars, a preview under the pointer, a press on the score that clears it unless `NoClear` is set, and a read-only form that assistive technology reads as an image named by its score (#3015 by @oneo-me).
- Move between a `base.Accordion`'s triggers with Up, Down, Home and End (#2956 by @oneo-me), page a `base.Slider` with Shift and an arrow (#3015 by @oneo-me), end a `base.Scrollbar`'s or a `base.ResizablePanelGroup`'s drag where it began with Escape (#2987 by @oneo-me), load more of a `base.List` as its keys reach the last row (#3092 by @oneo-me), and tell screen readers how many items of a `base.Combobox` match what was typed (#3041 by @oneo-me).
- Add `core.RoleTreeGrid`, `core.RoleRowHeader` and `View.AccessibilityPosition`, a row's index and its table's row count and an item's place among its siblings, for screen readers on the web, macOS, Windows and Linux, and `Scope.Spare` for what a `core.List` cell's row registered outside it (#3046 by @oneo-me).
- Give `core.View` and `core.Overlay` `DescribedBy`, and `core.Overlay` the focus and keys a `core.View` takes, its description and hidden state, `AnchorFunc`, `AlignOffset` and `Centered`, and report its anchor's box and its going out of sight in `OverlayPosition` (#3093 by @oneo-me).
- Add `mobile.SavePhoto` to save images to Photos on iOS with add-only authorization and to MediaStore on Android (#2765 by @XiaoMengXinX).
- Add `apple.share_open_app`, which has the iOS share extension open the app at `<first url_scheme>://nsgo-share` once a share is saved instead of saying to open it, falling back to the confirmation if the app does not open; it calls `UIApplication` from the extension, an App Review risk the app opts into (#2921 by @houko).
- Let any package draw a code language in `TextView` with a `textview.Plugin`'s `CodeLanguage` and `RenderCode`, copied as its fenced source, shown as code while it streams in and fitted to `textview.BlockWidth`.
- Report whether a tray icon can be seen through `Tray.Visible`, tracked, which macOS turns false while its menu bar has no room for the icon, as behind a MacBook's notch, Linux while no StatusNotifierWatcher took it and Windows before Explorer has a notification area, and `nsgotest` `SetTrayVisible` to test an app's fallback (#2863 by @houko).
- Let a package prefix its types' TSX declarations with `tsx.TypePrefix`, an option of `tsx.Register`, as `TypePrefix("Chip")` declares `chips.Size` as `ChipSize` (#3056).
- Give `ui.Command`, and so `ui.CommandDialog`, `Header`, `Footer`, `SearchSuffix`, `RenderItem` and `RenderGroup` as `base.Command` has them, and export its default row as `ui.CommandRow` for a `RenderItem` to wrap (#3024).
- `nsgo init` takes the template as its first of two arguments, such as `nsgo init tsx hello`, and a name that is neither built in nor a module path, such as `platformer2d`, creates the app from NSGo Game's template of that name (#2756 by @houko).
- Show `launch_screen` on the web while the WebAssembly loads: its background from the first paint instead of a white page, its image or the app's icon and name, and a download bar in the new `launch_screen.progress` color, fading out once the app draws (#2901 by @houko).
- `desktop.Window.NativeHandle`, and `desktop.NativeWindow` for the window a view is in, return a window's or panel's identity on its platform for system APIs NSGo does not wrap, such as capture filters: the `CGWindowID` and `NSWindow` on macOS, the `HWND` on Windows and the XID on X11 (#2827).
- Blend the default desktop title bar with the app: it takes the opaque color along the top of the content and a title that reads on it, through a transparent title bar on macOS, the caption color on Windows 11 with the closest light or dark caption on Windows 10, and GTK's header bar on Linux, following the content and the appearance as they change, with `desktop.TitleBarSystem` for the system's opaque title bar and `nsgotest.App.WindowBackground` for the color in tests (#2852 by @houko).
- Shrink a box that grows by default, as well as `core.Scroll`, `core.List` and the boxes around them that set no size on their scroll axis, so a list or scroll view scrolls however deep it sits, and make `Style.FlexShrink` a `core.FlexShrink` set with `core.Shrink(n)` or `core.NoShrink`.
- Build NSGo with Go 1.27.4 or later: an app that declares it selects it through `GOTOOLCHAIN` unless that names a fixed toolchain, and an app whose `go.mod` names an older Go raises it once with `go get` or `go mod tidy` (#3006 by @Laotree).
- Lay out iOS screens with navigation bars with less main-thread work, restyling and measuring a bar only when its header changes and laying out the next screen's bar before it is pushed (#2747, #2780 by @Heyana).
- Run route, modal and style transitions on macOS and iOS at up to the screen's highest refresh rate, such as ProMotion's 120 Hz, and include the worst frame time as `max` in `nsgo test -fps` output (#2716 by @Heyana).
- `nsgo dev` no longer rebuilds and restarts the app when only a `_test.go` file changes (#3078 by @houko).
- Warn in `nsgo build` and `nsgo check` for a mini program whose app compiles shaders or links `gpu`, which mini programs cannot draw (#3073).
- Warn in `nsgo build` for a WeChat mini game that draws with WebGL 2 without `minigame.ios_high_performance`, as WeChat on iOS has WebGL 2 only in its high-performance modes (#3073).
- The share item in a WeChat or Douyin mini program's or mini game's menu stays as the platform has it until the app calls `miniprogram.ShowShareMenu` or `miniprogram.OnShareRequest`: where the platform leaves it off (WeChat, and Douyin's mini programs below base library 2.91.0) existing apps keep it off, Douyin's mini programs answer no card of their own until the app sets one so the platform's card stays, and the card `OnShareRequest` sets is shared once the app asks (#2672).
- `nsgo build -target minigame_wechat` warns when the game has no AppID (#3114 by @houko): WeChat's developer tool refuses to open a mini game with `touristappid`, so the warning says to set `minigame.appid.wechat` to the game's AppID or a test account's from the sandbox.
- Name the package and call that put a mini game on WebGL 2 in `nsgo build`, with `minigame.webgl: false` as the way out, and drop the iOS WebGL 2 warning for a game that sets it (#3119 by @houko).
- Blend a view's `IOS.BackdropMaterial` behind the window in a transparent window or panel on macOS, so it shows the blurred desktop rather than the app's own drawing behind it; give a view over the app's drawing a blur by its radius alone to keep blurring that drawing (#2862 by @houko).
- Have a controlled `base.Slider` follow `Value` during a drag, so a value the app holds back or rewrites shows at once (#3015 by @oneo-me).
- Have screen readers hear a `base.Calendar`'s days, weekdays and months in the user's language, put its Tab stop on the first day that can be picked when no day is selected and today is not shown, and swap a range's ends when its end is picked before its start (#2994 by @oneo-me).
- Draw NSGo's own overlay scroll bars on the web, as on macOS and Windows, instead of the browser's: they show while the user scrolls a scroll view or multiline input or moves the mouse along its edge, fade when it rests, and drag by the thumb as on macOS.
- `nsgo check` and every build report a `launch_screen` image that does not exist (#2901 by @houko).

#### Bug fixes

- Open menus at their translated triggers and close them when the same trigger is pressed again (#3002 by @XiaoMengXinX).
- Keep short sounds from blocking the main thread on macOS and iOS, and stop remaking every pixel image a canvas draws each frame there once it draws more than eight (#2743 by @oneo-me).
- Keep canvases drawn at the same time on macOS and iOS, such as concurrent `nsgotest.Render` calls, from taking each other's colors, clips and marks, with or without shadows (#3031, #3036 by @oneo-me).
- Keep the empty line between two paragraphs on macOS and iOS when the first one ends in punctuation CoreText hangs past the line's edge, such as a CJK full stop in a paragraph that just fits its width (#2605 by @iFwu).
- Reuse the crop of a sprite-sheet frame drawn again on macOS and iOS instead of making a new image at every draw, and keep up to 16 tints of a small image so effects drawn in many colors no longer re-tint it at every draw (#2814 by @houko).
- Restore and immediately follow the user's per-app language when clearing an in-app language override on iOS and macOS, without replacing a newer Settings choice (#2711 by @houko).
- Stop `nsgotest.Render` crashing or drawing the wrong color when one image is drawn in several tints on macOS, release the tints and atlas tiles a render caches, and keep a few tints per image so a sprite drawn in alternating colors no longer re-tints its bitmap at every draw (#2807 by @houko).
- Match bare selector names such as `live` and `state` as test IDs, labels or text in `nsgotest` (#2751 by @J4ck1e2000).
- Close the software keyboard when switching away from a focused field in `ui.TabShell` (#2713 by @J4ck1e2000).
- Stop headless test steps from hanging on continuous posts and log the busiest poster's call site (#2763 by @J4ck1e2000).
- Tint images and read and write canvas pixels in WeChat DevTools' mini game simulator, whose ImageData comes from another realm and stopped the game with a CopyBytesToGo panic (#3151 by @houko).
- Skip translation coverage warnings for inaccessible `internal` catalogs and reject their override keys before generating Go (#2965 by @J4ck1e2000, reported in #2932 by @houko).
- Stop Escape in a chat find bar from focusing where an earlier Mod+F found the focus after the search was closed through `Search().Close` (#2974 by @houko).
- Write numbers in each language's own digits and symbols again, by CLDR 48: Arabic-Indic digits and the Arabic sign mark in Egyptian and Saudi Arabic, Persian digits, Swedish's `−` and the percent patterns and grouping each locale has, which v0.4.0 had replaced with Latin digits and ASCII signs (#2949 by @oneo-me).
- Close a window on macOS that closes itself while it is key, such as from an `OnKey("escape", ...)` handler calling `desktop.CloseWindow`, instead of leaving it on screen for good, and apply batches queued while a batch applies on macOS, Windows and Linux rather than leaving them waiting (#2767 by @oneo-me, reported in #2746 by @jiaz).
- `desktop.Maximized` reads true from the first frame of a window opened maximized, instead of false until the platform's first report (#2816 by @houko).
- Track arcs, ellipses and round rectangles a canvas draws without allocating, so a canvas redrawn every frame with many shapes no longer keeps the garbage collector busy (#2838 by @houko).
- Place `FillText` and `StrokeText` aligned with `TextAlignRight` by their right end, as `TextAlignEnd` and `FillTextBox` do (#2766 by @oneo-me).
- Give each row a `core.Show`, `core.Dynamic` or `core.Group` renders inside a `ui.FormSection` a hairline of its own, and a branch that renders nothing none, so hidden conditional rows no longer double a line or draw one along the card's edge (#2975 by @houko).
- Show a `gpu.View`'s frames in a window the app opens, and in a desktop window that shows without the focus (#2760 by @oneo-me).
- Run `apple.OnMain` callbacks in headless macOS tests that opt in through `nsgotest.Main` or `nsgotest.MainFunc` (#2842 by @J4ck1e2000).
- Keep headless point presses from reaching controls behind a pointer-accepting overlay (#2710 by @J4ck1e2000).
- Deliver host events kept before the app listened in the order the host sent them across the names whose listeners were added in the same turn, instead of name by name (#3019 by @houko).
- Start weeks in China and the United Arab Emirates on Monday and in Iceland on Sunday, by CLDR 48's weekData, which now generates the first days and likely regions (#2959 by @oneo-me).
- Stop ghost icon buttons without an action from crashing on pointer or keyboard activation (#2978 by @J4ck1e2000).
- Fill a ghost `ui.IconButton` while `Selected` holds, as its doc says, with hover and press a step past that fill (#2976 by @houko).
- Skip canvas ellipses and arcs with negative radii without changing the path (#2847).
- Cancel in-flight local `file:` image reads when their context is cancelled, report progress across chunks, and avoid caching cancelled reads (#2793 by @jiaz).
- Write a `.gitignore` for `.nsgo/` and `dist/` with `nsgo init -template go` as with the TSX templates, and keep a `.gitignore` the directory already has instead of refusing it (#2830 by @houko).
- Keep `nsgo init`'s test independent of the count the app starts with, and say "Pressed 1 time" after one press (#3005 by @Laotree).
- Relabel an iOS screen's back button when the title of the screen below changes, as an app switching its language does, instead of leaving it bare (#2772).
- Decode `devicectl` device ECIDs as unsigned 64-bit integers so listing or targeting Apple devices succeeds when a paired device has an ECID above `math.MaxInt64` (#2800 by @Heyana).
- Release a screen's header symbol buttons on iOS when the screen is deleted (#2716 by @Heyana).
- Keep a scroll view following a non-animated `ScrollTo` past its end on iOS and tvOS while a layout animation shrinks it, such as a chat pinned to its last message as the software keyboard opens, instead of stopping at the end of the taller frame shown mid-animation (#2940 by @iFwu).
- Fall back to a sibling `.icns` or PNG app icon on macOS when Xcode's `actool` predates Icon Composer support (#2658 by @abenoharukas).
- Preserve the requested font size when reloading Fontconfig-scaled bitmap fonts (such as Noto Color Emoji) for Linux direct text rendering so emojis render at the layout size instead of their native strike size.
- Allow dragging the edges and corners of `TitleBarHidden` windows to resize them on Linux (#2801 by @jiaz).
- Keep visible trailing `core.List` cells bound during rapid animated `ScrollTo` commands instead of advancing `scrollTracker.offset` ahead of platform scroll reports (#2792 by @jiaz).
- Let normal maximizable windows enter native full screen in macOS apps hiding the Dock with `nsgo.HideDock()` or `desktop.SetDockVisible(cx, false)` (#2840 by @houko).
- Stop macOS apps re-rendering on every frame of a display brightness ramp and asking AVFoundation for the camera on every environment refresh: the camera is probed once and followed through device connect and disconnect notifications, display and backing-scale notifications arriving in one run loop turn refresh once, and a change of `HDRHeadroom` alone updates the environment at most four times a second, ending with the settled value (#2813 by @houko).
- Hide a `HideOnBlur` panel on macOS when the user clicks back into the app that was in front, such as its window or Finder's desktop (#2946 by @oneo-me).
- Report the initial updater state on standalone macOS apps at launch instead of waiting for the first update event (#2737 by @XiaoMengXinX).
- Show a text input's text at once as a scroll brings it into sight on macOS, instead of once the scroll rests.
- Keep a multiline `Input` on macOS on TextKit 2 while it scrolls, measures and places the input method's window, so its caret stays the font's height and a press below its last line keeps the caret where it lands (#2604 by @iFwu).
- Ask `OnQuitRequest` before closing a window that would end a macOS app (#2697).
- Capture the whole window in `nsgo test -target macos` screenshots when part of it is off its screen, as a window larger than the screen is on a 1024×768 CI runner, instead of leaving that part transparent (#2788).
- Enter every view under the pointer on `App.Hover` under `nsgo test -target macos`, not only the pressable ancestor, so a tooltip or hover handler on a view inside a button fires as it does in the app (#3039 by @houko).
- Keep macOS test panels with `HideOnBlur` open through desktop focus changes until the test calls `Surface.BlurWindow()` (#2928 by @J4ck1e2000).
- `nsgotest.Idiom` and `nsgotest.VerticalBarEdge` without `nsgotest.Environment` keep the headless default of `Env.CanRenderDrawings` (#3078 by @houko).
- Start mini games in WeChat DevTools' simulator, where `Go.run` refused the instance `WXWebAssembly` made in another realm (#3135 by @houko).
- Answer `Scope.ImageSize` and `Scope.PrefetchImage` in WeChat and Douyin mini games, which have no `getImageInfo`, by loading the image through `createImage` after its subpackage, and stop a mini program's `ImageSize` from panicking when the host fails it without a result (Refs #2671).
- Load a mini game's or mini program canvas's image that did not load again on a later draw after a backoff, and at once when the app asks for it through `Scope.ImageSize` or `Scope.PrefetchImage`, where it stayed failed (Refs #2671).
- Stop a mini game from freezing when a field is removed while the keyboard is open and the host answers `hideKeyboard` at once (Refs #2671).
- Keep a mini game's text field focused, with the keyboard's input reaching it, when the app moves the focus to it from another field in one update, where the closing of the first field's keyboard blurred it (Refs #2671).
- Take a mini game's AppID in `nsgo publish miniprogram` as `nsgo build` does: `minigame.appid`, then the built project's, then `miniprogram.appid` with a warning (Refs #2723).
- Start `nsgo test -env GOOS=js -env GOARCH=wasm` under a usual shell's environment, which Go's `wasm_exec.js` refused as longer than its limit.
- A WeChat or Douyin mini game built with shaders shows its friend ranking (`miniprogram.RankingImage`): the open data context's shared canvas is drawn as a WebGL texture rather than onto the offscreen canvas the game paints its other views on, which the platforms do not allow (Fixes #3107).
- `Scope.Secrets` in WeChat mini games uses WeChat's encrypted storage from base library 2.21.3, where it was always unavailable because mini games have no `wx.canIUse`.
- Draw a canvas that animates or is redrawn several times a second on a WeChat mini program straight onto a canvas node of its own instead of encoding a PNG picture each time it changes, keeping canvases drawn once or now and then, such as icons, as pictures, so a canvas redrawn every frame no longer plays as a slideshow, and warn a `game: true` app built for QQ, Alipay or Douyin mini programs, which still show canvases as pictures (#3118 by @houko).
- Read bundled files with `Scope.ReadAsset` in mini programs, which answered `ErrAssetsUnavailable` for every asset, from the package's `resources/` folder; a missing file answers `ErrAssetNotFound` (#3060 by @houko).
- Have \`nsgotest\` presses put the software keyboard away as \`KeyboardShouldPersistTaps\` says on iOS and Android, and say that a tap under \`KeyboardTapsNever\` still reaches what it lands on, as the platforms do (#2773).
- Name a `ui.Select` or `ui.Combobox` option's row by the option's `TestID` when it has one, so tests can press an option independent of its position; a select's other rows keep the field's `TestID`, `-` and their index (#3020).
- Start a canvas's rounded rectangle at its top edge on macOS, iOS and Linux, as on the other targets, so dashes start in the same place (#2794 by @oneo-me).
- Retry transient failures when downloading pinned packaging assets (#2860 by @J4ck1e2000, reported in #2815 by @houko).
- Report a pipeline `gpu.RenderPass.SetPipeline` refuses because its targets, formats, sample count or depth format do not fit the pass as an `ErrInvalidDescriptor` error through `ViewProps.OnError` and `SoftwareRenderer.LastError`, in release builds too, instead of only skipping its draws (#3086 by @houko).
- `desktop.MainWindow` and `desktop.CurrentWindow` now return the existing main window for `nsgo.Run(Root)` on Windows and Linux, whose close runs `OnClosing` and follows `desktop.SetShutdownMode`, so the app keeps running while other windows stay open or with `ShutdownOnExplicit` (#2841 by @J4ck1e2000).
- Preserve the platform's appearance and capabilities when a target test sets only `nsgotest.VerticalBarEdge` (#3088 by @J4ck1e2000).
- Make release Wasm and third-party notices reproducible across equivalent plain and Homebrew Go installations (#2856 by @J4ck1e2000, reported in #2809 by @houko).
- Restore Canvas drawings, including icons, and pixel-buffer images when a web app returns to the foreground (#2991 by @hanxi).
- Continue the gallery's WebAssembly download from the last received byte after a tab switch, a reload or a platform change, instead of downloading the file again (#2590 by @Laotree).
- Make `Scope.Disposed` safe to read from worker goroutines (#2897 by @J4ck1e2000).
- Fail a screenshot whose surface closes before or while it is taken with a closed surface error, instead of crashing the tests on macOS and Windows (#2964 by @J4ck1e2000).
- Leave presses on a faded scroll indicator to the content on macOS and the web, and narrow the strip along a scroll view's edge that takes the bar to a third of a short view on every desktop, so the lower half of an overflowing tab strip's buttons presses again (#3089 by @houko).
- Keep a Select’s placeholder and default accessible name in sync with the app’s language without losing focus or closing its list (#2980 by @J4ck1e2000).
- Run the named WGSL vertex, fragment, or compute function in GPU pipelines, with the selected compute function’s workgroup size (#3062 by @J4ck1e2000).
- Expose `ui.Sidebar`'s rows to assistive technology as a group of buttons rather than one button holding them all, which VoiceOver read as a single control.
- Keep `cx.Secrets()` working on the iOS, tvOS and watchOS simulators, whose builds the Keychain refused with OSStatus -34018 (#2968 by @oneo-me).
- Document that the software GPU (`gpu.SoftwareRenderer`, headless `GPUReadPixels`) is bit-exact only on one architecture, as fused multiply-add on arm64 and other FMA targets moves a few edge pixels by one level, so cross-architecture goldens need a per-channel tolerance (#3085 by @houko).
- Keep a `gpu.SoftwareRenderer` from holding on to every frame it renders, so a long offscreen render no longer grows memory with its frame count: `FrameCount` reads a counter, and `DebugEvents` keeps the last 4096 events (#3084 by @houko).
- Stop the dedicated headless browser when its test runner is killed (#3072 by @J4ck1e2000).
- Answer the permissions a test answers (`PermissionAnswers`, `NotificationAnswer`, `GrantPermission`) from `nsgotest`'s model under `nsgo test -target` too, with the notifications they allow, so a request no longer waits on the system's prompt on an unattended machine (#3090 by @houko).
- Scroll programs in a terminal's alternate screen or mouse mode, such as `less`, the way the platform scrolls instead of the opposite way (#2934 by @bypanghu).
- Remove `go test`'s work directory after a `nsgo test -failfast` run stops on a failure, and keep tests' `t.TempDir` in it, so its paths are about 26 characters longer (#2927 by @Laotree).
- Move a `ui.Toasts` action whose label needs more than 40% of the row onto its own line under the title and description, at the trailing edge, instead of squeezing them to a word per line (#3023 by @houko).
- Redraw a `ui.Button` glyph when its `Icon` func reads a signal that changes, as its `TextFunc` label does (#2774).
- A share extension whose executable has no `LC_MAIN` entry point is refused with the `_NSExtensionMain` entry App Store Connect requires, as one entering elsewhere is (#2756 by @houko).
- A single-line input on iOS draws a value longer than it on one line, clipped, while it is not being edited, instead of wrapping it under its height (#2724 by @houko).
- A single-line input on iOS ends a value longer than it in an ellipsis at its content box while it is not being edited, instead of drawing it on past its padding and its edge (#2749 by @houko).
- Land an animated `Ref.ScrollToIndexAt` on its row when the rows on the way are measured, even hundreds of rows past the measured ones, instead of stopping short of it with the list still pinned (#2719 by @houko).
- Fill the whole QuickLook thumbnail at Retina scale instead of its bottom-left quarter (#2731 by @oneo-me).
- Show the app's icon and name in the iOS share extension and say the share was saved and to open the app, or why it failed, in the app's languages, then close the whole share sheet, which completing before the extension's view appeared had left open over an undismissable view; a failure cancels the request with its error and a provider that never answers times out after 30 seconds (#2668 by @houko).
- Link the iOS share extension with `_NSExtensionMain` as its entry point, which App Store Connect requires (error 90898), and fail `nsgo build` when it is not (#2718 by @houko).
- Measure a wrapped text on Apple platforms at the width it is drawn at, so a line that fits by under half a point no longer leaves a blank line under the paragraph (#2733 by @houko).
- Scroll a scroll view in `nsgotest` `Drag` and `Scroll` on watchOS simulators whose SwiftUI ignores the simulated finger (#2734).
- `nsgotest`'s `WaitFor` fails naming how many views a selector matches and how to narrow it, instead of a generic timeout, when it matches several (#3040 by @houko).
- Keep DOM updates and canvas sprites batched on the web without requiring `'unsafe-eval'` (#2915 by @houko).
- Keep web apps running when a privacy extension such as AdGuard answers `navigator.getBattery` with a stand-in that cannot be listened to; the app no longer exits on start and stops taking input.
- Keep web apps styled under same-origin Content Security Policies that disallow inline styles (#2916 by @houko).
- Stop `core` importing `net` on Windows through the crash report lock's `golang.org/x/sys/windows` import, so an offline app links networking only through its backend or its own code (#2989 by @houko).
- Stop a Windows window from crashing on a frame whose changes all lie outside it (#2757 by @oneo-me).
- Draw the system resize border and rounded corners on Windows windows with a hidden title bar and a Mica backdrop (#3014 by @eurake).
- Keep Windows multiline input scrolling stable across pastes and UI commits, with working scrollbar dragging and scroll commands (#2802, #2803 by @ayuayue).
- Restore keyboard editing when a populated Windows text field becomes editable again (#3012 by @coderxuzy).
- Keep Windows multiline input scrolling at the user's chosen position after pasting or navigating to the end (#2661 by @ayuayue).
- Windows text selections keep extending as a held mouse drag reaches or passes a scroll viewport edge (#2808 by @ayuayue).
- Let Windows `WindowDragOn` regions drag when a later sibling has transformed descendants, `PointerEventsBoxNone`, or overflow (#2804 by @jiaz).
- Size centered zoomable scroll content to its visible bounds, re-center it after iOS viewport resizes, and stop cancelled Android zoom drags without momentum.

</details>
