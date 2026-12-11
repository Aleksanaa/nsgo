### Fixed

- Anchor batched `core.List` row and extra measurements deterministically against the pre-pass viewport boundary and keep inverted lists' `naturalOffset` invariant before `anchorEnd`, preventing scroll jumps and map-order drift when multiple rows resize in one commit (#3835).
