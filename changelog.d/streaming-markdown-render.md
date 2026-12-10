### Added

- Add `textview.MarkdownStream` (`NewMarkdownStream`, `Update`, `Reset`) and automatic incremental Markdown parsing in `TextView`, including strict fenced code block and pipe table checkpoints, definition-aware incremental edits, and pointer-shared settled blocks.

### Changed

- Upgrade `textview.RepairStreaming` to run in linear time with iterative trailing-marker stripping, unfinished task-box holding, half-typed closer completion (`**bold*`, `~~del~`, `` ``b`c` ``, `\[1\`), trailing `[text]` handling, and escaped-pipe table header repair.
- Cache settled 256-line and 16-line span chunks in streaming `TextView` code blocks, keep `CodeBlockActions` mounted across streamed updates (reading the latest code on press), and share cached `[]Highlight` slices in `base/textview/highlight`.
