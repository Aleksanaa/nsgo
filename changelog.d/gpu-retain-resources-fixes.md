### Fixed

- Retain `ComputePipeline` resources across device loss and restore (via `ViewProps.RetainResources` and `ComputePipelineDesc.Retained`), prevent texture leaks and stale WebGPU bind groups when restoring `CreateTextureFromSource` textures, replay post-load `WriteTexture` overlays strictly after async source upload completes, and bound retained texture CPU shadow memory to a flat per-subresource backing buffer (#3836).
