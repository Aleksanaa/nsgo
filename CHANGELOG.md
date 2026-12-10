# Changelog

## [Unreleased]

## [0.6.0] - 2026-12-10

### Breaking changes

- Standalone Android builds (`nsgo build -target android_arm64`) no longer bundle Google Play Review, Play In-App Updates, or `play-services-*` bytecode in `classes.dex`, as the Android SDK License prohibits redistributing them (#3111, #3634). Apps that need Google Play Review or Play In-App Updates on Android should build with `nsgo build -embed` and add `com.google.android.play:review` / `com.google.android.play:app-update` in their host Gradle build (with the keep rules in `internal/platform/android/runtime/play-review.pro`).
- Change `core.Keyframes` from `uint8` to a comparable value type holding either a built-in set (`core.KeyframesSpin`, `core.KeyframesPing`, `core.KeyframesPulse`, `core.KeyframesBounce`, now variables rather than constants) or a custom set from `core.CustomKeyframes` (#2873): replace any `k != 0` check with `k.Active()` (or `anim.Active()`) and compare custom animations with `Equal`.
- Replace `core.RSXform` and `Drawing.DrawAtlas(img, rects, xforms, alphas)` with `core.AtlasTransform` (a 2×3 affine transform `{A, B, C, D, TX, TY}`) and `Drawing.DrawAtlas(img, sprites []core.AtlasSprite)`, where `core.AtlasSprite` carries `Rect`, `Transform` and a multiply `Color` (zero meaning opaque white, matching `CanvasVertex.Color` and `DrawTintedImageFrom`) (#2683): pass a `[]core.AtlasSprite` slice instead of parallel `rects`, `xforms` and `alphas` slices, map `RSXform{SCos: c, SSin: s, TX: x, TY: y}` to `AtlasTransform{A: c, B: s, C: -s, D: c, TX: x, TY: y}`, and replace per-sprite alpha with `Color: core.RGBA(0xffffff, alpha)`.
- Replace `core.CanvasMesh` and `DrawOp.Mesh` with `Drawing.Vertices`, `DrawOp.VertexStart`, `DrawOp.VertexLen`, and `Drawing.MeshVertices(op)` (and move `DrawOp.ImageRect()` to `Drawing.ImageRect(op)`) (#3287): read recorded mesh triangles through `d.MeshVertices(&op)` instead of `op.Mesh.Vertices`.
- `core.KeyLabel` now takes a fourth `lang string` BCP 47 tag for localized key words (#2933 by @houko): pass a language tag (or `""` for English), or call `cx.KeyLabel(key)` to follow the app's language:

  ```go
  core.KeyLabel("mod+space", os, apple, lang)
  ```
- Rename `project.MiniGameSubpackage` to `project.Subpackage` and `project.MatchMiniGameResource` to `project.MatchSubpackageResource` so `miniprogram.subpackages` and `minigame.subpackages` share them (#3102): replace each `project.MiniGameSubpackage` with `project.Subpackage` and each `project.MatchMiniGameResource` with `project.MatchSubpackageResource`.
- `nsgo dev -preview` no longer offers the app's TSX theme (#3207 by @oneo-me).
- TSX moves out of NSGo into [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx), a module of its own with its plugin, templates and examples (#3157 by @oneo-me, #3535): when upgrading a TSX app from v0.5.0 or earlier, replace `github.com/nsgo-dev/nsgo/tsx` with `github.com/nsgo-dev/nsgo-tsx/pkg/tsx`.

  For old `github.com/nsgo-dev/nsgo/tsx/...` imports, keep the suffix under `github.com/nsgo-dev/nsgo-tsx/pkg/`: `compiler`, `bundler`, `tsxtest`, `ui`, `ui/chat`, `ui/richeditor`, `editor`, `diff`, `textview`, `richeditor` and `terminal` all keep their names. The old `github.com/nsgo-dev/nsgo/tsx/pkg` instead becomes `github.com/nsgo-dev/nsgo-tsx/pkg/nsgopkg`; use `nsgopkg` to qualify its names.

  In the app's module, drop the old tool if it is pinned, add the new one and tidy the dependencies:

  ```sh
  go mod edit -droptool=github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx
  go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
  go mod tidy
  ```

  Enable the new plugin in `nsgo.yaml` (replace the old plugin entry if present) and move any `theme`, `tailwind`, `status_bar`, `capabilities` and `limits` settings under it:

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
      theme: theme.json
      tailwind:
        colors: { brand: { 500: "#7c3aed" } }
      status_bar:
        foreground: light
      capabilities:
        host: [greet]
      limits: default
  ```

  Use `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp` instead of the built-in `tsx` template. On the same module path, `#mixed` replaces `tsx-mixed` and `#server-todolist` replaces `server-tsx-todolist`; `#notes` and `#plugin` are also available.

  In the app's module, use `nsgo tsx keygen`, `nsgo tsx certify`, `nsgo tsx publish -cert …`, `nsgo tsx verify`, `nsgo tsx revoke`, `nsgo tsx manifest` and `nsgo tsx verify-manifest` for TSX package and manifest signing. Store publishing still uses `nsgo publish`.
- Make `core.TextSelection.Bounds` the box of the selected lines rather than of the texts the selection touches, on every target but Android (#3249 by @iFwu): an app that wants a whole text's box reads it from the text's `Ref.Bounds`.
- Move `ui.ShellTab.TestID` from each section's container view to its tab or action button in the bar (and the system bar item's identifier) (#3226): move any test ID meant for a section's container view to `ui.ShellTab.SectionTestID`.
- `nsgo dev -limits` is the `limits` setting of nsgo-tsx's plugin (#3155 by @oneo-me): set `limits: default`, or limits such as `limits: nodes=1000,call=500ms`, under the plugin in `nsgo.yaml`, or pass `-plugin tsx.limits=default` for one run.
- A web release's `nsgo.json` lists the realm's scripts, the runtime's first, in `scripts` alone, without `runtime` (#3155 by @oneo-me): a page that loads a release with its own loader reads the runtime from `scripts[0]`.
- `nsgo keygen` prints update keys alone; existing update and TSX signing keys stay valid (#3156 by @oneo-me).
- `project.Config.ParseCapabilities` is gone, as `project` no longer reads capabilities (#3156 by @oneo-me): a tool reading them takes nsgo-tsx's plugin settings from `Config.ParsePlugins`.
- `ui` adapts to the device and the window only where the app asks with `ui.SetAdapt`, so phones and tablets now show the same 28-point controls and centered dialogs as desktops by default (#3349): to keep touch sizes and a phone's sheets, call it at the root,

  ```go
  func Root(cx *core.Scope) core.Node {
  	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto})
  	// ...
  }
  ```

  or `ui.TouchOn` and `ui.CompactOn` to apply a way on every device, and change `ui.AdaptOf(cx)` in a subtree that adapts another way.
- Remove `Presentation` from `ui.Menu`, `ui.ContextMenu`, `ui.Select`, `ui.Combobox` and `ui.DatePicker` (#3349): drop the field, and give the subtree `ui.Adapt{Compact: ui.CompactOn}` where it set `base.PresentSheet`, or `ui.CompactAuto` for sheets in windows narrower than 600 points. `base`'s components keep `Presentation`.
- Remove `ui.Switch.Variant`, `ui.SwitchVariant`, `ui.SwitchDefault` and `ui.SwitchSystem` (#3349): drop `Variant`, and give the subtree `ui.Adapt{System: ui.SystemOn}` where it set `ui.SwitchSystem`, or `ui.SystemAuto` for the system's switch on macOS and iOS alone.
- `core.Scope.CheckForUpdates` takes a `core.UpdateRequest` in place of its background flag (#2983 by @houko): replace `cx.CheckForUpdates(background, done)` with

  ```go
  cx.CheckForUpdates(core.UpdateRequest{Background: background}, done)
  ```
- Change `project.WebConfig.Offline` from `bool` to `project.WebOfflineConfig` so `web.offline` supports both boolean and selective-precache mapping forms in `nsgo.yaml` (#2689): in Go tools reading `project.Config`, replace `cfg.Web.Offline` checks with `cfg.Web.Offline.Enabled` (and set `project.WebOfflineConfig{Enabled: true, PrecacheAll: true}` instead of `true`).

### Highlights

- End-to-end store publishing and signing: `nsgo publish` now plans and resumes full releases across App Store Connect, Google Play, Microsoft Store, Steam and Android channel stores—covering TestFlight, in-app purchases, pricing, privacy and data safety declarations, Game Center and Play Games, reviews, and post-release vitals—paired with automatic Apple signing in `nsgo sign`.
- Go tool plugins (`toolplugin` and `nsgo.yaml`'s `plugins`) let external tools join `nsgo build`, `dev`, `check` and `test`; TSX moves out into its own [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx) module and plugin (see Breaking changes for how to migrate).
- `ui.SetAdapt` opts subtrees into touch sizing, compact sheets and system switches explicitly, anchored desktop overlays now extend past small windows on macOS, Windows and Linux, and new packages add system keyboard extensions (`keyboard`), screen capture (`screencapture`), device attestation (`attest`) and in-process desktop native extensions (`nativeext`).
- Release tree-shaking, lazy startup probes, and post-link WebAssembly splitting (`wasmsplit` with `core.Deferred`) shrink bundles across every target and load large web and mini-program apps in chunks, while per-view memory drops by over 40% and builds and hot reloads run faster.
- Offscreen hardware GPU rendering without a window (`gpu.NewHardwareRenderer`), incremental streaming Markdown in `TextView`, precompiled shaders (`nsgo shader`), inline tokens in `chat.Composer`, and `SwipeActions` on rows.

### Features

- Add `nsgo publish release` to plan (`-plan`, `-json`) and run one idempotent, resumable release across App Store Connect and Google Play with step checkpointing, remote metadata/media diffs, build reuse, and review submission or rollout support (#2641).
- Add `nsgo sign` (with `-target` and `-dry-run`) to register missing Apple bundle IDs and capabilities, select or create App Store distribution and Mac installer certificates, and cache App Store provisioning profiles used by `nsgo build` when `sign.*` is unset (#2626).
- Add tool plugins, Go tools an app's `go.mod` pins and `nsgo.yaml`'s `plugins` enables, which join `nsgo build`, `dev`, `check` and `test` through package `toolplugin`, with `-plugin name.setting=value` on `build` and `dev`, and run a module tool named `nsgo-X` as the extension `nsgo X` (#3155 by @oneo-me).
- `ui.SetAdapt` adapts a subtree three ways, each off, automatic or on with modes of its own: `Touch` (`ui.TouchAuto` on touch screens) grows buttons by their padding and sizes single-line fields, pickers, `ui.NumberInput`, OTP cells and form rows for a finger, which lines a field up with a button beside it; `Compact` (`ui.CompactAuto` in windows narrower than 600 points, following resizes) opens dialogs, menus and pickers as sheets; and `System` (`ui.SystemAuto` on macOS and iOS, `ui.SystemOn` on Android too) shows the platform's own switch. Each playground in the gallery shows the ways its component follows as knobs (#3349, #3236).
- Show menus, popovers, a `Select`'s list, tooltips and every other anchored overlay past the edges of their window on macOS, Windows and Linux, as the system's menus do, so a small window no longer flips, shrinks or scrolls them inside it (#3379 by @oneo-me).
- Add post-link WebAssembly splitting (`cmd/nsgo/internal/wasmsplit`), `nsgo.yaml`'s `wasm` configuration (`split`, `mode`: `shared`/`memregs`/`data`, `max_chunk_bytes`, `externalize_data`, `chunks`), and `core.Deferred` / `core.LoadChunk` so large web, mini program and mini game apps split across boot, data and on-demand lazy chunks while staying synchronous with zero overhead on native targets.
- Render offscreen on the hardware GPU without a window through `gpu.NewHardwareRenderer`, with Metal on macOS and iOS, Direct3D 11 on Windows and OpenGL on Linux, whose `WaitIdle` delivers readbacks on the rendering goroutine and which returns `gpu.ErrUnsupported` where no hardware GPU is, so callers fall back to `gpu.NewSoftwareRenderer` (#3205 by @oneo-me).
- Add `textview.MarkdownStream` (`NewMarkdownStream`, `Update`, `Reset`) and automatic incremental Markdown parsing in `TextView`, including strict fenced code block and pipe table checkpoints, definition-aware incremental edits, and pointer-shared settled blocks.
- Reduced release bundle sizes across macOS, iOS, Windows, Linux, Android, web, and mini programs by stripping DevTools/trace hooks and unused embedded license notices in release builds, removing heavy accidental stdlib/vendor imports (`crypto/sha256`, `crypto/rand`, `go.yaml.in/yaml/v3`, `encoding/xml`, `encoding/json`, `regexp`, `golang.org/x/text/language`), splitting pure-SVG rasterization (`svgdecode`) from pure-Go raster decoders on Apple and Android, wiring on-demand `driver.Service` enablers across all major backends, converting package-level `sync.OnceValue`/`sync.OnceFunc` initializers to zero-init helpers, and tightening Brotli/gzip/Deflate/PNG compression in `cmd/nsgo`.
- Shrink per-view structures across `core`, `internal/layout`, and the macOS, iOS, web and Windows backends, cache identical static `Icon` drawings, and reuse `Each` row state to cut mount memory by over 40% and single-row update allocations by 36x (#3399 by @oneo-me).
- Require Go 1.27.5 (#3546): an app that declares this floor selects it automatically through `GOTOOLCHAIN`; if `GOTOOLCHAIN` names a fixed toolchain, install and select Go 1.27.5 or later. Raise an older `go` line in the app's `go.mod` once with `go get` or `go mod tidy` when updating NSGo.

### Bug fixes

- Dispatch all windowed Linux Pango, Cairo and Fontconfig work onto the GTK main thread (with main-thread wait draining during resize, keydown and shutdown, direct main-thread `PangoFont` reuse, and a package mutex for windowless offscreen rendering) to eliminate random `SIGSEGV` crashes in Cairo's shared FreeType face pool.
- Fix memory retention leaks in `base/richeditor`'s table-map cache, `core`'s `ViewStyle` cache and discarded-node cleanup, `base/textview/highlight`, `base/editor`, `base/terminal`, `nsgotest`, and macOS and web view deletion (#3399 by @oneo-me).
- Stop Android 12+ apps crashing when a container with a backdrop-filtered view redraws while a nested one stays cached (#3195 by @henry-wm).
- Stop a macOS app from crashing when an overlay shown past its window closes, as the window notifications AppKit posts while the panel resigns key or orders out re-entered the close and released the panel twice (by @Moraxyc).
- Sign iOS, tvOS, watchOS and extension bundles with explicit `keychain-access-groups` (`<TEAM>.<bundle id>` by default, matching Xcode automatic signing) instead of copying a provisioning profile's `<TEAM>.*` wildcard, and pin `core.Secrets` on those platforms to an explicit `kSecAttrAccessGroup` with one-time migration from legacy wildcard entries (#2703).
- Let input methods move a rich editor's caret: its hidden input holds the document's textblocks, a line each, and follows the input's selection, so Android keyboards' cursor swipes move it from one paragraph to the next, iOS's space bar trackpad moves it up and down through the editor's lines, and iOS reports a Backspace at the start of a non-empty field. The headless `nsgotest` field types and deletes at its selection (#3487 by @XiaoMengXinX).
- Parent the desktop main window opened by `SetMainView` and additional iPadOS scenes to the `AppRoot` scope so `Key.Provide` values set on the app scope remain visible via `Key.Use`, including after `desktop.OnReopen` (#3450 by @oneo-me).
- Scroll large `base/datatable.DataTable` views 1:1 in content points over a sliding window instead of scaling scroll input past 3 000 000 points, matching ordinary `Scroll` and `List` mouse-wheel, trackpad and touch feel while mapping the scroll bar over the full range via `Scroll.VirtualRange`, and forward wheel scrolling over the table header to the body.

<details>
<summary>More changes</summary>

#### Features

- `core.RequestAgeRange` and `Env.CanRequestAgeRange` for platform age signals without collecting birth dates: Apple's Declared Age Range on iOS 26+ when `nsgo.yaml` sets `ios.declared_age_range: true` (`com.apple.developer.declared-age-range`), Google Play Age Signals on Android through an opt-in reflection hook (`AgeSignals.java`), and `nsgotest.App.AgeRangeAnswer` / `App.AgeRangeRequests` for headless tests (#2680).
- Support `android.channels` in `nsgo.yaml`, `nsgo build -android-channel <name>|all` for per-store v2-stamped Android APKs, `mobile.InstallChannel(cx)` at run time, and `nsgo publish -store appgallery|xiaomi|oppo|vivo|taptap` for publishing channel APKs outside Google Play (#2694).
- Android embedding hosts can opt in to starting and continuing long audio playback while the view is hidden or detached from its window (#3263 by @henry-wm).
- Android apps that set `android.media_playback` keep publishing Now Playing and playing `audio.Player`s in the background, through a media playback foreground service, including the next track an end callback starts (#3301 by @Heyana).
- Publish Now Playing metadata, artwork and `MediaStyle` transport controls on Android through `MediaSession`, and route system media commands back to `Scope.OnMediaCommand` (#3210 by @abenoharukas).
- Play animated PNGs (APNG) in `Image` on Windows and Linux, as Apple platforms and the web already do (by @Aleksanaa).
- Create, list, revoke and check roles for App Store Connect API keys via a cached Apple web session (`nsgo publish apple api-keys create|list|revoke|check`) and verify the configured key's role before uploading with `-check-role` on `nsgo publish ios|macos`, `nsgo publish -store appstore` and `nsgo publish games` (#2637).
- Create an App Store Connect app record from `nsgo.yaml` and `store/listing.yaml` with opt-in, idempotent `nsgo publish apple create` (`-dry-run` and `-access full|limited` supported) using the cached Apple web session (#2625).
- Sync App Store Connect age rating, content rights, non-exempt encryption declarations/documents and custom EULA idempotently from `store/app_store/declarations.yaml` in `nsgo publish -store appstore` (with `-dry-run` diffing and automatic suppression of the `compliance.app_store.age_rating` reminder) (#2619).
- Publish the App Store's App Privacy declaration from `app_privacy_details.json` with opt-in `nsgo publish -app-privacy` (`-dry-run` supported) backed by a shared, cached Apple web session (`nsgo publish apple login|status|logout`) (#2606).
- Manage App Store sandbox testers for purchase testing with `nsgo publish sandbox list|update|clear-history` via the App Store Connect v2 API key and opt-in `nsgo publish sandbox create|delete -web` via a cached Apple web session (#2631).
- `core.PermissionTracking` for App Tracking Transparency (`ATTrackingManager`) on iOS 14+, tvOS 14+ and macOS 11+, deferring prompts until the app is active and requiring `NSUserTrackingUsageDescription` in `apple.info` (#2679)
- Create missing App Groups, iCloud containers and Services IDs (`apple.services_id`) declared in `nsgo.yaml` and assign them to the app's and extensions' Bundle IDs via opt-in `nsgo publish apple ids` (`-dry-run` supported) using the cached Apple Developer Portal web session (#2627).
- Publish App Store territory availability, price schedules, scheduled price changes and pre-orders idempotently from `store/app_store/pricing.yaml` via `nsgo publish -store appstore`, with `-dry-run` price equalization previews and validation rejecting unsupported Google Play app pricing fields (#2624).
- Release manually held App Store versions (`nsgo publish appstore release`) and enable, inspect, pause, resume, complete or disable 7-day phased releases (`nsgo publish appstore phased-release`, `app_store.phased_release` in `listing.yaml`, or `-phased-release`) with state validation before writes (#2620).
- Add `nsgo publish review` (with `-build`, `-dry-run` and `-cancel`) to check App Store Connect readiness, attach the processed build, write `store/review.yaml` review details and `app_store.release_type`, and submit or withdraw an App Store version for review (#2615).
- Report audio interruptions (`audio.OnInterruption`), output route changes (`audio.OnRouteChange`), other apps' audio (`audio.OtherAudioPlaying`, `audio.OnOtherAudioChange`), web's first allowed gesture (`audio.Allowed`, `audio.OnAllowed`), and player pause reasons (`audio.PlayerOptions.OnPause`, `audio.Player.PauseReason`) (#2675).
- Add `audio.Playback.Pause`, `Resume`, and `Paused` for pausing sound playbacks without ending them, and `audio.SetMonoOutput` to mix sounds, players, and pull PCM output down to mono (#2676).
- Open authenticated HTTP audio and seekable reader sources in native players through `audio/stream` (#3268 by @henry-wm).
- Let apps use their own font sizes as the iPhone baseline for Dynamic Type with `nsgo.UseAuthoredFontSizes()`.
- Support registering read-only MCP resources with `automation.RegisterResource` and reading them in tests with `automation.ReadResource`, served by `nsgo mcp` over `resources/list` and `resources/read` (#2722).
- Show a button's keyboard shortcut after its text with `ui.Button.Shortcut`, which stays whole while the text ellipsizes (#3197 by @houko).
- `base/camera`: add `View.FitInsets` and `State.SetInsets` for per-edge chrome insets across `Fit`, `FitBounds`, `Center`, `Reveal` and centered `ZoomIn`/`ZoomOut` (#3594), and expose `State.ZoomLimits`, `State.CanZoomIn` and `State.CanZoomOut` (#3595).
- `core.ImageColorSpace` (`ImageColorSpaceSRGB`, `ImageColorSpaceDisplayP3`, `ImageColorSpaceExtendedLinearSRGB`) on `core.ImageSource` and `Drawing.SetColorSpace`, plus `Env.WideColor()` reporting wide-gamut surface capability across Apple, Windows, Android and the web (with Linux documented as sRGB-only) (#2799)
- Add an inline token model (`Draft`, `Run`, `Token`) to `ui/chat.Composer` (`Tokens`, `OnTokensChange`, `OnSubmit`, `RenderToken`, `Suggestion.Token`, `Trigger.OnAcceptRun`) with atomic inline chips, arrow stepping, whole-token Backspace/Delete, Undo/Redo, label copy, accessible label-with-kind reading, IME composition around chips, and custom-editor hooks on `core.Suggest` (#3009).
- Add `PlaceholderFunc`, `SearchLabelFunc`, `EmptyTextFunc` and `LoadingTextFunc` to `ui.Command` (and `PlaceholderFunc` and `SearchLabelFunc` to `base.Command`) so a command palette's placeholder, search label, empty and loading texts update in place while it shows (#3170).
- Support sRGB ETC2 texture formats (`gpu.FormatETC2RGB8UnormSRGB`, `gpu.FormatETC2RGBA8UnormSRGB`) and per-device compressed texture uploads across `gpu` backends (#2684).
- Support GPU-compressed textures (`core.ImageSource.Compressed`, `core.CompressedImage`, and KTX2 containers in `ImageSource.Data` / `URI`) for `core.Image`, `core.Canvas` (`DrawImage*`, `DrawAtlas`, `DrawVertices`), `core.Shader`, and `gpu.Device.CreateTextureFromImage`, with native GPU uploads on supported backends and cached one-time CPU decode fallback elsewhere (#2684).
- Prepare and mix continuous PCM tracks with gapless transitions, crossfades, and seekable WAV input through `audio/sequence` (#3281 by @henry-wm).
- Add `TestIDFunc` to `core.View`, `core.Text`, and `core.Image` so recycled slots can update test IDs reactively in place (#3344 by @Heyana).
- Add `core.CustomKeyframes` and `core.KeyframeStep` for custom keyframe animation stops across opacity, scale, horizontal and vertical translation, rotation and per-step easing, with reduced-motion handling across all targets (#2873).
- Add `desktop.WatchPointer` and `desktop.CanWatchPointer` to observe global pointer moves, drags, clicks and scrolls with monotonic timestamps across other apps on macOS, Windows and X11, plus `nsgotest.App.PointerEvent` for tests (#2872).
- Add `desktop.Capabilities` and `core.Env.WindowCapabilities` (`WindowCapabilities`) so apps can query from the app scope or a tray scope before opening any window whether new windows and panels can be placed, change level, open transparent, be excluded from capture, skip the taskbar, span workspaces or dock to a display edge (#2906).
- Detect pending or expired Apple Developer agreements before App Store Connect uploads and add `nsgo publish agreements` (`status`, `download`, `accept -confirm`) using a cached Apple web session (#2628).
- Start processes beside the app in `nsgo dev` with `nsgo.yaml`'s `dev.services`, in order once each `ready` address or command answers, restarted when their `watch` files or `dev.services` change and stopped with their process groups when `dev` ends, give the app `dev.env` on every target but mini programs, built into phone and web dev builds with `localhost` URLs reaching this machine, and skip both with `-services=false` (#3206 by @houko).
- Add package `attest` for Apple App Attest / DeviceCheck and Android Play Integrity Standard API, with `apple.app_attest` and `android.play_integrity_project` in `nsgo.yaml`, `nsgotest` fakes, and the stdlib-only `attest/appattest` server verifier (#2681).
- Add `BackdropStyle` and `BackdropStyleFunc` to `ui.Dialog` to override the backdrop on both centered dialogs and sheets (#3058).
- `diff.DiffView`'s `FitContent` sizes a view to its rows, annotations and expanded gaps and leaves scrolling to the scroll view around it, so several diffs stack in one scroll (#3300 by @im-apratap).
- Support per-sprite sRGB+alpha multiply tint colors and full 2×3 affine transforms (including horizontal/vertical mirroring and non-uniform scaling) in `Drawing.DrawAtlas` across Apple, Windows, Linux, Android, Web, mini programs, HarmonyOS and shaded canvases while staying allocation-free on steady-state redraws (#2683).
- Report system accessibility preferences (`Captions`, `MonoAudio`, `DifferentiateWithoutColor`, `DimFlashingLights` and `SwitchControl`) reactively on `core.Env` and pin them in `nsgotest.Environment` (#2677).
- Add `core.Env.HardwareKeyboard()` and `core.Environment.HardwareKeyboard` to report whether a physical keyboard is attached on desktops, iOS/iPadOS/tvOS, Android, the web and `nsgotest` (#3241).
- Add `examples/feed`, an adaptive Material 3 community reader example with compact, medium, and expanded split layouts, destination fade-through, swipable category tabs, layered page-stack transitions, and an adaptive modal sheet (#3448 by @oneo-me).
- `file_types` entries now accept `folders: true` without extensions, registering `public.folder` with `LSHandlerRank: Alternate` in macOS `Info.plist` (so `desktop.AddRecentFile` keeps folders in Open Recent and the Dock menu) and `inode/directory` in Linux desktop entries (#3596).
- Add `core.WrapRegion`, which builds a node in place of each branch, fallback or row a `Show`, `Dynamic`, `Catch`, `Presence`, `PresenceOf`, `Suspense` or `Each` builds (#2975 by @houko).
- Controller mapping layer in package `gamepad` with a built-in SDL GameControllerDB database, `gamepad.AddMappings`, `Pad.Mapped`, browser non-standard layout mapping, Linux evdev database lookup, and Windows Raw HID support including DualShock 4, DualSense and Switch Pro controllers (#2682).
- `gamepad.Pad.Motion` reports a controller's gyroscope in radians per second, read from the Switch Pro Controller's 0x30 reports on Windows and from the Linux `hid-nintendo` IMU node (#3557 by @operaodev).
- Add `gameservices.IdentityProof` (`gameservices.Proof`) for server-verifiable Game Center identity signatures on Apple platforms and Play Games server auth codes on Android (configured via `android.play_games.server_client_id`), together with the stdlib-only `gameservices/verify` server verification package (#2678).
- Run offline Google Play preflight checks before `nsgo publish -target android` uploads an App Bundle and add `nsgo publish preflight [manifest|permissions|signing]` with `-json` output and `compliance.google_play.acknowledged` in `nsgo.yaml` (#2633).
- Report the graphics API a GPU device runs on in `gpu.AdapterInfo.API`, a `gpu.GraphicsAPI` of stable strings (`software`, `metal`, `direct3d11`, `opengl`, `opengles`, `webgpu`, `webgl2`) that every backend sets (#3608 by @houko).
- Support `atomic<u32>`, `atomic<i32>`, `var<workgroup>`, and WGSL `atomic*` built-ins in `gpu.CompileWGSL` compute shaders across WGSL, MSL, HLSL, GLSL/GLES emitters and the headless software GPU (#3389).
- Read back `RGBA16Float` and `RGB10A2Unorm` textures, and `RGBA32Float`, `R32Float` and `RG11B10Float` ones where the device creates them, with `gpu.Device.ReadTexture` on Metal and OpenGL in the software GPU's byte layout, which Direct3D 11 already returned, so HDR frames rendered with `gpu.NewHardwareRenderer` read back as they do on `gpu.NewSoftwareRenderer` (#3606 by @houko).
- Link the hardware GPU backend of `gpu.NewHardwareRenderer` into a program that is not an NSGo app with a blank import of `gpu/headless`, which starts no app runtime, locks no thread to main and leaves `os.Args` alone (#3607 by @houko).
- Add `RenderPass.DrawIndirect` and `RenderPass.DrawIndexedIndirect` across the software renderer and native GPU backends (#3063).
- Add `gpu.Device.CreateTextureFromSource`, `gpu.AlphaMode`, `gpu.TextureDesc.GenerateMipmaps` and `core.ImageError` (`core.ImageNetwork`, `core.ImageDecode`) to decode encoded image sources into 2D GPU textures asynchronously with each platform's decoder, including `createImageBitmap` on the web (#2685).
- Implement per-pass GPU timestamp queries (`RenderPassDesc.TimingLabel` and `Device.CreateTimestampQuery`) on Metal, Direct3D 11, Linux OpenGL 3.3 / ES 3.0, WebGPU, and WebGL 2 when supported by the driver (#3112).
- `ui.IconButton.Shortcut` displays the platform-formatted keyboard shortcut beside the button's tooltip text on desktops (hidden on touch screens), matching `ui.Button.Shortcut` (#3597).
- Add `core.Image.MaxPixels` to cap the longer side an image decodes at on Apple targets, and `core.List.MaxCells` to bound a list's spare recycled cell pool by disposing older cells first (#3291 by @Heyana).
- Let `nsgo init` take NSGo's module templates by name, such as `nsgo init -template server-todolist` (#3199 by @houko).
- Report the current interface orientation on `core.Env.InterfaceOrientation` across iOS, Android and the web, add `core.SensorVector.InOrientation` to rotate device-frame sensor vectors into interface coordinates, and add `nsgotest.InterfaceOrientation` and `App.SetInterfaceOrientation` to pin it in tests (#2696).
- Add `apple.keychain_access_groups` in `nsgo.yaml` to declare explicit Apple keychain access groups validated against signing profiles, including temporary `"*"` entries for migrating secrets from earlier wildcard-signed IPAs (#2703).
- Follow Control and Emacs keys from an iPad's or iPhone's hardware keyboard in `base/richeditor`, which `Input.OnTextCommand` now reports on iOS as on macOS (#3250 by @iFwu).
- Hand vertical drags over an iOS overlay to its `View.ScrollTarget`, with edge bounce and release momentum (#2610).
- Run Kage programs (`core.CompileShader`) in `core.ShaderEffect`, `core.ScreenEffect`, `core.ShaderTransition`, `core.ScreenTransition` and `core.TransitionShader` across all backends, bind auxiliary `Images`/`ImagesFunc` textures (`image1At`–`image3At`) on `core.ShaderEffect` and `core.ScreenEffect`, and report unavailable or incompatible programs through `OnError` (#2686).
- Add `keyboard` package, `nsgo.RunKeyboard`, `nsgo.yaml`'s `keyboard` configuration, `nsgotest.StartKeyboard`, and `nsgo build` packaging for system keyboard extensions and input methods on iOS (`com.apple.keyboard-service`), macOS (`InputMethodKit`) and Linux (`IBus`), with `examples/keyboard`.
- Set `NSGO_LOG` to `debug`, `info`, `warn` or `error` to choose the lowest level NSGo writes; error-level diagnostics now reach Apple's unified log as errors (#3582 by @Laotree).
- Report GDK's active Linux display server (`"x11"`, `"wayland"`, or empty off Linux) in `core.Environment.DisplayServer` and `core.Env.DisplayServer()` (#2870).
- Add `core.List.RowType` and `core.ListRow.Type` to pool spare list cells by row kind for mixed-shape lists without rebuilding native views, and log a one-time diagnostic when reusing list cells rebuilds view subtrees.
- Pre-resolve visual-only `Hover` and `Active` style overrides (`driver.InteractionLook`) and apply them immediately on the macOS main thread on pointer enter/leave and press down/up before the engine commit arrives.
- `core.Scope.OnMemoryPressure` delivers `core.MemoryPressureWarning` and `core.MemoryPressureCritical` events on iOS, tvOS, macOS, Android, HarmonyOS, Windows and Linux, trims NSGo's rebuildable image caches and idle decoded sounds and runs `debug.FreeOSMemory` after handlers return, and can be driven in headless tests with `nsgotest.App.SimulateMemoryPressure` (#2673).
- Forward physical keyboard input (`onKeyDown` / `onKeyUp`) in mini games on desktop WeChat and other hosts that provide them (#3153).
- Report the capsule WeChat and Douyin keep over a mini game's top right corner as `miniprogram.MenuButton` (`Env.MenuButton` in core), so a game can keep its buttons out of it while `Env.SafeArea` stays the system's (#3116 by @houko).
- Lay mini program resources out in subpackages from `nsgo.yaml`'s `miniprogram.subpackages`, declare them in `app.json` (`subPackages` and `preloadRule`), check the 2 MB package limits after layout, and load them before start or lazily on first read (#3102).
- Add package `nativeext`, a versioned in-process desktop native extension C ABI (`nsgo_nativeext_entry_v1`), YAML manifest and integrity verifier, opaque handle tables, engine-goroutine callback scheduler, and `examples/nativeext` on macOS, Windows, and Linux (#3305).
- Let macOS windows with Liquid Glass opt into native inactive title bars and glass (#1921 by @iFwu).
- Add `Scope.WordRange` and `Scope.NextWord`, and use native Apple `CFStringTokenizer` (with UAX #29 fallback elsewhere) plus character-under-pointer hit testing for word selection and word movement across selectable text and `base/richeditor` (#3253 by @iFwu).
- Bind native navigation back labels with `HeaderBackTitleFunc` (#2700 by @J4ck1e2000).
- Give notifications buttons and text replies with `core.Notification.Actions`, heard through `cx.OnNotificationAction` without bringing the app to the front, on macOS, iOS, watchOS, Android, Windows and Linux where the notification server offers them, reported by `Env.CanNotificationActions` and `Env.CanNotificationReply`, and chosen in tests with `nsgotest`'s `App.ChooseNotificationAction` (#3008 by @houko).
- Choose a notification's sound with `core.Notification.Sound`: a sound file in the app's resources on macOS, iOS, watchOS, Android, Linux and MSIX-packaged Windows apps, or a sound the platform names on Windows and Linux, also for notifications scheduled while the app does not run, reported by `Env.CanNotificationSound` and recorded in `nsgotest`'s `App.Notifications` (#3026 by @houko).
- Support `nsgotest.App.ClickTray` on macOS, Windows and Linux targets so target tests can click tray icons natively and screenshot opened panels (#2880).
- Add `nsgotest.DisplayRate` to simulate headless display refresh rates other than 60 Hz and `PreferredFrameRate()` on `nsgotest.App`, `Surface`, and `Overlay` to inspect the `core.FrameRateRange` an app last requested (#2791).
- Add `nsgotest.App.HotKey` to press registered global shortcuts in headless tests, failing when no live registration matches or when the shortcut is taken or unsupported (#2855).
- Add `nsgotest.App.MiniProgramPayments` and `nsgotest.App.MiniProgramPayment` hooks for headless testing of `miniprogram.RequestPayment` (#3289).
- `nsgotest.App.RecentFiles` and `RecentFilesCleared` record `desktop.AddRecentFile` and `desktop.ClearRecentFiles` calls (#3598).
- `nsgotest.App.PickFiles` and `App.PickDirectories` now answer `cx.PickFiles` and `cx.PickDirectories` (recording `FilePicks` / `DirectoryPicks` and cancelling when nil) under `nsgo test -target` on macOS, Windows and Linux without opening a system panel (#3600).
- Add `nsgotest.Surface.Window` returning a snapshot of the `nsgotest.WindowRequest` commands sent by that surface, oldest first, so headless tests can assert panel and secondary-window commands such as `SetWindowFrame`, `Show` and `Hide` (#2876).
- Add `nsgotest.App.Trays` and `nsgotest.App.Tray` returning `nsgotest.Tray` snapshots of live tray icons (`ID`, `Title`, `Tooltip`, `Icon`, `Template`, `HasView`, `Visible`, and view `Surface`), omitting removed icons (#2907).
- `project`, `cmd/nsgo`: add top-level `package` field in `nsgo.yaml` to override `PackageSlug` for installer filenames, Linux package names, and launcher paths (#3566).
- Report `ScreenPosition` on `core.PanEvent` in desktop screen coordinates matching `desktop.Frame` and `desktop.SetWindowFrame`, so a panel can follow a drag from its own `OnPan` handler (#2877).
- Add `PanelOptions.Frame` to show desktop panels at exact screen coordinates without clamping into the visible frame, and `PanelOptions.NoAnimation` to disable show/hide transitions on macOS and Windows (#2839).
- Add optional cross-axis alignment (`core.AlignStart`, `core.AlignCenter`, `core.AlignEnd`) to `Window.ShowAt` and `Window.MoveTo`, and add tracked `Window.Frame()` reporting the real placed frame across macOS, Windows, Linux and `nsgotest` (#2874).
- Add `nsgo.PerformanceMonitor()` `Run` option to show the performance monitor from launch without requiring `--nsgo-fps` (#3684 by @iFwu).
- Validate and upload Google Play's Data safety CSV declaration through `nsgo publish` (`-target android`, `-store play`, or `-data-safety FILE`), skipping unchanged files and silencing the `compliance.google_play.data_safety` store-build reminder once uploaded (#2593).
- Sync declarative Google Play one-time products, purchase options, subscriptions, base plans and offers with regional pricing from `store/products.yaml` in `nsgo publish` (#2630).
- Add `nsgo publish promote` to copy a Google Play release between tracks in one edit without uploading again, with optional `-rollout`, `-listings`, `-replace-staged`, `-dry-run`, and `-changes-not-sent-for-review` (#2621).
- Support Google Play track testers (`google_play.testers` in `store/listing.yaml`), automatic creation of declared custom closed testing tracks, `-dry-run` validation for `-target android`, and Internal App Sharing uploads (`nsgo publish -target android -internal-sharing [-json]`) (#2632).
- Fade `ui` menus, context menus, selects, comboboxes and date pickers out as they close, grow popovers in and fade tooltips, unless the system reduces motion, and ease `ui.Button`'s hover and press (#3414 by @Heyana).
- Give `base.Select`, `base.Combobox` and `base.DatePicker` a popup's `StartingStyle` and `EndingStyle`, as `base.Popover`'s (#3414 by @Heyana).
- Add `nsgo shader` to precompile Kage and WGSL shaders into compact binary IR (`.nsgoir`) loaded via `core.LoadShaderIR`/`core.MustLoadShaderIR` and `gpu.LoadShaderIR`/`gpu.MustLoadShaderIR`, and automatically omit runtime Kage parsing (`nsgo_nokage`) from release builds that do not compile Kage source so web builds do not link `go/parser`, `go/ast` or `go/scanner` (#2919).
- Publish App Clip default experiences (action, per-locale subtitle and 1800×1200 header image) and optional advanced experiences from `store/` listings with `nsgo publish -store appstore`, idempotently and with pre-flight image validation (#2640).
- Sync App Store Connect in-app purchases, subscription groups, subscriptions, pricing, offers, review screenshots, and review submission items from `store/products.yaml` with `nsgo publish` (including `-dry-run` diffs and `-storekit` export) (#2629).
- Add `nsgo publish games` to validate and idempotently sync Game Center and Google Play Games Services achievements, leaderboards and Game Center leaderboard sets from a single `store/games.yaml` file, with `-dry-run` and App Store release staging (#2639).
- Add `-json` machine-readable output (`schema_version: 1`) and documented CI exit codes `0`–`7` to `nsgo publish` store commands for Google Play, App Store Connect and store listings (#2622).
- Validate store listing screenshots, graphics and previews for dimensions, orientation, format, color space, alpha channels, duration, frame rate and file size before uploading, print per-set media plans on `nsgo publish -dry-run`, and incrementally sync App Store Connect and Google Play media by checksum while preserving order (#2638).
- Submit `.msix` and `.msixbundle` packages, optional store listings, package flights (`-flight`), gradual rollouts (`-rollout`) and dry-run diffs (`-dry-run`) to the Microsoft Store through Partner Center with `nsgo publish -store microsoft` (#2693).
- Add `nsgo publish reports` to download decompressed sales, finance, statistics and analytics reports from App Store Connect and Google Play Cloud Storage buckets (#2636).
- List, filter, and reply to App Store Connect and Google Play customer reviews, and delete App Store Connect replies, with `nsgo publish reviews` (#2635).
- Add read-only `nsgo publish status` for App Store Connect and Google Play with `-watch`, `-until`, `-timeout` and `-json` output (#2623).
- Add `nsgo publish -store steam` to generate SteamPipe app and depot VDFs from `steam.app_id` and `steam.depots`, fetch `steamcmd` if missing, upload `-channel steam` desktop depots with `STEAM_USERNAME` and optional `STEAM_CONFIG_VDF`, and set non-default branches live with `-branch` and `-live` (#2691).
- Distribute uploaded iOS and macOS builds in TestFlight from `nsgo publish ios|macos` with beta groups, individual testers, declarative group/tester sync, localized What to Test notes, export compliance answers, Beta App Review submission and `-dry-run` (#2618).
- Add `nsgo publish vitals` to report post-release Google Play crash/ANR rates and error clusters and App Store Connect performance metrics, diagnostic signatures and TestFlight crash/feedback counts, gate CI with exit code 7 against flag or `store.vitals` thresholds, watch releases with optional `-on-breach halt|pause` rollout stopping, and upload native debug symbols (`nativeCode`) with Google Play App Bundle releases (#2634).
- Filter app resources copied into macOS Quick Look preview and thumbnail extensions via `quicklook.resources` and `quicklook_thumbnail.resources` globs (or `resources: []` for none) in `nsgo.yaml` (#3653).
- Add `Ref.ScrollBy`, which moves a `Scroll` or `List` by a delta without stopping a drag or glide in flight, as `ScrollTo` does, and keep a mini game's fling going when content is anchored (#3397 by @oneo-me).
- Let rich editor plugins customize the plain text of a copied or cut selection (by @XiaoMengXinX).
- Add `core.Input.OnTextCommand` and forward macOS Cocoa text-editing commands (including standard Emacs bindings and custom `DefaultKeyBinding.dict` selectors) from `base/richeditor`'s hidden input sink (#3248 by @iFwu).
- `Input.OnCaretDrag` takes a keyboard's caret control, iOS's space bar trackpad, rather than letting the field move its own selection, so an editor that draws its own text moves its caret through its own lines; the headless `nsgotest` drives it with `DragCaret` (#3487 by @XiaoMengXinX).
- Add package `screencapture` to list displays and other apps' windows, stream BGRA frames (`Frames`) and record H.264/HEVC `.mov` or `.mp4` files (`Record`) on macOS 14+ through ScreenCaptureKit and `AVAssetWriter`, with `ErrUnsupported` elsewhere and a headless per-app fake in `nsgotest` (#2831).
- Add the app's own items to the native selection menu of a selectable `core.View` on iOS, iPadOS and macOS with `SelectionActions` or `SelectionActionsFunc`, each a `Name` and a `Label`, and receive the chosen one in `OnSelectionAction`; tests choose them with `nsgotest.App.SelectionAction` (#3251 by @iFwu).
- Report `core.TextSelection.FocusBounds`, the caret where the user's selection ends, to anchor actions beside it (#3249 by @iFwu).
- Add the `server-todolist` module template, a to-do list in Go with a gin, GORM and Postgres server of its own, deployed apart from it, which `nsgo init -template 'github.com/nsgo-dev/nsgo#server-todolist'` writes (#3193 by @houko).
- Document local pure-Go SQLite with GORM (`ncruces/go-sqlite3/gormlite`) in `docs/public/en/files.md`, `skills/nsgo/SKILL.md` and `docs/roadmap.md`, backed by an isolated nested test fixture in `internal/testhost/testdata/sqlite` (#3186).
- Change a submenu's text while it is open with `ui.Submenu.TextFunc` (and `base.Submenu.LabelFunc`), and keep it open when the row holding it renders again with `Key` (#3374 by @houko).
- Add `base.SwipeActions` and `ui.SwipeActions` for leading and trailing row swipe actions with full-swipe destructive commit, VoiceOver/TalkBack custom accessibility actions, context-menu fallback, and `nsgotest.App.SwipeAction` (#2715).
- Add `ui.ShellTab.OnPress`, `ui.ShellTab.Variant` (`ui.ShellTabAccent`), `ui.ShellTab.Label`/`LabelFunc` and `ui.ShellTab.SectionTestID` so a `ui.TabShell` bar can hold action buttons alongside section tabs, and add `mobile.TabBarItem.TestID` for system tab bar item identifiers (#3226).
- Add the `desktop` module template, which `nsgo init -template desktop` writes: a sidebar of items beside a detail pane in `ui.SidebarShell`, which keeps its width and whether it shows, an application menu with shortcuts, and a command that opens an item in a window of its own (#3235 by @houko).
- Add the `fetch` module template, which `nsgo init -template fetch` writes: a search of GitHub's repositories through its public JSON API over `net/http`, with a spinner, the results, a line when none match and the error with a retry, GitHub's rate limit included, and tests that swap the HTTP client's transport for canned answers so they never touch the network (#3234 by @houko).
- Add the `notes` module template, an offline notes app with a list, an editor page and notes the device keeps across restarts, which `nsgo init -template notes` writes (#3232 by @houko).
- Add the `tabs` module template, the shape of a phone app: a tab bar with Home, Saved and Settings, the system's on iOS and Android, each tab keeping its own stack of pages, and the selected tab, saved articles and a setting kept across launches, which `nsgo init -template tabs` writes (#3233 by @houko).
- Export `KeyModes`, `EncodeKey`, `Terminal.EncodeKey` and `Terminal.SendKey` in `base/terminal` to encode and send named keystrokes with explicit or live terminal modes (#3055 by @houko).
- Add `Options.OnOutput`, `Options.OnDir`, `Terminal.Reset`, `Terminal.AltScreen`, `Terminal.VT`, `Terminal.Modes` (and `Modes.KeyModes`), `Ref.ScrollToTop`, `Ref.ScrollToBottom`, `Ref.ScrollLines`, `Ref.ScrollPages` and matching scroll `Action` values to `base/terminal` (#3345 by @houko).
- Expose OSC 133 command marks and scrollback navigation (`Options.OnCommandMark`, `CommandMark`, `Terminal.CommandMarks`, `Terminal.PreviousCommandMark`, `Terminal.NextCommandMark`, and matching `Action` values), link hover highlight control (`View.NoLinkHighlight`), macOS Option-as-Meta encoding (`View.OptionAsMeta`), and explicit mounted-view PTY grid sizing (`View.Cols`, `View.Rows`, `Ref.SetGridSize`) on `base/terminal` and `ui/terminal` (#3310).
- Add `View.OnOpenLink` and `Link` (carrying `URL`, resolved `Path`, and 1-based `Line` and `Column` parsed from trailing `:line[:col]` suffixes) on `base/terminal` and `ui/terminal` to intercept or handle modifier-click link activation before falling back to `Scope.OpenFile` or `Scope.OpenURL` (#2982).
- `base/terminal`: expose `Terminal.Pid()` to read the spawned PTY child process ID (#3559).
- Support case-sensitive, regular-expression, and whole-word search in `base/terminal` via `SearchOptions` and `Terminal.SearchWith` (#3483).
- Add `Terminal.SetCursorBlink` in `base/terminal` to toggle cursor blinking on a running terminal (#3482).
- Add `-v` (and honor forwarded `-- -v` headless) to `nsgo test` to print log output and stdout of passing and skipped tests and benchmarks under their result lines (#2850).
- Name a script's lines in DevTools and traces for any script runtime that registers them with `core.RegisterScriptSite`, follow `nsgo dev`'s server from code with `core.DevFetch`, read `core.ImageScaleValues`, run a test's own work on its goroutine with `nsgotest.App.PostTest` and write a test's trace with `nsgotest.Trace`, so a script runtime, such as nsgo-tsx's, builds on NSGo's public API alone (#3154).
- Add package `updater/updatekey`, the text form of the keys that sign an app's updates, which `nsgo keygen` prints and `updates.key` and `NSGO_UPDATES_KEY` hold (#3156 by @oneo-me).
- Add `project.Config.VersionCode`, a build's number as Android's `versionCode` gives it (#3156 by @oneo-me).
- Say whether release channels apply to this copy with `updater.Capability.Channels`, so an app offers a channel choice only where `SetChannel` takes effect (#3217 by @houko).
- Add release channels to the updater: `updater.SetChannel` and `updater.Status(cx).Channel` opt a user into a stream such as beta, which Sparkle allows through its delegate, Linux and Android honour by skipping other channels' `sparkle:channel` items, and Windows reads from its own `appcast-<target>-<channel>.xml`, and `nsgo build -release-channel` writes them (#2983 by @houko).
- Roll direct releases out in phases with `nsgo build -phased-rollout 24h`, which writes `sparkle:phasedRolloutInterval`, and which Linux and Android now apply to background checks as Sparkle does on macOS (#2983 by @houko).
- Pace automatic update checks with `updates.interval` in `nsgo.yaml`, an hour at least and a day by default, for Sparkle, WinSparkle and `updater.CheckDaily` (#2983 by @houko).
- `core.View.ScrollTarget` hands scrolls that start over an overlapping sibling view to a named `core.Scroll` or `core.List` while keeping presses on the overlay working, supported on macOS, Windows, Linux and Android (#2610).
- Allow void `@fragment` entry points for depth-only alpha-discard pipelines across all shader backends and `GPUSoftwareDevice`, omitting synthetic default color targets on WebGPU when `Targets` is empty and `DepthStencil` is set (#3290).
- Report full-screen availability with `desktop.CanFullScreen` (`document.fullscreenEnabled` on the web) and surface full-screen and orientation lock failures through `desktop.OnFullScreenError` (`ErrFullScreenNotAllowed`, `ErrFullScreenUnsupported`) and `core.Scope.OnOrientationError` (`ErrOrientationNotAllowed`, `ErrOrientationUnsupported`) (#2690).
- Expose logical CPU core count (`core.Env.HardwareConcurrency`) and approximate physical RAM (`core.Env.DeviceMemoryGB`) across native and web targets, and GPU adapter identity (`gpu.DeviceCapabilities.Adapter`, `gpu.Device.Adapter`) across WebGPU, WebGL 2, Metal, Direct3D 11, OpenGL and Android GLES (#2690).
- Add `web.head` in `nsgo.yaml` to insert validated `<script>`, `<meta>` and `<link>` tags at the start of `<head>` before the web loader in release and dev builds (#2689).
- Allow `web.offline` in `nsgo.yaml` to take `precache` globs and `runtime: cache-first` so only core files and matching resources download during service worker install while other verified assets cache on first fetch (#2689).
- Write static page description, canonical URL, Open Graph and Twitter card metadata into web `index.html` from `web.url`, `web.description`, `web.image` and `web.locale` in `nsgo.yaml`, validated by `nsgo check` (#2893).
- Preload the WebAssembly module and loader in web builds, ship client-decoded `.wasm.gzip`/`.wasm.brotli` copies (`web.compress` in `nsgo.yaml`, default `gzip`) for static hosts without `Content-Encoding` negotiation, and expose loader startup marks via `web.LoadTimings()` (#2688).
- Add `core.WebView.DataStore` for named persistent web view profiles and `core.WebView.Proxy` (`core.WebProxy`) for per-store HTTP, HTTPS and SOCKS5 proxies on macOS 14+, iOS 17+, Windows and Linux, together with `Scope.SetWebCookiesIn`, `WebCookieFilter.DataStore`, `Scope.ClearWebsiteDataIn` and `Scope.DeleteWebsiteDataStore` (#2985).
- Add `Ref.Snapshot`, which renders a `WebView`'s page to a PNG, its viewport or with `WebSnapshot.FullPage` its whole document, through the platform's web view rather than the window's pixels, on macOS, iOS, Windows, Linux and Android (viewport only), answering `CodeUnavailable` elsewhere (#2984 by @houko).
- Add `WebView.Subresources`, which lets a web view's pages load only the hosts and schemes a `core.WebSubresources` allows, refusing other scripts, images, `fetch`, WebSockets and frames as they start, on macOS, iOS, Linux, Windows and Android, and for HTML sources on the web, while Windows and Android always load `data:` and `blob:` URLs, which raise no request to refuse there; `nsgotest`'s `WebConfig` reports it (#3027 by @houko).
- Give a web view's page trusted secondary, middle and double clicks, modifier keys with clicks and keys, pointer moves, drags and the wheel through `Ref.SendInput` (`WebClick`'s `Button`, `Clicks` and `Modifiers`, `WebKey`'s `Modifiers`, `WebMove`, `WebDown`, `WebUp` and `WebWheel`) on macOS, Windows and Linux, and modifier keys and drags on iOS, with `Env.CanSendWebInput` saying which input a platform gives and any other logged instead of dropped silently (#2986 by @houko).
- Add `Window.PortalParent` and `desktop.PortalParent` returning `x11:<xid>` on X11 and an xdg-foreign `wayland:<handle>` on Wayland for XDG desktop portal requests (#2869).
- `windows.before_uninstall` in `nsgo.yaml`, the arguments the Windows uninstaller runs the installed app with before it removes anything, such as `[--restore]` (#3714).
- Publish Now Playing metadata, artwork, and media commands through Windows System Media Transport Controls (#3267 by @henry-wm).
- Cache decoded static `CGImage` instances in an LRU memory cache for Apple `ImageView` recycling, honoring `SetImageCacheLimit` and avoiding redundant `ImageIO` decodes and blank flashes on macOS, iOS, tvOS, and watchOS (by @Heyana).
- `gpu/apple`: pool shared staging `MTLBuffer` chunks across frames for `GPUOpWriteBuffer` and `GPUOpWriteTexture` uploads instead of allocating a new `MTLBuffer` per write (#3572).
- Draw macOS and iOS text selection highlights and inline span backgrounds in ordered vector `CAShapeLayer` sublayers below glyphs so dragging a selection no longer re-rasterizes text `contentLayer`s (#3701 by @iFwu).
- Pin macOS and iOS text `contentLayer` backing stores to 8-bit `kCAContentsFormatRGBA8Uint` so sRGB text layers do not promote to 16-bit half-float on wide-gamut displays (#3683 by @iFwu).
- Cache `Drawing.TextMetrics` and `Scope.MeasureText` in a bounded two-generation cache across canvas redraws (cleared on `FontsChanged`) and pool `ApproxLayout` in `ApproxTextEngine` so repeated text measurements allocate nothing (#2849).
- Defer native view creation and pacing for `DisplayNone` subtrees until they first become visible while keeping their Go nodes, reactive graph, refs and deferred scroll/selection state intact (#3540 by @oneo-me).
- Have `nsgo dev` start Postgres and `cmd/server` beside the `server-todolist` app, which calls that server (#3206 by @houko).
- Reuse `Drawing.Vertices` across `Drawing.Reset()` in `DrawVertices` so steady-state mesh recording allocates nothing (#3287).
- Speed up `Each` updates that keep its rows' order, by skipping the relayout of every row, and taking elements out of large parents (#3352 by @oneo-me).
- Commit and lay out with far fewer allocations, and send a text whose content changes alone without walking the tree, several times faster on large views (#3302 by @oneo-me).
- Reload decoded images on Apple targets when an image view shrinks well below its decoded size (#3291 by @Heyana).
- Defer expensive hardware, framework and IPC environment probes (camera discovery, Metal/D3DCompile/OpenGL GPU checks, StoreKit/GameKit/QuickLookUI/UserNotifications/CoreHaptics/iCloud, WinRT Speech/SMTC/XAudio2/DNS-SD, GStreamer/D-Bus portals, IOKit battery and SystemConfiguration device identity) until first read across macOS, iOS, Windows and Linux, and defer Apple `ImageIO`/HDR color spaces, Carbon input-source observation and cached `dlopen` loading to speed up cold startup.
- Write NSGo's module templates at the `nsgo` tool's own version, or `main`'s for a development build, rather than the latest release, also for `github.com/nsgo-dev/nsgo#<name>` without a version (#3199 by @houko).
- Link a service's handling into macOS and iOS apps only when they call it, an Access's checks, a tray icon's menus, canvas shading and restarting only with their calls, and none-channel releases without self-updaters, taking `examples/hello`'s macOS executable from 12.4 to 11.0 MB.
- Keep GTK's client-side frame, with its rounded corners, shadow and edge resizing, around a window whose title bar is hidden on Linux, and draw NSGo's minimize, maximize and close buttons in it as on Windows, honoring `WindowControls.Hidden` and `Style` (#3335 by @oneo-me).
- Clip oversized macOS text `contentLayer` backing stores (> 2048×2048 px or > 4096 px on either side) to a padded viewport slice with 128 pt scroll hysteresis (#3702 by @iFwu).
- Replace reflective `objc.ID.Send` calls on macOS scroll, hit-testing, cursor/tracking, and mount/layout hot paths with pre-bound `apple.Msg*` / `objc_msgSend` trampolines (#3316 by @Heyana).
- Improve release tree-shaking across macOS, iOS, Windows, Linux, Android and web by fixing `cmd/nsgo` feature detection to ignore third-party and framework-internal packages and adding release opt-out tags for unused CSS Grid, code scanning, button busy indicators, embedded host bridges, loopback auth sessions, speech synthesis, WebViews, Liquid Glass and pure-Go image decoders, decoupling `core` overlay/modal/nav/access/SVG hooks and `ui.Button` busy content, installing `imageload.HTTP` lazily instead of in `init()`, adding `AlertEnabler` and `TrayEnabler`, replacing `archive/zip` on Android with a read-only ZIP index, removing `encoding/json`/`net`/`crypto/fips140` from Linux, Windows and Android base paths, and gating `updates` under `nsgo_noupdates`.
- Rasterize concurrent `nsgotest.Render` and `Scope.RenderDrawing` calls on Apple platforms in parallel, with only translucent solid colors, shadows and operators other than source-over taking turns, and composite a gradient under a shadow through a layer of its path's bounds rather than the whole canvas (#3182 by @oneo-me).
- Draw `ui` popup surfaces (`Menu`, `ContextMenu`, `Popover`, `HoverCard`, `Select`, `Combobox`, `DatePicker`, `SuggestList`, `ColorWell`, `ui/chat` popovers, `ui/editor` completions and `ui/terminal` menus) on an opaque `Surface` background so popups rendered outside their window stay solid, and use macOS's behind-window system menu material (`core.BackdropRegular`) in overlay panels on macOS.
- A rich editor's hidden input holds the document's text while it has the focus, so tests that find the editor's text with `text:` scope it to `id:rich-editor-content` (#3487 by @XiaoMengXinX).
- Run the `server-todolist` app's API in its own process on SQLite under `nsgo dev` when no `SERVER_URL` reaches it, as under `nsgo dev -services=false` (#3204 by @houko).
- Let the platform play the plain `SidebarShell`'s slide, laying the content out once per toggle instead of every frame, its title gliding to its place after the toggle (#3254 by @iFwu).
- Shade vertices on every core in software GPU rendering and `nsgotest`, with the same pixels as before, so small frames with many draws render faster (#3387).
- Reuse a persistent raster worker pool, triangle batch, and per-worker shading contexts across draws on the software GPU device, eliminating steady-state per-draw raster allocations and goroutine startups (#3385 by @houko).
- Shade each vertex of an indexed or strip draw once per instance in software GPU rendering and `nsgotest`, reusing it for every triangle that shares it, with the same pixels as before, so 3D meshes render several times faster (#3553).
- Speed up `nsgo` compilation, dev hot reloads and checks by decoupling `cmd/nsgo` from `core`, caching license classification, catalog checks, `go env` and `actool` lookups, unifying `go list` passes, optimizing generated i18n catalogs, and parallelizing universal builds and host checks (by @oneo-me).
- Upgrade `textview.RepairStreaming` to run in linear time with iterative trailing-marker stripping, unfinished task-box holding, half-typed closer completion (`**bold*`, `~~del~`, `` ``b`c` ``, `\[1\`), trailing `[text]` handling, and escaped-pipe table header repair.
- Cache settled 256-line and 16-line span chunks in streaming `TextView` code blocks, keep `CodeBlockActions` mounted across streamed updates (reading the latest code on press), and share cached `[]Highlight` slices in `base/textview/highlight`.
- Render `core.SVG` (`Icon`, `SVGView`, `Drawing.DrawSVG` and `Drawing.DrawSVGIn`) natively through the browser on the web so web builds using SVG icons no longer link `encoding/xml` or the Go SVG parser (#2923).

#### Bug fixes

- Return Android downloads with an error instead of hanging when the runtime pipe disconnects (#3464 by @Laotree).
- Return Android directory operations with an error instead of hanging when the runtime disconnects (#3285 by @henry-wm).
- Keep an Android keyboard's held backspace repeating when a focused editor updates its input value.
- Keep Android IME composition active across single-line `InputField` reconfigures, avoiding repeated `setSingleLine(true)` calls after clearing filters that triggered `setText(getText())` on Android 17 (#3303 by @XiaoMengXinX).
- Forward drags from an overlay to its `View.ScrollTarget` on Android (#2610 by @XiaoMengXinX).
- Android: wake pending secret keystore requests instead of hanging when the runtime pipe closes (#3461 by @Laotree).
- Allow long-press selection in Android text containing links (by @XiaoMengXinX).
- Report an Android test as it ran, not as a failure, when the device's log hands its result line over after the exit mark that ended the stream, as it does for a test that skips on a loaded runner (#3174).
- Copy Android target test screenshots from the app's private cache directory with `adb exec-out run-as` instead of streaming base64 chunks through `logcat`, avoiding dropped chunks on large high-DPI screenshots (#3449).
- Cap animated image decoded frame memory on Apple platforms to 48 MiB, falling back to the first still frame for larger animations (#3458 by @Heyana).
- Report `audio.Player`'s `OnEnd` on macOS and iOS when a seek lands at or reaches the end before the seek completion handler runs (#3298 by @henry-wm).
- Avoid re-binding unchanged Metal bind groups and eliminate per-draw allocations and reflection in Apple GPU render passes (#3646).
- Diff Apple text selection ranges through a dedicated `SelectionSync` tracker instead of clearing and redrawing unchanged views on every batch or drag, fixing backing-array aliasing across `selection.list()` (#3680 by @iFwu).
- Apple canvas: keep existing `UIAccessibilityElement` / `NSAccessibilityElement` instances when a `Canvas` redraws with unchanged `CanvasNode`s (#3319).
- Compute truncated-line span backgrounds, strikethroughs, underlines, and inline attachments on macOS and iOS from visible glyph runs rather than dropped character offsets (#3246 by @iFwu).
- Split `ApproxTextEngine` line height into ascent, descent, and symmetric half-leading so inline attachments extending below the baseline do not inflate single-line height in headless layouts (#3679 by @iFwu).
- Keep audio crossfades at equal power and hold the outgoing gain when the next track stalls (#3396).
- Keep dev automation working when an app checks notification permission at startup (#3304 by @J4ck1e2000).
- Keep shaders linked in release builds when an app uses `chat.EffortPicker`, and degrade `chat.EffortPicker` to a static pill bar without panicking in `nsgo_noshader` builds (#3538, #3539 by @oneo-me).
- Cancel a pan in progress when its window loses the focus on macOS and Linux (#3265 by @abenoharukas).
- Rotate cached pixel frames in place on canvas cache hits on Apple, Windows, Linux, and Web instead of reallocating the cache slice (#2845).
- Update `nsgo` CLI progress spinners in place with single-write synchronized ANSI updates and width clipping to eliminate flicker on Windows and other terminals (#3651).
- Keep the turn read in place as older turns arrive at a transcript's very top or in a scroll view's inset, let a reveal in the same commit decide where a `Scroll` with `AnchorContent` stands, and have `Conversation` ask for older turns again when a page leaves its transcript near the start or still fitting (#2973 by @houko).
- Ease mouse-wheel turns in Linux scroll views over 300 ms, as on Windows, instead of jumping a notch at once; touchpads and reduced motion stay direct (by @Moraxyc).
- Dim desktop `ui.Dialog` backdrops more strongly in dark themes via `ui.FinOf(cx).Scrim()` (#3058).
- Let a `KeyAuto` binding or `MenuAuto` item of a shifted or alt command chord such as `mod+shift+a` fire while a text input has the focus, keeping redo and paste and match style for the input (#3196 by @houko).
- Keep a file picker whose app set no loader out of a load nothing ends, rather than spinning for good (#3183 by @Laotree).
- Give `ui.FormSection` hairlines between the rows a `core.Catch`, `core.Presence`, `core.PresenceOf` or `core.Suspense` renders and none for one that renders nothing, and none for a `core.Each` row that renders nothing (#2975 by @houko).
- Execute `gpu.Encoder` and `gpu.Frame` buffer and texture copies in recorded order relative to render and compute passes across software and native GPU backends (#3286).
- Return per-texel allocation estimates from `gpu.TextureFormat.ByteSize` for depth and stencil formats instead of 0 (#3106).
- Link only the target platform's GPU shader translators in `gpu` app builds (keeping MSL and HLSL out of web builds) while keeping all four translators under `nsgo test` (`nsgocheck`/`nsgotest`) and `nsgo_allshaders` (#2920).
- `gpu`: log deduplicated `SetPipeline` attachment-mismatch refusals as warnings in non-release builds when `ViewProps.OnError` is nil (#3569).
- Keep the buffers and textures a `gpu.View` creates in `OnFrame` and `OnResume` alive when its window gains or loses the focus (#3265 by @abenoharukas).
- Honor `nsgo test -timeout` on headless runs (#3307 by @J4ck1e2000).
- Update held key names and physical positions together on each press or release (#3240 by @J4ck1e2000).
- Make an app `nsgo init` writes from a module template into an existing module build and run with `nsgo dev`, importing its own packages by their path in that module and adding with `go get` the modules it imports that `go.mod` lacks, such as `server-todolist`'s gin and GORM, and vendoring them in a vendored module, without tidying the rest (#3231 by @houko).
- Refuse an `nsgo init` template name no NSGo Game template can have, such as one with an underscore or a leading digit, as no template before downloading anything (#3231 by @houko).
- Require NSGo at the version `nsgo init -template <name>@<version>` names for one of its own templates, rather than the running nsgo's, which may not read the `nsgo.yaml` the template writes, and keep that `nsgo.yaml`'s plugins as tools when the running nsgo lacks some of its fields (#3213 by @houko).
- Keep a vertical scroll view from scrolling sideways, on iOS around a narrow field or wide content, and an input's text from growing the scroll view around it (#3242 by @Heyana).
- Align `Scope.RequestOrientation`'s `OrientationLandscapeLeft` and `OrientationLandscapeRight` on Android and the web with iOS's `UIInterfaceOrientation` convention (#2696).
- Report an engine fault on iOS with its own message instead of crashing the app in the UIKit backend, which looked up the root of the empty batch the engine sends as it stops (#3343).
- Install physical iPhone tests (`nsgo test -target ios`) under a `.nsgotest` bundle identity, uninstall the test build when the run finishes, and show a notice instead of running tests if an iOS test build is launched from the home screen (#2832).
- Keep UIKit input `tintColor` opaque and visible on iOS/iPadOS (including `base/richeditor`'s hidden sink and transparent `SelectionColor` configs) so the hardware-keyboard IME candidate capsule remains readable (#3698 by @iFwu).
- Keep an active iOS/iPadOS scene's window and view tree attached when UIKit discards its restored scene session while the scene is still showing (#3245 by @iFwu).
- Let an iOS pager take a horizontal drag when its zoomable child cannot scroll in that direction (#3169).
- Deliver iOS pan gesture phases from UIKit's target-action and cancel active pans on recognizer reset so competing scroll views or system gestures cannot leave `PanValues` stranded (#3334 by @XiaoMengXinX).
- Update iOS `UITabBarItem` `accessibilityLabel` alongside its title when tab bar items are created or retitled in place (#2712).
- Keep a physical iPhone awake while `nsgo test -target ios` runs its tests, so Auto-Lock no longer locks it and suspends the test host mid-test (#3419).
- Keep the focused terminal's keys working when the app rebinds its shortcuts (#3230 by @J4ck1e2000).
- Keep saved `nsgotest` canvas drawings valid across redraws (#3173 by @J4ck1e2000).
- Deliver existing directories (and local `file://` folder URLs) passed as launch arguments to `desktop.OnOpenFiles` by default so `folders: true` file types work without a custom `nsgo.LaunchFiles` parser (#3690 by @houko).
- `cmd/nsgo`: recognize SPDX `MIT-0` ("MIT No Attribution") license texts during third-party license collection (#3568).
- Report `audio.Player`'s `OnEnd` on Linux when a playing player seeks to or past its end (#3400).
- Fall back from headless OpenGL on Linux hosts that have libepoxy but no libEGL or OpenGL library, such as stock CI images, instead of aborting the process, and keep OpenGL ES where only libGLESv2 is installed (#3659 by @houko).
- Stop a debug build of GTK on Linux from warning that it allocates views without measuring them, once per ancestor each time a view mounts, unmounts or changes focusability (by @Moraxyc).
- Stop a pointer on Linux and Windows from reaching views behind a modal (by @Aleksanaa).
- Tell the side a compositor flipped a popup to on Linux right, which read a popup flipped to the right as on the left (by @Aleksanaa).
- Hide a multiline input's placeholder on Linux while an input method composes text in it (by @Aleksanaa).
- Keep a touchpad or touchscreen glide and a finger's drag going from where they were when rows land above an anchored `Scroll` on Linux and Windows, instead of jumping back, and stop the glide at the content's new edges (#3391).
- Preserve the literal plus key in keyboard shortcuts and their labels (#3275 by @J4ck1e2000).
- Localize named key word labels (`space` on every platform, and `enter`, `escape`, `tab`, `backspace`, `delete`, `home`, `end`, `pageup` and `pagedown` outside Apple's glyph forms) in `core.KeyLabel` and `cx.KeyLabel` through `desktop/locales` (#2933 by @houko).
- Report no long press on iOS and Android for a touch that has moved away from where it landed, such as a drag a touch responder holds inside a view with `OnLongPress` (#3404 by @XiaoMengXinX).
- Animate `Ref.ScrollTo` and `Ref.ScrollToEnd` on a multiline `Input` on macOS when the app asks, as on iOS and the web (#3228 by @Laotree).
- Enforce single-instance handoff and deliver command-line files and links on direct macOS executable launches, honoring `nsgo.InstanceKey` and `nsgo.LaunchFiles` while keeping `nsgo dev` and test hosts independent (#3691 by @houko).
- Report downloads on macOS to an `OnDownloadUpdate` registered as an app starts, which heard none of them (#3331 by @houko).
- Hold macOS `FrameAt` callbacks and keep full display refresh rate while earlier over-budget mount batches wait to drain (#3682 by @iFwu).
- Swell the interactive Liquid Glass of a view that clips its children on macOS under a press one of them takes, as under a press on the view itself, while the child keeps its press (#3252 by @iFwu).
- Stop a macOS view from staying hovered after the pointer leaves it when it stopped hearing hovers while the pointer was over it, such as a button whose selected style has no hover style.
- Handle paste, `PasteBehavior`, and live `Masked` toggles cleanly on masked single-line text inputs on macOS and iOS (#3244 by @iFwu).
- Fall back to Core Animation layer rendering for `Scope.Capture` on macOS when a window or `NoActivate` panel is hidden, placed off screen, or rejected by ScreenCaptureKit, so apps can capture views without activating (#3664 by @houko).
- Release macOS text and canvas backing stores when they scroll out of view and redraw them on return (#3675 by @iFwu).
- Wake the macOS engine via `Dispatch` instead of `DispatchBeforeFrame` when scroll events occur during a tick whose `FrameAt` is held for waiting batches (#3689 by @iFwu).
- Disable implicit `AVPlayerLayer` resize animations and synchronize `Video.Layout` during macOS view placement so video frames stay locked to their container bounds while resizing (@Heyana).
- Deliver hover styles, tooltips, and pointer enter, move and leave events on macOS windows for views drawn outside a zero-sized ancestor frame (#3243 by @iFwu).
- Application menu editing roles with `OnSelect` now register their shortcuts on Windows and Linux (and in `nsgotest` headless), routing presses to the focused input or web view first and falling back to `OnSelect` when none takes the action (#3599).
- Keep a mini game running when the host calls an audio player's listeners from within play or pause, as WeChat DevTools does; resuming a player used to deadlock the Go program (#3184 by @houko).
- Keep the controls on titled iOS navigation pages reachable by VoiceOver (#2700 by @J4ck1e2000).
- Leave a drag on Android to a scroll view under the touch that can still scroll the way it moves, before a pan around it activates, so a horizontal row inside pages swiped with `PanValues` scrolls first. A `NoScroll` scroll view reports that it cannot scroll (#3486 by @XiaoMengXinX).
- Capture real pixels from `ExcludeFromCapture` windows and panels in `nsgotest` target screenshots on macOS and Windows while keeping `Scope.Capture` exclusion and shipped-app capture exclusion intact (#2879).
- `nsgotest`'s `ChoosePopup` and `ClosePopup` act on a context menu shown by a panel or another window beside the main one on macOS, Windows and Linux targets, and one left open is cancelled as its test ends (#3700 by @oneo-me).
- Stop a press on an overlay popup's empty space from reaching the views behind it on Linux and Windows, and focus an `Input` pressed inside a popup on Linux (by @Aleksanaa).
- Stop Windows from waking on every display frame for low-rate animations like an idle terminal's blinking cursor (#3322 by @mengzhuo).
- Preserve an explicit `desktop.SetWindowFrame` (with `Move: true`) applied to a panel before `Show()` instead of re-placing it inside the visible frame (#2839).
- Preserve platform appearance, capabilities and other test overrides when `App.SetVerticalBarEdge` changes the edge on a target (#3134 by @J4ck1e2000).
- Catch app cgo files and the nonfunctional SQLite stub before building for desktop or Android arm64 (#3258 by @J4ck1e2000).
- Focus a rich editor inside a confined view on the first press or long press.
- Keep `base/richeditor`'s hidden input sink alive across continuous voice dictation past 256 bytes and skip re-applying iOS input text attributes and keyboard traits when only `InputConfig.Content` changes (#3247 by @iFwu).
- macOS reports an input's selection after the edit that moves it, and no longer reports the caret where setting the input's text leaves it, so a selection the app sets with the text holds (#3487 by @XiaoMengXinX).
- Preserve later paragraphs, multi-line code blocks and inline formatting when typing in a rich editor on Windows and iOS (#3487 by @XiaoMengXinX).
- Draw the stem of the rich editor's touch selection handles and take a touch a little beyond each one (#3403 by @XiaoMengXinX).
- Keep the rich editor's touch selection when a handle's drag ends as a tap of the content, when a later touch scrolls the page, and when the content moves under a long press held still (#3403 by @XiaoMengXinX).
- Focus the rich editor at the selection a press makes, so a page around it no longer scrolls to the caret it left (#3403 by @XiaoMengXinX).
- Move the rich editor's caret one line at a time across paragraph spacing and soft wraps.
- Stop a `Scroll` with `AnchorContent` from scrolling itself in an endless loop, drifting by a fraction of a point, at a fractional pixel ratio such as 150% scaling (#3332).
- Keep `Scroll.AnchorContent` from anchoring on a view past the end of the viewport, which scrolled a virtual list past its start when its rows replaced the spacer that stood for them (by @Moraxyc).
- Clear a selection area's selection when the app focuses an input, and hide its edit menu before a pointer's secondary click opens the app's context menu, on iOS and iPadOS (#3251 by @iFwu).
- Reduce memory allocations when software-rendered shaders use local structs or arrays (#3386 by @houko).
- Create storage-buffer pipelines on the software GPU with a pipeline cache attached in Linux builds, which link only GLSL 3.30 and ES 3.00 (#3686 by @houko).
- Evaluate WGSL bitwise complement (`~`) correctly in software GPU rendering and `nsgotest` (#3123 by @J4ck1e2000).
- Draw no extra line above a Markdown table's header row in `ui.TextView` (#3685 by @oneo-me).
- Keep a custom inline image in a text view at the size its source declares instead of stretching it to the text attachment's measurement space (#3225 by @iFwu).
- Parse a line holding only an angle-bracket autolink as the autolink rather than a Type 7 HTML block, which dropped it when HTML was allowed and left it unlinked when HTML was refused (#3224 by @iFwu).
- Keep `base/textview` list items and their surrounding blocks mounted in place as Markdown streams new list items (#3676 by @iFwu).
- Keep `base/textview` table rows and cells mounted in place as Markdown streams (#3697 by @iFwu).
- Apply the tray blur guard on macOS and Windows to any `HideOnBlur` panel shown during a tray icon's primary click, so clicking the icon closes a panel opened from `TrayOptions.OnClick` instead of reopening it (#2875).
- Name the Go line behind a trace's signal writes as `dir/file.go:line` in builds with `-trimpath` too, rather than by its module path (#3356 by @houko).
- Take presses in a view's `HitSlop` where it reaches past its parent on iOS, macOS and Android, which looked only inside the parent's children (#3349).
- `ui.NumberInput`: give the root a minimum width that fits its field, scrub handle and steppers so narrow app widths no longer clip the steppers on touch (#3470 by @houko).
- Warn in `nsgo test -target` when a package runs headless because its tests do not link `github.com/nsgo-dev/nsgo`, naming the package and the blank import that links the test host (#2878).
- Emit `<html lang>`, `manifest.webmanifest` `lang`, `theme_color` / `<meta name="theme-color">` from `launch_screen` when `appearance` is unset, and `web.orientation` in web builds (#2844).
- Press Delete, the arrow keys, Home, End, PageUp, PageDown and single characters through `WebKey` on macOS, which dropped them (#2986 by @houko).
- Allow composed WGSL pipeline shaders up to 256 KiB without raising the 64 KiB limit for view shaders and effects (#3308 by @J4ck1e2000).
- Enable windowless canvas shaders (`DrawShader` and `SetShader`) in `nsgotest.Render` on Windows and Linux (#3447).
- Draw canvas ops that shade with a program in `nsgotest.Render` on macOS, which drew them plain or not at all, and draw them in the first `Scope.RenderDrawing` of a program on macOS and iOS rather than leaving them out (#3378 by @houko).
- Windows: aligned windowless RichEdit `Input` first-line baselines with `Text` by applying half-leading under explicit `LineHeight` and compensating per-font `msftedit.dll` top insets without clipping (#3261)
- Launch the installed app from the Windows installer's "Open app" button while the finish dialog still holds the foreground and grant it foreground activation rights, so its window opens in front (#2944).
- Let a running app quit, its `OnQuit` and `Cleanup` functions included, before the Windows setup or uninstaller ends it (#3714).
- Remove the entry `desktop.SetLaunchAtLogin` made when the Windows uninstaller removes the app (#3714).
- Preserve IME and TSF focus when switching directly between multiple mounted `Input` fields on Windows (#3411).
- Keep a Windows window's resize border invisible after maximizing and restoring it with the title bar hidden, instead of showing the backdrop along its left, bottom and right edges (#3371).
- Report text a TSF input method commits into an `Input` on Windows even before Enter submits it, and hide the placeholder behind its inline composition (by @Moraxyc).
- Windows no longer crashes or drops the drag when a scroll bar is pressed while the window already holds the mouse (#3272 by @ayuayue).
- Prevent selecting a dropdown option from also clicking a button underneath it on Windows (by @wuhiyao).
- Show notifications from an unpackaged Windows app on its first launch, by registering its AppUserModelID at startup, and retry creating the toast notifier after a failure instead of giving up for the session (by @Moraxyc).
- Windows now reports UI Automation providers as server-side (`ProviderOptions_ServerSideProvider`) so `Scope.Announce` notifications and other UIA events reach Narrator and other out-of-process UIA clients (#3485 by @oneo-me).
- Scroll about 100 points a mouse-wheel notch on Windows, as browsers do, and follow the lines a notch scrolls in the system's mouse settings (#3383).

</details>
