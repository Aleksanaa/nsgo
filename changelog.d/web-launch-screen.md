### Added

- Show `launch_screen` on the web while the WebAssembly loads: its background from the first paint instead of a white page, its image or the app's icon and name, and a download bar in the new `launch_screen.progress` color, fading out once the app draws (#2901 by @houko).

### Changed

- `nsgo check` and every build report a `launch_screen` image that does not exist (#2901 by @houko).
