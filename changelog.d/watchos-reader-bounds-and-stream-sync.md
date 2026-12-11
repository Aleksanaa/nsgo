### Fixed

- Bounds-check the watchOS SwiftUI host's wire reader, consume trailing text in `opInput` for missing nodes, and encode `opAlert` action counts as `uint32` so batches never desync or read out of bounds (#3862).
