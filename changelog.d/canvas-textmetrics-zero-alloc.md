### Changed

- Cache `Drawing.TextMetrics` and `Scope.MeasureText` in a bounded two-generation cache across canvas redraws (cleared on `FontsChanged`) and pool `ApproxLayout` in `ApproxTextEngine` so repeated text measurements allocate nothing (#2849).
