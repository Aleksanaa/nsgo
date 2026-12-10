### Changed

- Pin macOS and iOS text `contentLayer` backing stores to 8-bit `kCAContentsFormatRGBA8Uint` so sRGB text layers do not promote to 16-bit half-float on wide-gamut displays (#3683 by @iFwu).
