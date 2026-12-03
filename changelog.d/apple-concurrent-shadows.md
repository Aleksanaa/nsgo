### Fixed

- Keep canvases drawn at the same time on macOS and iOS, such as concurrent `nsgotest.Render` calls, from taking each other's colors, clips and marks, with or without shadows (#3031, #3036 by @oneo-me).
