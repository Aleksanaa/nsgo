### Added

- Detect and warn on Android Java source-to-prebuilt runtime drift in `nsgo dev` and `nsgo build` using a canonical SHA-256 hash recorded in `source.sha256` and `classes.jar` (`META-INF/nsgo-runtime.sha256`), and verify the recorded hash in `tools/changelog` and release CI (#3825).
