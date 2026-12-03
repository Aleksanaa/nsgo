# Mini programs

The `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` and `miniprogram_douyin` targets run a Go app in a mini program, as NSH's community platform `nsh-platform-miniprogram` runs NSH's Rust apps in WeChat's. Read this before changing `internal/platform/miniprogram`, its runtime in `cmd/nsgo/miniprogram` or how the tool builds it.

## Layers

A mini program has two layers: the logic layer runs JavaScript without a DOM, and the render layer, a web view, draws the page's WXML from the data the logic layer sets with `setData`. NSGo runs entirely in the logic layer:

```text
logic layer (miniprogram/common)
  app.wasm.br           The engine and the app, Go for js/wasm, tagged nsgominiprogram
                        and nsgo_noshader, loaded with WXWebAssembly or its likes
  nsgo/wasm_exec.js     Go's own, as a function of the globals it reaches
  nsgo/runtime.js       The bridge (nsgoMP), the offscreen canvas text is measured on,
                        the device, and the events of the page
  nsgo/api.js           The platform's APIs with WeChat's names, options and results
  nsgo/random.js        crypto.getRandomValues: ChaCha20 seeded from the host's secure
                        source before Go starts, or from weak entropy where it has none
  nsgo/tree.js          The views as plain objects; each turn's batches become the
                        fewest setData paths
render layer (miniprogram/wechat, miniprogram/alipay)
  pages/index           The root view, then the modals, and a page container that
                        takes the back gesture while back goes through the app
  components/nsgo-node  A view at its frame, with its style, runs, picture, image or
                        field, and its children: itself again
```

- `mount.go` turns each batch into operations (its comment lists them) and `touch.go` the render layer's touches into presses, pans, pinches and `EventTouch`. Both are plain Go over a `host`, tested on any machine; `miniprogram.go` and `services.go` are the bridge.
- Frames are placed in the parent's padding box, as CSS places absolute children, so a child's frame is sent less its parent's border.
- Text is prepared, measured and laid out in Go (`text.go`): widths and optional font metrics (`measureMetrics`) come from the logic layer's canvas, cached by font and text; lines break greedily after spaces and around CJK characters, spans keep their styles on one baseline, and attachments keep the line's font strut and align off the baseline (`VerticalAlign` and `Descent`) against those metrics. The render layer draws each run with `white-space: pre` where it was placed, so both layers name their fonts rather than `sans-serif`, which they resolve differently. Span backgrounds are separate rounded boxes below the glyph runs, clipped to each line’s visible characters and inset against the font’s ascent-to-descent box. Painting a span does not split its measured runs or change kerning and line breaks.
- App font files (`nsgo.Fonts`) and runtime `Scope.RegisterFont` (`driver.FontRegistrar`) parse faces with `fontfile.Describe`, encode them as `data:` font URIs and register them via `loadFontFace` (with WeChat's `global: true` and `webview`/`native` scopes, and Alipay's adapter in `api.js`), clearing cached widths and metrics and calling `Engine.FontsChanged` once each face loads.
- Tinted encoded images (`Style.TintColor`) keep `<image>` mounted transparently for load/error events and natural dimensions while drawing a sibling CSS `mask-image` / `-webkit-mask-image` layer filled with `TintColor` (base64-encoding embedded bytes and packaged `asset:` files so mini-program WXSS loads them), fitted to the exact rectangle once dimensions arrive. Tinted pixel-buffer images recolor opaque pixels in `pixels.js` on upload.
- Selection areas (`View.Selectable` and standalone `Text` with `SelectableOn`) run `textselect.Selection` in Go on long press and drag, draw highlight rectangles (`hl`) between span backgrounds and glyphs, mount draggable start/end handles (`sh`) with `catchtouchmove`, report `EventSelectionChange` (text, extent and per-text UTF-16 `Ranges`), copy via `setClipboardData` and clear on outside touches.
- Videos (`KindVideo`, `ItemVideo`, `ItemVideoSeek`) render `<video>` in all four platforms' templates (`wxml`/`qml`/`ttml`/`axml`), serialize playback commands (`vc`) to `createVideoContext` via `nsgo/video.js`, track control-vs-app ownership through `videoplay.State`, and wire `<video>` metadata, play, pause, ended, timeupdate, waiting and error events back to Go.
- Canvases are played into one offscreen canvas with `canvas2d`, the web's player, and shown as pictures, which move and scroll as views do. Pixel buffers are uploaded into cached offscreen canvases and drawn from them. Meshes read an image's pixels once and composite the shared rasterizer's output through a second offscreen canvas, which needs `getImageData`, `createImageData` and `putImageData`; a runtime without them draws no meshes.
- A WeChat pixel image mounts one 2D canvas at the picture's fitted rectangle. Its component hands the canvas node to the logic layer, which keeps a typed array and writes each version with `putImageData`. Only the placement goes through `setData`. QQ, Douyin and Alipay still lack the image-view binding. WeChat DevTools 2.01.2510290 read back 120 versions of a 32×32 buffer in an image view and in an offscreen drawing, matching every frame's color.
- Animated values run on the engine's `Animator`, frames timed by the runtime, and go to the render layer as an inline style over the view's. Keyframes and modal presentations run in the render layer through the component's `animate` on WeChat, QQ and Douyin, and through per-segment CSS transitions (`kaStyle`) in `nsgo-node` on Alipay, with no per-frame bridge traffic.
- Styles are the web's CSS, written by `webstyle`.
- The environment reports the device's OS as `Simulated`, as a mini program has none of its native parts: a stack's pages show their `Header`, as no system header stands in for it, `mobile.IsAvailable` is false, and "mod" is Command on iOS and macOS, as `AppleKeyboard` says.

## Platforms

One module and one logic layer serve every platform; `config.js` names the platform, and the tool writes its render layer and project files:

| Platform | API object | WebAssembly | Render layer | Project file | Tool |
| --- | --- | --- | --- | --- | --- |
| WeChat | `wx` | `WXWebAssembly` | `wechat/` | `project.config.json` | DevTools' command line |
| QQ | `qq` | `QQWebAssembly`, then `WebAssembly` | `wechat/` as `.qml`, `.qss`, `qs` and `qq:` | `project.config.json` | its app on macOS |
| Douyin and ByteDance's other apps | `tt` | `TTWebAssembly`, then `WebAssembly` | `wechat/` as `.ttml`, `.ttss`, `sjs` and `tt:` | `project.config.json` | its app on macOS |
| Alipay | `my` | `WebAssembly` | `alipay/` | `mini.project.json` | its app on macOS |

WeChat DevTools is refreshed with `cli close --project <dir>` followed by `cli auto --project <dir>` for every `-run` and `dev` build, as `cli open` neither compiles a project nor loads a rebuild into one already open; checked with DevTools 2.01.2510290. The other tools are opened once a `dev` session.

- Go calls the platform only through `nsgoMP.api`, which `api.js` makes from its object: WeChat's as it is, QQ and Douyin's with `chooseImage` standing in for `chooseMedia` where it is missing, and Alipay's translated call by call (`confirm` and `alert` for `showModal`, `{ key }` storage, `setNavigationBar`). An API a platform lacks stays undefined, and Go answers its request as failed.
- The runtime tries the platform's loaders in order, each with the module's path in the package; a platform that loads none fails to start, with the loaders it tried.
- Go's `crypto/rand` reads `crypto.getRandomValues` synchronously, and the hosts' secure source is asynchronous: `wx.getRandomValues` and `tt.getRandomValues` (`{ length, success({ randomValues }) }`, at most 1048576 bytes; WeChat from base library 2.15.0, Douyin from 2.87.0, the first to take `length` and answer `randomValues`), or `wx.getUserCryptoManager().getRandomValues`, the one WeChat's mini games have. So `random.js` takes a 32-byte seed from the first of these, or from a standard `crypto.getRandomValues` on the host's global, before the subpackage loads, and serves every read from ChaCha20 (RFC 8439) keyed by it: each call keys block 0 to replace the key (fast key erasure) and gives the keystream from block 1, at most 65536 bytes, as the web's. A fresh seed is XORed into the key every minute while the app runs, a failed reseed keeping the key. A host with no secure source, or whose first seed fails, still starts: the runtime warns (`crypto/rand is seeded from weak entropy`), seeds the same generator from `weakEntropy` (`Math.random`'s bytes XORed with `Date.now()`, `performance.now()`'s microseconds where the global has it, and a call count) and mixes fresh weak entropy in every minute. The bridge's `secureRandom` says which, set before Go runs; the backend reports it as `driver.Environment.WeakRandom` and apps read it as `core.Env.HasSecureRandom`, true on every other target. Refusing to start was rejected: it made Alipay and part of Douyin unusable for every app, also the many that never make a secret, while an app that does can check `HasSecureRandom` and make its secrets on its server. Alipay documents no `my.getRandomValues`, and its logic layer was reported to have no `crypto` either, so Alipay mini programs run on weak entropy (its workers have an undocumented `crypto.getRandomValues`). Douyin documents `tt.getRandomValues` as unsupported in its sandbox, so a Douyin mini program runs on weak entropy there, and on a base library before 2.87.0, whose call answers no `randomValues` ([Douyin's page](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/api/device/crypto/tt-get-random-valus)). QQ's source is unverified. Mini games reuse `random.js` (`createGenerator`, `hostSource`, `seed`, `weakEntropy`) and must set the bridge's `secureRandom` from `seed`'s answer as `runtime.js` does; without it Go reports the weak case. Tests check the block against RFC 8439's vectors and `x/crypto/chacha20`, the generator, the host sources, the weak entropy and the runtime's start in both cases with stand-ins, and that `secureRandom` reaches the environment and `Env`.
- Alipay names handlers statically and has no `mut-bind`, enhanced scroll drag events or component `animate`: every view binds every handler and `nsgo-node` keeps an event for the innermost view that takes it, by its time; a capturing view is a branch of its own with `catchTouchMove`; back goes through the app via `<page-container onBeforeLeave="onBack">` and a `Page.events.onBack` fallback (`e.preventDefault()`); keyframes step across their offsets as render-layer CSS transitions (`kaStyle`); soft keyboard height reaches the environment via `Page.events.onKeyboardHeight` (plus `my.onKeyboardHeightChange` when provided and `onFocus`/`onBlur` fallback); and scroll views detect drags along their scroll axis from touch movement and `onScroll` while a finger is down, ignoring taps, disabled scroll views and cross-axis moves. Events reach the page through the `onNsgo` prop each parent hands its children, as Alipay's components trigger no events their pages hear.

## Input

Taps go to the innermost view that takes them (`catchtap`), presses going down and up to the innermost that follows them (`mut-bind`), and touches to every view that follows them: the runtime numbers each touch event, so the views it bubbles through add nothing, and a finger belongs to the view it went down on. A pan that fails on vertical drags leaves them to the scroll views around it; others capture the drags they start (`catchtouchmove`), as a mini program cannot decide on a drag as it moves.

Text fields are WeChat's `input` and `textarea` in their content box, which leave the page in place (`adjust-position`) and report the keyboard's height to the environment instead. A read-only field is an enabled WeChat `input`, so it focuses, selects and copies, whose `bindinput` returns the value Go holds, which WeChat puts back in place of the edit, so Go hears no input; WeChat's `textarea` ignores that return and Alipay's `onInput` has none, and `node` is a prop the Alipay component cannot set, so a read-only `textarea` and Alipay's fields are disabled, as before. The `ro` flag travels apart from `off`. Scroll views are `scroll-view`s in enhanced mode, reporting drags, their offsets and an end 150 ms after the last.

## Services

Alerts are the platform's modal or action sheet, the clipboard holds text, storage is the mini program's under the app's prefix, photos come from `chooseMedia` and files from a chat (`chooseMessageFile`, which Alipay lacks). A link goes on the clipboard, as a mini program opens no browser. Requests the platform has no API for are answered as failed.

`Scope.ReadAsset` reads the package's `resources/` folder, where the build copies the app's resources and where `<image>` already loads `asset:` paths from, through the FileSystemManager's asynchronous `readFile` with no encoding, so the bytes arrive as an `ArrayBuffer` (`assets.go`). It tries `/resources/<path>`, then `resources/<path>`, as the font loader does; a file neither has answers an error that `errors.Is(err, fs.ErrNotExist)` (WeChat's `errno` 1300002 or a host's "no such file" / "not exist" message), which core reports as `ErrAssetNotFound`. Every root is asked whatever the earlier ones answered, since a host that refuses one spelling of a package path may say so with some other failure; when no root has the file and one failed otherwise, the read answers the first such failure with the host's message. A host that throws from `getFileSystemManager` or `readFile` instead of calling `fail` gives an error carrying the thrown message rather than a panic on core's reading goroutine. `api.js` gives Alipay's `readFile` WeChat's shape. The reader takes its roots as a list so a variant can add more, such as the `subpackages/<name>/resources/` folders nsgo-dev/game's packing moves resources into; mini programs keep `resources/` alone, as NSGo has no map from a resource to the subpackage holding it and a mini program's subpackage files are not readable before its pages load. Reading in WeChat DevTools is unverified; stand-in managers cover the reader.

`Scope.SignInMiniProgram` requests a short-lived host login code: `wx.login`, `qq.login`, `tt.login`, or Alipay's `my.getAuthCode` with `auth_base`. It has its own `AccessMiniProgramSignIn` gate and environment capability, false on other backends. The runtime's `signin.js` normalizes the reply and answers once; the Wasm bridge reports a typed credential through `EventMiniProgramSignIn`. The app exchanges the code on its own server, which holds the platform app secret. No client-side identity or token is inferred from the code.

NSGo keeps this separate from `AuthSession`: these hosts neither open its authorization URL nor return an OAuth callback, so silently reusing that API would discard the app's URL/PKCE/state contract. Douyin's anonymous device code is never a signed-in user code. Its login is silent unless the app explicitly sets `MiniProgramSignInOptions.Prompt`; an unsigned host answers `MiniProgramSignInNotSignedIn`, and documented host-login cancellation code 113001 answers cancelled. Other failures return stable errors without credential-bearing host payloads. See [Douyin login](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/api/open-interface/log-in/tt-login) and [Alipay authorization codes](https://pds.alipay.com/docs/miniprogram/mpdev/API_OpenAPI_getAuthCode).

`nsgoMP.updates` retains the platform update manager's cold-start check, readiness and failure events before the Go module starts. `updater.Check` answers from that snapshot or waits for its terminal event; confirming a prepared update requests restart and calls the manager's `applyUpdate`. The runtime exposes no made-up version label. Managers missing the required methods answer unavailable. Published WeChat/QQ/Alipay/Douyin upgrades remain unverified; the runtime and Go bridge are covered by stand-ins.

`PermissionStatus`, `RequestPermission` and `OpenPermissionSettings` map `PermissionMicrophone`, `PermissionCamera` and `PermissionBluetooth` to WeChat's, QQ's and Douyin's `scope.record`, `scope.camera` and `scope.bluetooth` through `getSetting`, `authorize` and `openSetting` (`permissions.go`, `permissions_js.go`), and normalize Alipay's `my.getSetting` and `my.openSetting` keys (`audioRecord`, `camera`, `bluetooth`) in `api.js`. Because Alipay has no proactive `my.authorize` prompt, `RequestPermission` there reports the current setting from `my.getSetting` unless a host supplies `my.authorize`. Other permissions answer `PermissionUnavailable` and open no settings. The Go bridge and all four platform adapters are covered by stand-in tests; live verification in the four vendor developer tools remains pending.

Core `wx.*`, QQ (`qq.*`), consumer Alipay (`my.*`) and Douyin (`tt.*`) provide no built-in client-side text-to-speech API (`my.ix.speech` exists only on Alipay IoT POS hardware containers, not smartphone mini programs), so `Env.CanSpeak` stays false by default across all four platforms. On WeChat, an app that enables WeChat's official **WechatSI** plugin (`wx069ba97219f66d99`) in the WeChat MP console and sets `miniprogram.wechat_speech_plugin` (for example `"0.3.5"`) in `nsgo.yaml` declares `plugins.WechatSI` in `app.json` and activates `nsgo/speak.js`: `Env.CanSpeak` is true only when `requirePlugin("WechatSI").textToSpeech` and `wx.createInnerAudioContext` are both available at runtime. `speak.js` exposes `WechatSI:zh_CN` (`zh-CN`) and `WechatSI:en_US` (`en-US`), synthesizes text through `plugin.textToSpeech`, plays the returned temporary file through `InnerAudioContext` with `playbackRate` clamped to 0.5–2× (pitch is not supported), stops and destroys the audio context on `SpeakStop`, replacement or runtime teardown, and maps plugin errors (`-20001` to `language-unavailable`, length-limit `-20002` to `text-too-long`, other failures to `synthesis-failed`). Unconfigured WeChat apps never call `requirePlugin`. Live WeChat DevTools and phone playback with an approved `WechatSI` plugin remain unverified; the runtime and Go bridge are covered by stand-ins.
## The package

`WXWebAssembly` and its likes load only files of the code package, `.wasm.br` among them, and every platform holds each package to 2 MB, so the module goes in a subpackage of its own, which the page loads before it, and its size decides which apps fit:

- `nsgo_noshader` leaves the shader compilers out of `core` (`shader_nocompile.go`), as the render layer draws no shader: `CompileShader` and `CompileWGSL` return `CodeUnavailable` wrapping `errors.ErrUnsupported`, default crossfade transitions degrade cleanly without panicking, and `ItemShader` reports `errors.ErrUnsupported` through `Shader.OnError` while `ItemShaderTransition`, `ItemShaderInput` and `ItemGPU` are no-ops.
- Web views (`<web-view>` fills a page of its own) and custom native components are unavailable: `Env.HasWebView` is false, `ItemWeb` and `Ref.Load` report `*core.WebError` wrapping `errors.ErrUnsupported`, `Ref.Evaluate` answers with `errors.ErrUnsupported`, `ItemWebCookies` answers `NoWebCookieStore` (`CodeUnavailable` wrapping `errors.ErrUnsupported`), and `ItemNative` reports `CodeUnavailable` wrapping `errors.ErrUnsupported` through `Native.OnError`; other web and native commands are no-ops.
- The module is built with `GOEXPERIMENT=nojsonv2`, encoding/json's smaller first implementation, as every app's is where it can be ([packages](tool.md#packages)), and again without inlining when it is still too large.
- TSX does not run: a mini program evaluates no code it did not ship, which the page's engine needs, and moejs does not fit. The tool refuses apps that link `tsx` (wrapping `errors.ErrUnsupported`), and `tsx` entry points built under `nsgominiprogram` fail with `tsx.ErrUnsupported`.
- Under `nsgo dev` (without `-release`), the module builds with `nsgodev`, stripped with `-s -w` without `-trimpath` so DevTools keep local source links while staying within the 2 MB cap. `internal/devtools/fetch_miniprogram.go` talks to the dev server through `nsgoMP.api.request` (chunked streaming for SSE events, normalized for Alipay in `api.js`), avoiding `net/http`, `runtime/pprof` and `runtime/trace`, so `-devtools`, `-highlight`, `-layout` and `-trace` reach mini programs while release builds link none of the dev client.
- `nsgo dev -automation` adds `nsgoautomation`: the agent takes the tools' requests from the same DevTools stream and posts its answers as the dev client posts, so it needs no transport of its own. `automation.go` registers the page as live surface 0 (`testsurface.go`). The logic layer cannot make the render layer's events, so presses, long presses, drags, scrolls, field focus and typing (`Enter`, `Backspace`, `mod+a`, `Escape` as Back), Back and alert answers go through the mounter's own handlers, sending the `fo`, `iv`, `sel` and `so` ops that keep the render layer in step; a press lands on the view the render layer's hit test finds, or the nearest ancestor that takes it. Screenshots draw the mounted views onto an offscreen 2D canvas (`toDataURL`), or in Go where there is none. The surface's mutex keeps the agent's goroutine and the render layer's callbacks apart. A module the agent takes past the 2 MB package limit is a warning rather than an error, as the developer tool's simulator may still load it; builds without `-automation` keep the limit.

Measured on 2026-11-27 with Go 1.27, release stripping (`-s -w -trimpath`), `nsgominiprogram,nsgo_noshader`, `GOEXPERIMENT=nojsonv2` and Brotli quality 11 (2 MiB limit = `2,097,152` bytes):

| App | Compressed bytes (with inlining) | Margin vs 2 MiB |
| --- | ---: | ---: |
| `testdata/minimal` (one text) | 1,918,724 | -178,428 |
| `testdata/uicommon` (`ui` `Badge`, `Avatar`, `Input`, `Button`, `Switch`, `Checkbox`) | 2,053,871 | -43,281 |
| `examples/hello` (`ui.Input`, `ui.Button`, bilingual `i18n` catalog) | 2,056,991 (`2,063,158` via `nsgo build -target miniprogram_wechat`) | -33,994 |
| `examples/gallery-miniprogram` (via `nsgo build -target miniprogram_wechat`) | 1,968,775 (non-inlined fallback; 2,198,151 with inlining) | -128,377 |

`examples/hello` and apps of `ui`'s common controls fit under 2 MB with inlining kept on because `core` parses YAML themes without `go.yaml.in/yaml/v3` or `regexp`, `internal/backend` excludes `internal/platform/updates` (and `crypto/ed25519`) on mini programs, `base/textview` parses Markdown without `goldmark`, `ui.Spinner` and `ui.Checkbox` draw on `core.Canvas` without `encoding/xml` or `ParseSVG`, `i18n` and `internal/cldr` run without `golang.org/x/text` and inflate `packedLocales` lazily, `internal/driver` hashes without `crypto/sha256`'s FIPS140 cascade and resolves MIME types without `mime` on `js/wasm`, and unused `core` elements (`List`, `Screen`, `Modal`) stay unlinked. NSH's full gallery in Go still exceeds the 2 MB cap.

## Mini games

The `minigame_wechat` and `minigame_douyin` targets ([#2671](https://github.com/nsgo-dev/nsgo/issues/2671)) run the same package, `internal/platform/miniprogram`, built with `nsgominigame` beside `nsgominiprogram` and `nsgo_noshader`: `run.go` (the mini program's `Run`) is left out and `minigame.go` builds the surface instead, so `internal/backend` calls `miniprogram.Run` either way. A mini game has no render layer and no DOM, only canvases, and the first canvas it creates is the screen.

### The container

```text
game.js                 Requires nsgo/minigame.js and starts it
game.json               deviceOrientation, subpackages (nsgo-app first), networkTimeout,
                        and iOSHighPerformance on WeChat when nsgo.yaml opts in
project.config.json     compileType "game"; the AppID kept as a mini program's is
nsgo/minigame.js        The host (gameHost), the bridge, the start order, the host's events
nsgo/polyfills.js       install(g, host): where web APIs Go's packages reach go
nsgo/runtime.js …       The mini programs' runtime.js, api.js, random.js, signin.js,
                        updates.js, pixels.js, tree.js and speak.js, as they are
nsgo/wasm_exec.js       Go's own, as a mini program's
nsgo/config.js          { platform, wasm: "nsgo-app/app.wasm.br", subpackage, env }
nsgo-app/app.wasm.br    The module, Brotli-compressed, and a game.js stub the subpackage runs
resources/              The app's resources
subpackages/<name>/     Subpackages nsgo-dev/game's asset delivery adds after the build
```

`build` measures the packages as the platforms count them: the main package is the tree less `nsgo-app/` and each `subpackages/<name>/`. WeChat holds the main package to 4 MB and the game to 30 MB, with no limit on an ordinary subpackage (an independent one is 4 MB); Douyin holds the main package to 4 MB, each subpackage to 20 MB and the game to 20 MB. A module that does not fit is built again with `-gcflags=all=-l` before `build` names the package past its limit. The main package is checked when `nsgo build` writes it, before nsgo-dev/game's packing moves resources into subpackages, so a game whose resources pass 4 MB fails there until that packing runs inside the build.

### The bridge

`nsgoMP` keeps the mini program's members Go calls (`api`, `device`, `measure`, `measureMetrics`, `ready`, `tick`, `updates`, `canSignIn` and `signIn`, `pixelCanvas`) with `submit` doing nothing and `pixelImages` and `canSpeak` false, and adds:

| Member | What it is |
| --- | --- |
| `screen` | The screen canvas, sized to the window in pixels and again on `onWindowResize` |
| `resourceRoots` | Where `asset:` paths are read: `/resources/`, `resources/`, then each declared subpackage's `resources/` |
| `assetPath(path)` | The package path an image loads `asset:path` from: the first subpackage that has it, else `resources/` |
| `createImage()` | The game's `wx.createImage` or `tt.createImage` |
| `showKeyboard(o)`, `updateKeyboard(o)`, `hideKeyboard()` | The platform's keyboard |

`nsgoMP.api` is the platform object with `createOffscreenCanvas` made from `createCanvas` where it is missing, and each offscreen canvas given `createImage`, so the mini program's text measuring, image cache and canvas player run unchanged. The runtime hands Go these events besides the mini program's (`device`, `lifecycle`): `frame` from `requestAnimationFrame` after `tick`; `gtouch` with a phase (0 start, 1 move, 2 end, 3 cancel), the changed fingers and every finger on the screen, each `[identifier, x, y]` in points; `kbinput`, `kbconfirm` and `kbcomplete` with the keyboard's text.

It starts in this order: `random.js` seeds `crypto.getRandomValues`, `loadSubpackage("nsgo-app")`, every other subpackage `game.json` declares, `WXWebAssembly` (WeChat) or `TTWebAssembly` then `WebAssembly` (Douyin) instantiates the module, `polyfills.install(g, host)`, and Go runs. Loading every declared subpackage before Go starts keeps `ReadAsset` synchronous with the package; loading a subpackage only when an asset in it is first read is a goal, not done.

### Painting and input

- `screen.go` paints the mounted views and the modals over them, as the render layer's CSS would: translation, transform, keyframes and modal entrances, opacity, blend mode, outer and inset shadows, background, gradients, borders (dashed when uniform), outlines, the clip of clipping and scroll views, scroll offsets, text runs with their span backgrounds, shadows, letter spacing and decorations, fields' values and placeholders, canvases and images. It draws through `screenContext` and `screenContent`, so tests record it; `screen_js.go` puts it on a 2D context. The automation's screenshots (`automation.go`) paint with it too.
- Canvas views are played onto the screen by `canvas2d.Player` once core asks for canvases (`EnableCanvas`), clipped to their content box, with the player's origin set from the context's transform, so a game without one leaves `canvas2d` out.
- Images draw from the surface's image cache, loaded through the game's images; the first time one draws, it reports its size, and one that fails reports its error.
- `gestures.go` (`screenInput`) recognizes from `gtouch`: presses going down and up, a tap within 10 points, a long press after 500 ms, and a tap on a field, which focuses it. A drag past 10 points in a scroll view's axis moves it, rubber-banded past its edges unless it does not bounce, then flings with a decay of 0.998 per millisecond, snaps to pages, or springs back in 300 ms. `ItemScrollTo` and `ItemScrollBy` go through it too (`mounter.scrollTo`), animated or at once. The mounter's `touch` still makes pans, pinches and `EventTouch`.
- The screen is painted on the frame after anything changes, and again while keyframes, modal entrances, scrolls, long presses or images still loading need it.

### Audio

`minigame_audio.go` takes `ItemAudio` (`game.audio`) before the mini program's services. Go calls the host's audio APIs through `nsgoMP.api` and installs no `AudioContext` on `g`: the web backend's audio needs the DOM and cannot be linked into a mini game, and the host's objects already have the Web Audio node API, so a polyfill would only turn `decodeAudioData`'s callbacks into a Promise.

- Sounds decode once on one `WebAudioContext` per engine, made with the first load, and play from `AudioBufferSourceNode`s through a gain at the voice's volume and `playbackRate`, through a `StereoPannerNode` where the host has one and centered where it does not, within core's limits on bytes, decoded size, duration and voices. Their bytes come from the request's `Data`, `ReadAsset`'s roots for `asset:` paths, `data:` URLs, files under the user data path (`wxfile://`, `ttfile://`, `file:`), or the host's `request` with `responseType: "arraybuffer"` for http(s), where a domain not on the game's allow-list fails with the host's `errMsg`.
- Players stream through `InnerAudioContext` (`minigame_audio_player.go`): `src` is the bridge's `assetPath` for `asset:` paths, so subpackages' resources play too, a file written under `USER_DATA_PATH` for `Data` and `data:` URLs (removed as the player closes), and URLs and user files as they are. Its `volume`, `playbackRate` and `loop` follow the player, a loop with a `LoopStart` seeks back at `onEnded`, and a Go timer reads `currentTime` every `ProgressInterval`. `onCanplay`, `onWaiting`, `onPlay`, `onPause`, `onStop`, `onEnded` and `onError` (10002 network, 10003 file, 10004 format) map to `driver.AudioEvent`s; a session other than the default sets `setInnerAudioOption` (`obeyMuteSwitch: false`, `mixWithOther` for `MixWithOthers`).
- `audio.Output` is `minigame_audio_output.go`, the web's scheduled-buffer fallback over `internal/platform/webpcm` (`audio.md`).
- Audio starts activated. On `lifecycle` hidden the sounds' context is suspended, playing players pause and outputs stop pumping, with no pause reported; showing again resumes them.
- `minigame.js`'s `device()` reports `audio` (`createInnerAudioContext`) and `webAudio` (`createWebAudioContext`), which set `Env.Audio`, and `AudioSchedule` and `AudioPlaybackControls` with both; a mini program's reports neither.

### Seams

What mini games do not do yet each has one place to go:

- Web APIs (`fetch`, `Headers`, `AbortController`, `WebSocket`) go in `nsgo/polyfills.js`'s `install(g, host)`, members of `g` built from `host.api`; it installs none.
- The keyboard is `minigame_keyboard.go`: `tapField` and `focusChanged` (`mounter.focusChanged`) open it with the field's value, multiline, return key and length, and `keyboard` turns its events into `edited`, `EventSubmitEditing` and a blur. The field draws its value but no caret or selection.
- Fonts would add a `loadFont` member to the bridge from `minigame.js` and register faces through it in place of the mini program's `registerFonts`.
