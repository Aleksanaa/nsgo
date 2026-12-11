### Fixed

- Report unevaluated budgeted metrics in `tools/perfcheck check`, fail when expected format metrics are missing or `refresh_hz` mismatches the profile, and surface manifest load errors in `ingest` (#4004).
- Aggregate `nsgo-fps` tail percentiles (`p95`, `p99`, `jitter_p95`) conservatively across snapshots without proxy metrics, log per-frame interval jitter in `PerfSnapshot`, and count unparsable `perf fps` lines (#4005).
- Move the documented Android real-device fling budget workflow to Perfetto `FrameTimeline`, mark truncated `gfxinfo` captures as partial in `tools/perfcheck`, and stop merging multiple `---PROFILEDATA---` sections (#4006).
