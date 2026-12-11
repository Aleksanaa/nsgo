### Added

- Add `nsgotest.RunTextIMECorpus` (and per-scenario `nsgotest.ContractTextIME*` helpers) covering CJK IME preedit/commit/cancel, multi-codepoint Emoji ZWJ & skin tones, RTL/BiDi selection, focus loss, external value updates, and window teardown mid-composition (#3766).
- Add `NSGO_REQUIRE_IME=1` strict enforcement so missing host IMEs fail instead of silently skipping, and provision Japanese, Chinese, and Korean IME profiles on the Windows CI job (#3823).

### Changed

- Formalize the bidirectional Linux GTK↔engine text/input wait contract (`textDispatcher`, allowlisted pure Pango operations, reentrancy rejection, bounded cancellation/timeouts, and thread-safe font-extent caching) with cross-platform `-race` deadlock stress tests, and enforce bounded teardown-aware `DispatchKeyDownContext` and resize waits on Windows (#3766, #3811).
