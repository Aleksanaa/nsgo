### Fixed

- Report a pipeline `gpu.RenderPass.SetPipeline` refuses because its targets, formats, sample count or depth format do not fit the pass as an `ErrInvalidDescriptor` error through `ViewProps.OnError` and `SoftwareRenderer.LastError`, in release builds too, instead of only skipping its draws (#3086 by @houko).
