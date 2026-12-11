### Fixed

- Handle `driver.WindowDestroy` in the terminal backend and stop pending frame timers on teardown so panicking TUI apps exit cleanly and restore terminal raw mode and alternate screen (#3864).
