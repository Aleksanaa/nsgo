### Fixed

- Draw canvas ops that shade with a program in `nsgotest.Render` on macOS, which drew them plain or not at all, and draw them in the first `Scope.RenderDrawing` of a program on macOS and iOS rather than leaving them out (#3378 by @houko).
