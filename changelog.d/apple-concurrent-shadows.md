### Fixed

- Keep canvases drawn at the same time on macOS and iOS, such as concurrent `nsgotest.Render` calls, from taking each other's shadow colors, clips and marks (#3031 by @oneo-me).
