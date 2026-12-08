---
title: Keyboard extensions
description: Build system-level custom keyboards and input methods (IMEs) for iOS, macOS and Linux.
group: Platform features
order: 75
---

Package `keyboard` lets you write a system-level custom keyboard or input method in Go and render its keyboard layout or candidate bar with NSGo views.

- **iOS / iPadOS**: Custom Keyboard Extension (`PlugIns/Keyboard.appex`, `UIInputViewController`).
- **macOS**: InputMethodKit input method bundle (`Contents/Library/Input Methods/<Name>.app`, installable to `~/Library/Input Methods/`).
- **Linux**: IBus input method engine over D-Bus (`/usr/share/ibus/component/<id>.xml` + GTK 4 floating candidate panel).

Windows, Android, HarmonyOS, Web, tvOS and watchOS return `keyboard.ErrUnsupported`.

## Configuration

Declare the keyboard extension in `nsgo.yaml`:

```yaml
keyboard:
  main: ./cmd/keyboard          # Go main package calling nsgo.RunKeyboard
  id: dev.example.app.keyboard  # optional; defaults to <app id>.keyboard
  name: Example Keyboard        # optional; defaults to <app name>
  language: zh-Hans             # optional BCP 47 tag; defaults to mul
  open_access: false            # iOS RequestsOpenAccess
  ascii_capable: true           # iOS IsASCIICapable (default true)
  layout: us                    # Linux IBus layout (default "default")
  symbol: 拼                     # Linux IBus indicator label
  description: Example IME      # Linux IBus description
```

Signed iOS release builds take the extension's provisioning profile via `sign.keyboard_profile` (or `-keyboard-profile`).

## Writing an input method

Your `keyboard.main` package calls `nsgo.RunKeyboard` with a `keyboard.Factory`. Each system input session receives a `*keyboard.Session` and returns a `keyboard.Instance` containing an optional NSGo `View` and a `Handler`:

```go
func main() {
	if err := nsgo.RunKeyboard(newIME); err != nil {
		log.Fatal(err)
	}
}

func newIME(s *keyboard.Session) keyboard.Instance {
	return keyboard.Instance{
		View: func(cx *core.Scope) core.Node {
			// Render a candidate bar in ModePanel or on-screen keys in ModeEmbedded.
			return myKeyboardView(cx, s)
		},
		Handler: keyboard.Handler{
			OnKey: func(s *keyboard.Session, ev keyboard.KeyEvent) bool {
				// Return true to consume a desktop hardware key, false to pass it through.
				return false
			},
			OnCommitComposition: func(s *keyboard.Session) {
				s.UnmarkText()
			},
		},
	}
}
```

Use `s.Post(fn)` when updating `core.Signal` values from `Handler` callbacks so reactive writes run on the view's engine goroutine.

### Session methods

- Text editing: `InsertText`, `DeleteBackward`, `SetMarkedText`, `UnmarkText`, `AdjustCursor`.
- Context and traits: `Mode`, `Context`, `Traits`, `CursorRect`.
- Presentation and system controls: `SetHeight` (iOS), `ShowPanel` / `HidePanel` (macOS and Linux), `NextInputMode` (iOS), `Dismiss`.

## Testing

Use `nsgotest.StartKeyboard` to test both desktop hardware-key composition and mobile touch-keyboard UI headlessly:

```go
h := nsgotest.StartKeyboard(t, newIME, nsgotest.KeyboardMode(keyboard.ModePanel))
if !h.TypeKey("n") || !h.TypeKey("i") {
	t.Fatal("expected keys to be consumed")
}
h.App().Press("role:button 你")
if h.Text() != "你" {
	t.Fatalf("got %q", h.Text())
}
```

See `examples/keyboard` for a complete cross-platform example.
