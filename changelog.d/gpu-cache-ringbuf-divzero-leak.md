### Fixed

- Hash shader IR and translator version in `gpu.PipelineCache` keys so distinct `gpu.LoadShaderIR` modules do not collide and translator updates invalidate stale cached artifacts (#3961).
- Recreate retained `gpu.RingBuffer` instances and their dynamic-offset bind groups across device loss under `ViewProps.RetainResources` or `RingBufferDesc.Retained` (#3962).
- Evaluate float division by zero as IEEE ±Inf/NaN and integer division/remainder by zero (and `MinInt32 / -1`) per WGSL on the software GPU device (#3963).
- Detach non-retained GPU handles and unbind their scope cleanups when a `gpu.Device` is lost or replaced so dead devices and `RingBuffer` backings are reclaimed immediately (#4024).
