### Fixed

- Reconcile `CanvasNode` accessibility elements in place across redraws and reorders on macOS (posting `NSAccessibilityValueChangedNotification`), iOS, tvOS, and Linux, track focused `CanvasNode` identity across reorders and removals on Windows and Android, route keyboard actions to Tab-focused canvas parts on Linux, and publish the target support table in the public accessibility docs (#3821)
