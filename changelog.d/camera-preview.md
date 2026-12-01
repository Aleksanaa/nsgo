### Added

- `core.CameraPreview` shows a camera's live picture inside the app's own view on macOS, mirrored and fitted as asked and clipped to its corners for a round camera bubble, `Env.Cameras` lists the cameras it can show as they come and go, and `Env.CanPreviewCamera` says where it shows one; it asks for the camera permission and reports a refusal through `OnError` (#2864 by @houko).
