### Fixed

- Compile separate vertex and fragment WGSL modules independently on Apple Metal and in `gpu.PipelineCache`, and remap fragment bindings, helpers, privates, and varyings during software GPU stage merging so fragment resources are never discarded (#3829).
