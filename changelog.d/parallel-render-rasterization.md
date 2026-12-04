### Changed

- Rasterize concurrent `nsgotest.Render` and `Scope.RenderDrawing` calls on Apple platforms in parallel, with only translucent solid colors, shadows and operators other than source-over taking turns, and composite a gradient under a shadow through a layer of its path's bounds rather than the whole canvas (#3182 by @oneo-me).
