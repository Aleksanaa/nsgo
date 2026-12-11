### Changed

- Recycle `base/editor` gutter and text row views across a pooled set of modular slots (`row % pool`) during scrolling instead of destroying and recreating native views on large scrollbar thumb-drag jumps (#4095).
