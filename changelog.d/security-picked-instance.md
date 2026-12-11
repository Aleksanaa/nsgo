### Fixed

- Sanitize document provider MIME types and display names on Android file/image picks and reject picked file paths outside the app's pick cache directory (#4028).
- Restrict the Windows single-instance named pipe DACL to the current user's SID, verify the server's session and user SID before handing off launches, and report pipe creation failures instead of silently holding the mutex (#4029).
- Guard 32-bit EXIF IFD offset bounds and enforce the bitmap pixel budget before decoding picked images on Windows and Linux (#4030).
