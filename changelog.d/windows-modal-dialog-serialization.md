### Fixed

- Serialize Windows modal file dialogs per UI thread, end popup menu tracking on window destroy, and guard post-modal dialog and popup continuations against destroyed `HWND`s (#3851).
