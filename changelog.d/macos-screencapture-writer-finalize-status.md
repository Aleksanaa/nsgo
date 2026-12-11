### Fixed

- Guard macOS `AVAssetWriter` finalization and keepalive tail-frame appending against non-writing writer states so a mid-recording encoder failure cleans up its temporary file and returns the error instead of throwing an uncaught Objective-C exception or hanging (#3860).
