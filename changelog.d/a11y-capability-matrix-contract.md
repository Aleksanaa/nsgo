### Added

- Publish the machine-checked 12-target accessibility capability matrix (`accessibility-capabilities.yaml`), shared `CanvasNode` semantic-tree contract suite (`nsgotest/a11y_contract_test.go`), and release-gate real screen-reader verification checklist (`docs/architecture/accessibility.md`) (#3821).

### Fixed

- Report `CanvasNode` center coordinates in canvas space during `nsgotest` `ActionActivate` press fallback and clear `App.AccessibilityFocus` when a focused view or its owning canvas is deleted (#3821).
