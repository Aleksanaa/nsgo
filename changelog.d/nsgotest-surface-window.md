### Added

- Add `nsgotest.Surface.Window` returning a snapshot of the `nsgotest.WindowRequest` commands sent by that surface, oldest first, so headless tests can assert panel and secondary-window commands such as `SetWindowFrame`, `Show` and `Hide` (#2876).
