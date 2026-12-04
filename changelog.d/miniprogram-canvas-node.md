### Fixed

- Draw a canvas that changes or animates on a WeChat mini program straight onto a canvas node of its own instead of encoding a PNG picture each time it changes, keeping canvases drawn once, such as icons, as pictures, so a canvas redrawn every frame no longer plays as a slideshow, and warn a `game: true` app built for QQ, Alipay or Douyin mini programs, which still show canvases as pictures (#3118 by @houko).
