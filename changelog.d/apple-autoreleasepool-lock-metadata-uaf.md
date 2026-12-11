### Fixed

- Lock the OS thread around `NSAutoreleasePool` in `cloud`, `attest`, and `gamepad.Rumble` on Apple targets, and retain/serialize `NSMetadataQuery` start and stop operations on the main queue in `cloud.WatchChanges` (#3856).
