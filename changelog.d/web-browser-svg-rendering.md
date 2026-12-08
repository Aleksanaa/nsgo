### Changed

- Render `core.SVG` (`Icon`, `SVGView`, `Drawing.DrawSVG` and `Drawing.DrawSVGIn`) natively through the browser on the web so web builds using SVG icons no longer link `encoding/xml` or the Go SVG parser (#2923).
