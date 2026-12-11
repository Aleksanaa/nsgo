### Fixed

- Move `ui/chat.Composer`'s token editor onto `base.TokenInput` and `base/internal/editsink`, keeping native input dictation alive past 256 bytes, tracking native caret selection moves, gating Backspace on composition and selection, and exposing the full draft text to assistive technology (#3975).
- Bind `ui/filepicker.Dialog` shortcuts with `mod+` so iPad hardware keyboards and the web on macOS use Command instead of Control (#3976).
- Default nil `Status` to `Completed` and nil `Summary` to a localized catalog label in `ui/chat.Turn` instead of panicking (#3977).
