### Breaking

- `base.Accordion.OnChange` and `base.Collapsible.OnOpenChange` pass the trigger's `core.PressEvent`, whose `Keyboard` says Return or Space made the change (#2956 by @oneo-me): write `OnChange: func(v []string, _ core.PressEvent) { ... }`.
- `base.Collapsible` drops `Content` and `Reveal` for its parts, and `AccordionPanel.Reveal` is a `bool` (#2956 by @oneo-me): put the content in a `CollapsiblePanel` among the collapsible's children, with `Reveal: true` where it sprang open, and its trigger in a `CollapsibleTrigger`:

  ```go
  base.Collapsible{Open: open.Get, OnOpenChange: func(o bool, _ core.PressEvent) { open.Set(o) }, Children: []core.Node{
  	base.CollapsibleTrigger{Children: title},
  	base.CollapsiblePanel{Reveal: true, Children: content},
  }}
  ```

### Added

- Move the focus between a `base.Accordion`'s triggers with the arrow keys, Home and End, along `Horizontal` or down, and keep a single-open accordion's item open with `NoCollapse` (#2956 by @oneo-me).
- Keep an `AccordionPanel` shown through its closing transition with `StartingStyle` and `EndingStyle` and their classes, and report its content's size with `OnContentSize` (#2956 by @oneo-me).
- Add `CollapsibleTrigger` and `CollapsiblePanel`, with `KeepMounted`, the same motion and `OnContentSize`, and give `base.Collapsible` `DefaultOpen` and `Disabled` (#2956 by @oneo-me).
