### Fixed

- Pin mounted mini-program image and canvas temporary files in `USER_DATA_PATH` and retain the previous canvas picture frame until the next frame loads or is superseded so LRU eviction never unlinks files still displayed (#3985).
- Enforce `MaxLength` (in UTF-16 code units) on HarmonyOS input edits, encode `MaxLength` and `PasteBehavior` in the `"in"` op, and handle host `"paste"` events on the Go side (#3987).
- Report picked-folder read and directory-list failures as errors on HarmonyOS instead of silently returning empty files or empty directories (#3988).
- Report a zero `OSVersion` on HarmonyOS while `Environment.OS` remains `OSAndroid` so Android API-level checks do not mistake HarmonyOS major versions for legacy Android levels (#3989).
