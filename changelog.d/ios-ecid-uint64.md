### Fixed

- Decode `devicectl` device ECIDs as unsigned 64-bit integers so listing or targeting Apple devices succeeds when a paired device has an ECID above `math.MaxInt64` (#2800 by @Heyana).
