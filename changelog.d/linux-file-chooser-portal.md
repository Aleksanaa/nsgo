### Fixed

- Save and folder dialogs on Linux go through the desktop portal instead of aborting when GTK's GSettings schemas are not installed, and fail with `core.ErrNoFileChooser` where no portal shows one.
