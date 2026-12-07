### Added

- Export `KeyModes`, `EncodeKey`, `Terminal.EncodeKey` and `Terminal.SendKey` in `base/terminal` to encode and send named keystrokes with explicit or live terminal modes (#3055 by @houko).
- Add `Options.OnOutput`, `Options.OnDir`, `Terminal.Reset`, `Terminal.AltScreen`, `Terminal.VT`, `Terminal.Modes` (and `Modes.KeyModes`), `Ref.ScrollToTop`, `Ref.ScrollToBottom`, `Ref.ScrollLines`, `Ref.ScrollPages` and matching scroll `Action` values to `base/terminal` (#3345 by @houko).
