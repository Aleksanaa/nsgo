### Added

- Add `core.Scope.AuthenticateUser` with `core.UserAuthOptions{AllowDeviceCredential: true}`, `core.Scope.DeviceCredentialAvailable`, `core.BiometricLockedOut`, and matching `nsgotest` helpers for device passcode, PIN, pattern, and login password fallback on Apple, Android, and Windows (#4009).
