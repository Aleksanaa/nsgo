### Fixed

- Synthesize 14° oblique slant on Apple platforms (`macos`, `ios`, `tvos`) when `core.FontStyleItalic` resolves to a font family without a native italic face, avoiding double-slanting native italic cascade fallbacks (#4104).
