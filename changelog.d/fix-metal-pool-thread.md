### Fixed

- Lock the OS thread around the Metal timestamp probe's autorelease pool on Apple targets so creating the first hardware GPU renderer from a goroutine does not crash with `SIGSEGV` (#3918, #3924).
