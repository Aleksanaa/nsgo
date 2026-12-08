### Added

- Report the current interface orientation on `core.Env.InterfaceOrientation` across iOS, Android and the web, add `core.SensorVector.InOrientation` to rotate device-frame sensor vectors into interface coordinates, and add `nsgotest.InterfaceOrientation` and `App.SetInterfaceOrientation` to pin it in tests (#2696).

### Fixed

- Align `Scope.RequestOrientation`'s `OrientationLandscapeLeft` and `OrientationLandscapeRight` on Android and the web with iOS's `UIInterfaceOrientation` convention (#2696).
