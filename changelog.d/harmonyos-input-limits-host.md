### Fixed

- Enforce UTF-16 `MaxLength` (preserving surrogate pairs) and wire `onPaste` / `PasteBehavior` (`event.preventDefault()` when not `PasteInsert`) in the HarmonyOS ArkTS host and committed HAP skeleton (#3987).
