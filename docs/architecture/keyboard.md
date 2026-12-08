# Keyboard extensions

Package `keyboard` lets an app ship a system-level keyboard extension or input method (IME) written in Go with NSGo views.

## Presentation models

System keyboards differ between mobile and desktop platforms, so `keyboard.Session.Mode` reports one of two modes while exposing the same editing primitives:

- **`keyboard.ModeEmbedded`** (iOS / iPadOS): the system hosts the extension's NSGo view inside the on-screen keyboard area (`UIInputViewController`). Taps on keys and candidate bars drive `Session.InsertText`, `DeleteBackward`, `SetMarkedText`, `UnmarkText`, `AdjustCursor`, `NextInputMode` and `Dismiss`.
- **`keyboard.ModePanel`** (macOS, Linux): the system delivers hardware key events synchronously to `Handler.OnKey` (`true` consumes the key; `false` passes it through to the focused app). The IME updates marked/preedit text, commits candidates, and shows or hides an optional non-activating floating NSGo panel anchored near the caret (`ShowPanel`, `HidePanel`).

## Threading and reactive UI

`Factory(s *Session) Instance` runs synchronously when a system input-method session is created so `Handler` is registered before the first activation or key event. `Handler.OnKey` runs synchronously on the platform thread so the host OS immediately knows whether the key was consumed.

Because `core.Signal` values belong to the engine goroutine, `Handler` callbacks update view state via `Session.Post(fn)`. Calls made before the view mounts are queued and drained in order when `Instance.View` runs; calls made after the view closes are ignored.

## Platform backends

| Target | Host mechanism | Packaging (`nsgo build`) |
| --- | --- | --- |
| **iOS / iPadOS** | `com.apple.keyboard-service` app extension (`UIInputViewController` subclass `NSGoKeyboardController`, purego ObjC runtime) bridging `UITextDocumentProxy` | Compiles `keyboard.main` as a `-buildmode=c-archive` with an injected overlay calling `nsgo.StartKeyboardExtension(main)`, links with `_NSExtensionMain` into `PlugIns/Keyboard.appex`, and signs with `sign.keyboard_profile` |
| **macOS** | `InputMethodKit.framework` (`IMKServer` + `IMKInputController` subclass `NSGoIMKController`, `CGO_ENABLED=0` via purego) with a borderless non-activating `NSPanel` hosting an embedded `macos.View` | Compiles `keyboard.main` into `Contents/Library/Input Methods/<Name>.app` with `LSBackgroundOnly`, `InputMethodConnectionName`, `InputMethodServerControllerClass`, and `ComponentInputModeDict`, ready to install in `~/Library/Input Methods/` |
| **Linux (IBus)** | Pure-Go GDBus client on IBus's private bus (`org.freedesktop.IBus.Factory` and `org.freedesktop.IBus.Engine`) with a borderless non-focusable GTK 4 floating window hosting an embedded `linux.View` | Compiles `keyboard.main` as `<slug>-keyboard` (or reuses the main executable when `keyboard.main: .`), emits `<id>.ibus.xml`, installs `/usr/share/ibus/component/<id>.xml` in `.deb`/`.pkg.tar.gz`, and adds `ibus` to package recommendations |
| **Other targets** | `nsgo.RunKeyboard` returns `keyboard.ErrUnsupported` | Windows TSF requires an in-process COM DLL injected into target processes; Android requires an `InputMethodService` Java component in the Android runtime; HarmonyOS requires an ArkTS `InputMethodExtensionAbility`; Web, tvOS and watchOS have no third-party system keyboard API |

## Testing

`nsgotest.StartKeyboard` drives any `keyboard.Factory` headlessly in Go tests in either `ModePanel` or `ModeEmbedded`, simulating surrounding text, selection, marked text, input traits, caret bounds, hardware key presses, lifecycle callbacks and the mounted NSGo view (`KeyboardHost.App`).
