### Breaking

- Replace `core.CanvasMesh` and `DrawOp.Mesh` with `Drawing.Vertices`, `DrawOp.VertexStart`, `DrawOp.VertexLen`, and `Drawing.MeshVertices(op)` (and move `DrawOp.ImageRect()` to `Drawing.ImageRect(op)`) (#3287): read recorded mesh triangles through `d.MeshVertices(&op)` instead of `op.Mesh.Vertices`.

### Changed

- Reuse `Drawing.Vertices` across `Drawing.Reset()` in `DrawVertices` so steady-state mesh recording allocates nothing (#3287).
