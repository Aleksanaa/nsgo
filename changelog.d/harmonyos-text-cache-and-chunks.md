### Fixed

- Replace full-map resets in the HarmonyOS text measurement cache with bounded 4,096-entry LRU eviction, normalize default font weight on measure, reuse fitting unwrapped measurements, and remove the dead HarmonyOS lazy WASM chunk loader so `core.LoadChunk` and `core.Deferred` run synchronously without bridge overhead (#3852).
