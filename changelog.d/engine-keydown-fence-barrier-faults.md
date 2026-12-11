### Added

- Add bounded, cancellable `Engine.DispatchKeyDownContext` and `Engine.DispatchKeyDownTimeout` with atomic cancellation of queued key downs and `QueueStats.KeyDownWait` latency metrics (#3797).
- Add per-surface commit-sequence tracking (`CommitSeq`, `MarkApplied`, `MarkPresented`, `WaitApplied`, `WaitPresented`, and optional `SequencedMounter`) distinct from `Sync`'s delivery-only contract (#3799).
- Add `FaultDomain` classification (`FaultDomainCore` vs `FaultDomainSurface`), `*SurfaceFault`, `FallibleMounter`, and `Engine.ReportSurfaceError` to isolate recoverable per-surface platform failures while preserving fail-stop for core invariant corruption (#3804).

### Fixed

- Split drained engine batches at `ResizeAndWait` fences alongside `Sync` and `StepFrame` so early fences never wait behind later slow callbacks (#3798).
- Always close `Engine`'s exit channel and unblock commit waiters even when `Options.CheckCommits` re-panics after fault cleanup (#3804).
