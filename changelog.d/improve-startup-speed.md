### Changed

- Defer expensive hardware, framework and IPC environment probes (camera discovery, Metal/D3DCompile/OpenGL GPU checks, StoreKit/GameKit/QuickLookUI/UserNotifications/CoreHaptics/iCloud, WinRT Speech/SMTC/XAudio2/DNS-SD, GStreamer/D-Bus portals, IOKit battery and SystemConfiguration device identity) until first read across macOS, iOS, Windows and Linux, and defer Apple `ImageIO`/HDR color spaces, Carbon input-source observation and cached `dlopen` loading to speed up cold startup.
