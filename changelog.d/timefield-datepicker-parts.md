### Breaking

- `base.TimeField` and `ui.TimeField` hold an empty time as `nil`: `Value` is `func() *base.TimeOfDay`, `DefaultValue` a `*base.TimeOfDay` and `OnChange` takes a `*base.TimeOfDay`; pass `&base.TimeOfDay{...}` and check for `nil` (#3016 by @oneo-me).
- The segment looks of `base.TimeField` and `base.DatePicker` (`SegmentClass`, `SegmentStyle`, `SegmentStyleFunc`, `SeparatorClass`, `SeparatorStyle`, `RenderSegment`) move into an embedded `base.SegmentLook`: write `SegmentLook: base.SegmentLook{SegmentClass: ...}` in a composite literal (#3016 by @oneo-me).

### Added

- `base.TimeField` makes each segment a spin button and a Tab stop in the locale's order and words, takes `Parts` with `TimeFieldSegments` and `TimeFieldSegment`, an hour-only `TimeHour`, Page Up and Down, Home and End, Backspace moving back from an empty segment, a pasted time, `Min`, `Max` and `Unavailable` with an invalid state, and empty or partly filled segments; `base.DateField` edits a date, and a time with `TimePrecision`, the same way (#3016 by @oneo-me).
- `base.DatePicker` takes `Parts` with `DatePickerInput` fields that read typed dates on Return or blur, `DatePickerTrigger`, `DatePickerClear`, `DatePickerContent` holding the app's own `Calendar`, and `DatePickerPreset`; Alt+Down opens it, and it takes `KeepOpen`, `KeepMounted`, `PopupRef` and `OnRangeStart`, which `base.Calendar` takes too (#3016 by @oneo-me).
