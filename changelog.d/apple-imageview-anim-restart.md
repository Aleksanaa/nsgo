### Fixed

- Stop restarting animated image `CAKeyframeAnimation` playback on Apple targets during `Layout`, `SetStyle`, and unchanged `Configure` passes, and remove `"nsgoFrames"` from the previously animated layer when tinting or tearing down (#3744).
