### Changed

- Cache decoded static `CGImage` instances in an LRU memory cache for Apple `ImageView` recycling, honoring `SetImageCacheLimit` and avoiding redundant `ImageIO` decodes and blank flashes on macOS, iOS, tvOS, and watchOS (by @Heyana).
