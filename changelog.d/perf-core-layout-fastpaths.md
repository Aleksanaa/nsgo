### Changed

- Speed up large view commits, keyed list updates, peer sibling styling, layout caching and editor fold lookups by eliminating quadratic scans, reusing scratch buffers, inheriting palette ink across plain scopes, and skipping unchanged subtrees during flexbox layout, rounding and frame syncing (#3720 by @houko).
