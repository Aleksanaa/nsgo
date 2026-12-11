### Fixed

- Implement `keyboard.Session.AdjustCursor` on Linux IBus by forwarding Left or Right `ForwardKeyEvent` signals to the client (#4039).
- Delete the active selection first and walk backward by whole Unicode characters in macOS `keyboard.Session.DeleteBackward`, and convert UTF-16 caret offsets to character offsets in Linux IBus `SetMarkedText` (#4040).
