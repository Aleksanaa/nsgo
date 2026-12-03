### Fixed

- Draw on the headless software GPU (`gpu.NewSoftwareRenderer`, `nsgotest`) on every core and without re-reading shader constants per fragment, so a lit 3D scene renders about seven times faster on a 12-core machine, with the same pixels (#3067 by @houko).
