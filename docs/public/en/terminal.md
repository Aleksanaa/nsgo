---
title: Terminal
description: Run a program or show a remote session in a terminal grid.
group: Core concepts
order: 93
---

`base/terminal` provides a session (`Terminal`) and its unstyled `View`; `ui/terminal` wraps `View` in `ui`'s look for the default context menu and touch key bar. Desktops run local programs; iOS, tvOS, Android arm64 (Android 10 / API 29 and later) and browsers use `Options.Conn`, an `io.ReadWriteCloser` connected to a remote program (Android x86_64 is not supported). The app owns the session and closes it when finished.

```go
t, err := terminal.New(terminal.Options{CursorBlink: true})
if err != nil {
	return core.Text{Content: err.Error()}
}
cx.Cleanup(func() { t.Close() })
return terminal.View{
	Terminal: t, AutoFocus: true,
	MinimumContrast: 4.5, PaddingColor: terminal.PaddingExtend,
	Style: core.Style{FlexGrow: 1},
}
```

`Options.Cursor` chooses the default block, bar or underline. `CursorBlink` enables its default blinking; zero remains steady. Programs override shape and blinking through DECSCUSR or DEC mode 12. An unfocused cursor is hollow and steady; composition and reduced motion also keep it steady. The platform's animation clock drives blinking without engine redraws of the terminal text.

`View.Font`, `Theme` and `DarkTheme` set the font and palette. The grid draws Unicode box-drawing and block characters and Powerline separators U+E0B0–U+E0B7 itself, aligning adjoining cells to device pixels. Other text uses platform fonts and their fallbacks.

`MinimumContrast` raises ordinary text's contrast against its actual cell background, including inverse colors, faint text and selection. Values 1–21 use WCAG's contrast ratio; zero preserves colors. Graphics and emoji keep their colors. With `Transparent`, contrast still uses the terminal's configured background.

`Padding` leaves room outside the grid, in points. `PaddingColor` chooses its background:

| Value | Behavior |
| --- | --- |
| `PaddingBackground` | Terminal background, including OSC 11 changes |
| `PaddingExtend` | Nearest cell background; on the primary screen, suppress top/bottom extension beside prompt rows, Powerline rows or rows containing a default-background cell |
| `PaddingExtendAlways` | Extend every edge without those exceptions |

## In a browser

The app embeds the pinned libghostty-vt WebAssembly module and runs the same terminal view and input path. Building the app needs no Zig, native library installation or runtime download.

Adapt the browser's WebSocket to `io.ReadWriteCloser`: send binary bytes and join or split incoming messages as a stream. The app and its server own authentication, reconnecting and any resize/control messages; NSGo consumes terminal bytes. The [browser acceptance fixture](https://github.com/nsgo-dev/nsgo/blob/main/internal/testhost/testdata/terminalweb/socket_js_test.go) shows a complete byte-stream adapter with close handling.

## Actions and zoom

`View.Keybinds` overrides defaults with `Keybind{Key, Action, Amount}`. Keys use the same names as `Scope.OnKey`, such as `mod+=` or `ctrl+shift+c`. Later entries win. Bindings run while this terminal's input has the focus and no input method is composing.

The actions are `CopyToClipboard`, `PasteFromClipboard`, `SelectAll`, `ClearScreen`, `IncreaseFontSize`, `DecreaseFontSize`, `ResetFontSize`, `SetFontSize` and `Ignore`. Window and tab actions belong in the app's keymap. `Ignore` consumes a key without sending it to the program.

By default, `mod+=` and `mod+shift+=` increase the font by one point, `mod+-` decreases it, and `mod+0` resets to `View.Font.Size` (13 when unset). `Amount` sets the step for increase/decrease, one when zero, or the size for `SetFontSize`. Sizes clamp to 1–255 points; nonfinite requests are ignored. Zoom keeps the session and outer view, updates the grid's rows and columns, and resizes the program.

```go
ref := &terminal.Ref{}
view := terminal.View{
	Terminal: session, Ref: ref,
	Keybinds: []terminal.Keybind{
		{Key: "ctrl+shift+k", Action: terminal.ClearScreen},
		{Key: "mod+=", Action: terminal.IncreaseFontSize, Amount: 2},
	},
}
```

`Ref.FontSize()` is tracked for controls that display it; `Ref.SetFontSize(size)` and `Ref.Perform(action, amount)` run on the app's engine, as event handlers do. `Perform` reports whether an action is available. An unmounted ref returns zero size and refuses actions.

## Context menu

A secondary click opens an unstyled `base.ContextMenu` on `base/terminal.View` with localized Copy, Paste, Select All and Clear items. `ui/terminal.View` styles both that menu and the touch key bar in `ui`'s theme colors, with the app's styles and style functions merged on top; the app's classes apply under that look. Copy requires a selection. Clear removes content above the prompt and is disabled on the alternate screen. Touch screens use the context menu's long-press presentation. Style the surface with `MenuClass`/`MenuStyle`/`MenuStyleFunc`, the items with `MenuItemClass`/`MenuItemStyle`/`MenuItemStyleFunc`, and an optional leading node per item, such as an icon, with `MenuItemLeading`.

Set `RightClickAction` to `RightClickPaste`, `RightClickCopy`, `RightClickCopyOrPaste` (copy a selection, otherwise paste), or `RightClickIgnore`. Ignore leaves the event for an enclosing app menu; use it when supplying a styled `ui.ContextMenu` that calls the ref's actions.

## Mouse reports

Programs that enable mouse tracking receive the requested presses, releases, drags and hover, encoded by libghostty-vt in their selected protocol. Shift bypasses click and drag capture for selection. `View.MouseReporting` is an optional reactive `func() bool`, true when nil; return false to keep mouse selection and native scrollback scrolling even while a program asks for capture. A program's right click takes priority over an enclosing context menu while reporting is enabled.

On the alternate screen, with alternate scroll mode enabled and no mouse tracking requested, vertical wheel input becomes cursor keys, following normal or application cursor-key mode. `MouseScrollMultiplier{Precision: 1, Discrete: 3}` sets the default report counts for touchpads and wheels; zero uses those defaults, and positive values are clamped to 0.01–10,000. Fractional input accumulates until a complete step is available. The normal scrollback keeps the platform's native scrolling and inertia.

