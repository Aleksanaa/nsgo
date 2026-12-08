### Breaking

- `core.KeyLabel` now takes a fourth `lang string` BCP 47 tag for localized key words (#2933 by @houko): pass a language tag (or `""` for English), or call `cx.KeyLabel(key)` to follow the app's language:

  ```go
  core.KeyLabel("mod+space", os, apple, lang)
  ```

### Fixed

- Localize named key word labels (`space` on every platform, and `enter`, `escape`, `tab`, `backspace`, `delete`, `home`, `end`, `pageup` and `pagedown` outside Apple's glyph forms) in `core.KeyLabel` and `cx.KeyLabel` through `desktop/locales` (#2933 by @houko).
