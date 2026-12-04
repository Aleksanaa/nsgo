### Fixed

- Keep the turn read in place as older turns arrive at a transcript's very top or in a scroll view's inset, let a reveal in the same commit decide where a `Scroll` with `AnchorContent` stands, and have `Conversation` ask for older turns again when a page leaves its transcript near the start or still fitting (#2973 by @houko).
