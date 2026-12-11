### Fixed

- Bound Markdown blockquote, list, container and HTML-block nesting depth in `base/textview` to prevent fatal stack overflows on deeply nested input (#3968).
- Clamp HTML table `colspan` and `rowspan` and validate span attributes in `base/richeditor` so malformed pastes and JSON cannot expand into unbounded cell grids (#3969).
- Validate link `href` attributes as strings and guard HTML, Markdown and Mod-click readers in `base/richeditor` against non-string values (#3971).
- Honor `HistoryOptions.Depth` in `base/richeditor` when undo and redo move events between branches (#3972).
