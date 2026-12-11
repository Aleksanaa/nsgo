### Fixed

- Release owned child windows, cached backdrop render nodes, host frame-clock handlers, and active pinch timeouts when closing Linux windows or embedded views (#3870).
- Disconnect GStreamer `GstPlaySignalAdapter` signal handlers before stopping or unreffing, guard GStreamer video callbacks after stream close, and stop the video progress timer when swapping or clearing `Video.Source` on Linux (#3871).
- Drain queued `window.post` closures during Linux surface teardown, return whether `post` accepted work so off-thread PipeWire/audio/effect resources close immediately after teardown, and complete camera scans on GStreamer EOS without parsing EOS as an error (#3872).
- Synchronize `window.closing` atomically and snapshot watcher engine references in Linux global pointer watching to fix the data race with `PointerCoalescer` timer flushes during shutdown (#3873).
