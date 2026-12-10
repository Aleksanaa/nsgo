### Changed

- Cache static canvas rasters on Linux across views and remounts, so repeated instances and virtual-list rows reuse the rasterized pixels instead of replaying Cairo drawing (#3722 by @aleksana).
