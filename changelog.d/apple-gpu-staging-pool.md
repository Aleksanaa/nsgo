### Performance

- `gpu/apple`: pool shared staging `MTLBuffer` chunks across frames for `GPUOpWriteBuffer` and `GPUOpWriteTexture` uploads instead of allocating a new `MTLBuffer` per write (#3572).
