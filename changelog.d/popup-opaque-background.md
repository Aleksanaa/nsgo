### Changed

- Draw `ui` popup surfaces (`Menu`, `ContextMenu`, `Popover`, `HoverCard`, `Select`, `Combobox`, `DatePicker`, `SuggestList`, `ColorWell`, `ui/chat` popovers, `ui/editor` completions and `ui/terminal` menus) on an opaque `Surface` background so popups rendered outside their window stay solid, and use macOS's behind-window system menu material (`core.BackdropRegular`) in overlay panels on macOS.
