### Fixed

- Snap `core.Canvas` textures on Linux and offscreen-backed `core.Canvas` bitmaps on Windows to the nearest device pixel under fractional display scaling so terminal glyphs and icons render 1:1 without bilinear blur (#3747).
