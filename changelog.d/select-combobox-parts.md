### Breaking

- `base.Select.OnChange` and `base.Combobox.OnChange` hear a `base.SelectChange`, with the value, its `Reason` and the `Press` that made it, and their `OnCancel` hears the `base.Reason` (#3041 by @oneo-me): write `OnChange: func(c base.SelectChange) { choice.Set(c.Value) }` for a select, `c.Values` for a combobox, and `OnCancel: func(base.Reason) { ... }`.

### Added

- Lay out `base.Select` and `base.Combobox` with `Parts`, placing `SelectTrigger`, `SelectValue`, `SelectClear`, `ComboboxInput`, `ComboboxTrigger`, `ComboboxClear` and a `SelectContent` with `SelectSearch`, `SelectList`, whose `Item` makes `SelectOption` rows that read `SelectItemStateOf`, `SelectGroupLabel`, `SelectSeparator`, `SelectEmpty`, `SelectStatus` and `SelectAll`, each with a `Ref` and `Hooks` (#3041 by @oneo-me).
- Choose several values in a `base.Select` with `Multiple` and `SelectAll`, and on desktops press its trigger, drag onto a row and release to choose it (#3041 by @oneo-me).
- Keep a `base.Select`'s or `base.Combobox`'s popup mounted with `KeepMounted`, reach it with `PopupRef`, hear where it went with `OnPosition`, and place a select's by `Placement` with `NoItemAlign` (#3041 by @oneo-me).
- Follow items that load with `Loading`, `Error`, `OnLoadMore` and `ValueTitle` on `base.Select` and `base.Combobox` (#3041 by @oneo-me).
- Make a `base.Combobox`'s typed text its value with `Autocomplete`, with `InlineComplete`, `SubmitOnSelect` and `OnSubmit`, `OpenOnFocus`, and `Filter` or `Match` for how typing matches the items, and announce how many items match (#3041 by @oneo-me).

### Fixed

- Show the content of a `base.DatePicker` popup kept with `KeepMounted` (#3041 by @oneo-me).
