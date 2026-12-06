### Added

- Add `core.Image.MaxPixels` to cap the longer side an image decodes at on Apple targets, and `core.List.MaxCells` to bound a list's spare recycled cell pool by disposing older cells first (#3291 by @Heyana).

### Changed

- Reload decoded images on Apple targets when an image view shrinks well below its decoded size (#3291 by @Heyana).
