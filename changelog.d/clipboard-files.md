### Added

- Put files on the clipboard on macOS, Windows and Linux with `core.Scope.WriteClipboardFiles`, so pasting into Finder, Explorer or a Linux file manager copies them, `ReadClipboardFiles` reads them back and `nsgotest` records them in `App.ClipboardFiles` (#2867 by @houko).
