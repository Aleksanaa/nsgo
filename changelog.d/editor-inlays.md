### Added

- Show a language server's inlay hints in `base/editor` and `ui/editor` with `Decoration.Inlay` and `InlaySide`: text at a position that takes its width, so the text after it moves, wraps and scrolls with it, while carets, presses, selections, copies and positions see only the document's text, and the hints follow their places through edits; `Styles.Inlay` styles them, in `ui` as muted text a point smaller on a faint rounded box (#3133 by @luckbyte).
