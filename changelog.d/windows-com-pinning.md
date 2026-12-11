### Fixed

- Pin Windows UI Automation providers, file drop targets, and toast activator class factories until their COM reference count reaches zero, disconnect the root UI Automation provider on window destroy, and pair `OleInitialize` with `OleUninitialize` once per window and UI thread lifecycle (#3827).
