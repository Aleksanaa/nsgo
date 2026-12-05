---
title: Terminal
description: Run a program or show a remote session in a terminal.
group: Core concepts
order: 35
---

## A session

`base/terminal` runs a terminal session and shows it; `ui/terminal` adds `ui`'s look, a context menu and a touch key bar. The app creates the session and closes it.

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

- Desktops run a local program; set `Command` to choose it.
- Phones and browsers connect to a remote program through `Options.Conn`, an `io.ReadWriteCloser` such as a WebSocket adapter.
- The browser build embeds libghostty-vt as WebAssembly, with nothing to install.

## Look

- `Font`, `Theme` and `DarkTheme` set the font and colors.
- `MinimumContrast: 4.5` keeps text readable on any background.
- `Padding` and `PaddingColor` set the space around the grid.
- `Options.Cursor` and `CursorBlink` set the cursor.

## Search

`Search(text)` highlights matches, `SearchNext` and `SearchPrevious` step through them, and `EndSearch` clears them.

## Keys and zoom

`Keybinds` changes shortcuts. By default `mod+=` and `mod+-` zoom and `mod+0` resets.

While the terminal input has focus, its bindings win over ordinary app shortcuts, even if the app rebinds them later. For example, Control+D still reaches the shell on Linux. To keep a shortcut for the app, bind it in the app and list it in `PassKeys` on either the base or styled terminal. Entries are single strokes, use the same aliases as `OnKey`, and take precedence over `Keybinds`.

```go
cx.OnKey("ctrl+shift+p", openPalette)
ref := &terminal.Ref{}
view := terminal.View{
	Terminal: session, Ref: ref,
	PassKeys: []string{"ctrl+shift+p"},
	Keybinds: []terminal.Keybind{
		{Key: "ctrl+shift+k", Action: terminal.ClearScreen},
		{Key: "mod+=", Action: terminal.IncreaseFontSize, Amount: 2},
	},
}
```

`Ref.SetFontSize` and `Ref.Perform` run actions from the app's own controls.

## Mouse and menus

- Programs that ask for the mouse get clicks and drags; Shift still selects. `MouseReporting` returning false keeps the mouse for selection.
- Right-click opens Copy, Paste, Select All and Clear. `RightClickAction` changes it.
- Programs can show images with the Kitty protocol; `Options.ImageLimit` caps their memory.

## Links and the clipboard

- Command-click (Control-click on Windows and Linux) opens URLs and local file paths.
- Programs cannot read or write the clipboard unless `AllowClipboardRead` and `AllowClipboardWrite` allow it.
