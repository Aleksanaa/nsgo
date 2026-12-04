### Added

- Name a script's lines in DevTools and traces for any script runtime that registers them with `core.RegisterScriptSite`, follow `nsgo dev`'s server from code with `core.DevFetch`, read `core.ImageScaleValues`, run a test's own work on its goroutine with `nsgotest.App.PostTest` and write a test's trace with `nsgotest.Trace`, so a script runtime, such as nsgo-tsx's, builds on NSGo's public API alone (#3154).
