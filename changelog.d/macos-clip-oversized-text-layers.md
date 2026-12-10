### Changed

- Clip oversized macOS text `contentLayer` backing stores (> 2048×2048 px or > 4096 px on either side) to a padded viewport slice with 128 pt scroll hysteresis (#NNN by @iFwu).
