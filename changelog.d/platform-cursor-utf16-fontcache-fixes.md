### Fixed

- Size the Windows system cursor cache by `driver.CursorCount` with bounds guards so `CursorNwseResize` and `CursorNeswResize` no longer panic the UI thread (#4046).
- Keep the platform arrow cursor over the Windows video player control bar's play/pause button instead of switching to a pointing hand (#4048).
- Decode true UTF-8 byte widths and replace malformed UTF-8 bytes with `U+FFFD` in Apple's `utf16Offsets` so invalid or truncated UTF-8 text no longer panics or fails `CFString` creation (#4037).
- Write Linux content-addressed font cache files via a unique temporary file and atomic rename, replacing truncated or corrupted cache entries (#4036).
