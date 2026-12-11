### Breaking

- Return `bool` from `base/terminal`'s `Terminal.Send` and `Terminal.Paste` so callers can detect backpressure refusal, matching `Terminal.SendKey` (#3973): direct call statements keep compiling unchanged, while function-value references must update their type from `func([]byte)` to `func([]byte) bool` and from `func(string)` to `func(string) bool`.

### Fixed

- Preserve strict input prefix ordering in `base/terminal` under backpressure by coalescing and dropping mouse motion reports first, refusing excess input at the tail instead of evicting queued keys, pastes, or query replies, and ringing `Options.OnBell` on refusal (#3973).
- Preserve the old side's `\ No newline at end of file` marker in `base/diff` Patch mode when `+` lines follow `-` lines (#3974).
- Expand regex replacements in `base/editor` against the full line so `\b`, `\B`, and `^` assertions and capture groups match the original search in both Replace and Replace All (#3970).
