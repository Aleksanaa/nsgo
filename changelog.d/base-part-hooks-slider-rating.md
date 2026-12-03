### Breaking

- Make `base.SliderValue` a `[]float64` with a thumb per value and move each thumb's ref, label and test ID into `base.Slider.Thumbs` (#3015 by @oneo-me): replace `base.SingleValue(v)` with `base.SliderValue{v}`, `base.RangeValue(a, b)` with `base.SliderValue{a, b}`, `.Start` and `.End` with `[0]` and `[1]`, and `ThumbRef`, `ThumbTestID`, `StartThumbRef`, `StartThumbTestID`, `StartLabel` and `StartLabelFunc` with

  ```go
  Thumbs: []base.SliderThumb{{Ref: &start, TestID: "start", Label: "Minimum"}, {Ref: &end, TestID: "end"}}
  ```

  In TSX, `thumbTestID`, `startThumbTestID` and `startAccessibilityLabel` become `thumbs={[{ testID, accessibilityLabel }]}`.

### Added

- Give the parts of `base.Checkbox`, `base.Switch` and `base.Slider` a ref and `base.Hooks` each, and let an app leave the checkbox's indicator, the switch's track or thumb and the slider's track or range out (#3015 by @oneo-me).
- Add `base.Switch.OnChangeEvent`, which reports the press beside the value as `base.Checkbox`'s does (#3015 by @oneo-me).
- Let `base.Slider` take any number of thumbs, keep them `MinStepsBetweenThumbs` steps apart, and move one by `LargeStep` with Page Up, Page Down and Shift with an arrow (#3015 by @oneo-me).
- Add `base.Rating`, the unstyled rating under `ui.Rating`, with half stars, a preview under the pointer, a press on the score that clears it unless `NoClear` is set, each star's fill for its look, and a read-only form that assistive technology reads as an image named by its score (#3015 by @oneo-me).

### Changed

- Have a controlled `base.Slider` follow `Value` during a drag, so a value the app holds back or rewrites shows at once (#3015 by @oneo-me).
- Build `ui.Rating` on `base.Rating`, so a read-only one reads as an image named by its score (#3015 by @oneo-me).
