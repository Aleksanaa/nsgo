### Breaking

- Replace `core.RSXform` and `Drawing.DrawAtlas(img, rects, xforms, alphas)` with `core.AtlasTransform` (a 2×3 affine transform `{A, B, C, D, TX, TY}`) and `Drawing.DrawAtlas(img, sprites []core.AtlasSprite)`, where `core.AtlasSprite` carries `Rect`, `Transform` and a multiply `Color` (zero meaning opaque white, matching `CanvasVertex.Color` and `DrawTintedImageFrom`) (#2683): pass a `[]core.AtlasSprite` slice instead of parallel `rects`, `xforms` and `alphas` slices, map `RSXform{SCos: c, SSin: s, TX: x, TY: y}` to `AtlasTransform{A: c, B: s, C: -s, D: c, TX: x, TY: y}`, and replace per-sprite alpha with `Color: core.RGBA(0xffffff, alpha)`.

### Added

- Support per-sprite sRGB+alpha multiply tint colors and full 2×3 affine transforms (including horizontal/vertical mirroring and non-uniform scaling) in `Drawing.DrawAtlas` across Apple, Windows, Linux, Android, Web, mini programs, HarmonyOS and shaded canvases while staying allocation-free on steady-state redraws (#2683).
