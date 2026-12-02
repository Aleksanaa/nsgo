// Shared with the mini-program host. Each sprite occupies nine little-endian
// float32s, as packed by internal/platform/canvas2d/atlas.go.
function drawAtlas(ctx, img, bytes, density) {
  const sprites = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const alpha = ctx.globalAlpha;
  for (let i = 0; i < bytes.byteLength; i += 36) {
    const sx = sprites.getFloat32(i, true) * density, sy = sprites.getFloat32(i + 4, true) * density;
    const w = sprites.getFloat32(i + 8, true), h = sprites.getFloat32(i + 12, true);
    const c = sprites.getFloat32(i + 16, true), s = sprites.getFloat32(i + 20, true);
    const x = sprites.getFloat32(i + 24, true), y = sprites.getFloat32(i + 28, true);
    ctx.globalAlpha = alpha * sprites.getFloat32(i + 32, true);
    if (s === 0 && c > 0) {
      ctx.drawImage(img, sx, sy, w * density, h * density, x, y, w * c, h * c);
    } else {
      ctx.save();
      ctx.transform(c, s, -s, c, x, y);
      ctx.drawImage(img, sx, sy, w * density, h * density, 0, 0, w, h);
      ctx.restore();
    }
  }
  ctx.globalAlpha = alpha;
}
