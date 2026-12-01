### Added

- List microphones on macOS with `microphone.Devices`, hear them connect, disconnect and change default with `WatchDevices`, and record from a chosen one with `RecordOptions.Device` or `CaptureFrom` while the system's default stays as it is, tested with `nsgotest.Microphone`'s `Devices` and `SetDevices` (#2865 by @houko).
