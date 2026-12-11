### Fixed

- Recover all open windows, overlay popups, and tray surfaces together on Windows D3D/D2D device loss, detect `DXGI_ERROR_DEVICE_HUNG` and `DXGI_ERROR_DRIVER_INTERNAL_ERROR` alongside other device-loss HRESULTs, and throttle consecutive device-loss retries with bounded timer backoff (#3841).
