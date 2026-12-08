### Fixed

- Link only the target platform's GPU shader translators in `gpu` app builds (keeping MSL and HLSL out of web builds) while keeping all four translators under `nsgo test` (`nsgocheck`/`nsgotest`) and `nsgo_allshaders` (#2920).
