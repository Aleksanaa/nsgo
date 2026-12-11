### Fixed

- Wire `WaitApplied`, `WaitPresented`, and recoverable per-surface mount fault isolation (`SequencedMounter`, `SequencedFallibleMounter`, `ReportSurfaceError`) across shipping backends, returning `ErrBarrierUnsupported` immediately on targets that cannot observe a barrier stage instead of blocking until timeout (#3957).
