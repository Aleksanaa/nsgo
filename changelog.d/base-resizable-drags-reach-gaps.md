### Added

- Give `base.ResizablePanelGroup` `OnDragStart` and `OnDragEnd` for its handles' drags, and `StepCollapses`, with which a key that steps a collapsible panel already at its minimum collapses it (#3082 by @oneo-me).

### Fixed

- Range a `base.ResizablePanelGroup` handle's accessibility value over the sizes Home and End reach, the other panels' minimums included, let End go on past a panel it collapses, and take the group's `Gap` out of the room its panels share (#3082 by @oneo-me).
