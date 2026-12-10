### Fixed

- Deliver existing directories (and local `file://` folder URLs) passed as launch arguments to `desktop.OnOpenFiles` by default so `folders: true` file types work without a custom `nsgo.LaunchFiles` parser (#3690 by @houko).
