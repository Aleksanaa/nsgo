### Added

- Move the focus between a `base.Accordion`'s triggers with the arrow keys, Home and End, keep a single-open accordion's item open with `NoCollapse`, and report the press behind a change with `OnChangeEvent` (#2956 by @oneo-me).
- Keep an `AccordionPanel` shown through its closing transition with `StartingStyle` and `EndingStyle` and their classes, and report its content's size with `OnContentSize` (#2956 by @oneo-me).
- Add `CollapsibleTrigger` and `CollapsiblePanel`, with `KeepMounted`, the same motion and `OnContentSize`, and give `base.Collapsible` `DefaultOpen`, `OnOpenChange` and `Disabled` (#2956 by @oneo-me).
