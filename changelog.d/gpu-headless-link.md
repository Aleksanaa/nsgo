### Added

- Link the hardware GPU backend of `gpu.NewHardwareRenderer` into a program that is not an NSGo app with a blank import of `gpu/headless`, which starts no app runtime, locks no thread to main and leaves `os.Args` alone (#3607 by @houko).
