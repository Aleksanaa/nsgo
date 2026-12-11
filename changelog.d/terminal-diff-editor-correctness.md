### Fixed

- Preserve strict input prefix ordering in `base/terminal` under backpressure by coalescing and dropping mouse motion reports first, refusing excess input at the tail instead of evicting queued keys, pastes, or query replies, returning acceptance from `Terminal.Send` and `Terminal.Paste`, and ringing `Options.OnBell` on refusal (#3973).
- Preserve the old side's `\ No newline at end of file` marker in `base/diff` Patch mode when `+` lines follow `-` lines (#3974).
- Expand regex replacements in `base/editor` against the full line so `\b`, `\B`, and `^` assertions and capture groups match the original search in both Replace and Replace All (#3970).
