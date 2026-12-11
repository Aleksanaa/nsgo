### Added

- Expose per-compositor Linux display and Wayland protocol capability probing (`CompositorCapabilities`, `ProbeCompositorCapabilities`, and shared `wl_registry` global version discovery) with explicit unsupported reasons and a compositor matrix across GNOME, KDE Plasma, wlroots (Sway/Hyprland), XWayland, and X11 (#3824).

### Fixed

- Require EWMH `_NET_ACTIVE_WINDOW` support before enabling X11 frontmost application tracking so bare X11 displays report unavailable instead of empty app metadata (#3824).
