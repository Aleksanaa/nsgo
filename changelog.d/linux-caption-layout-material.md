### Fixed

- Follow the Linux desktop's `gtk-decoration-layout` (left and right sides, live updates, and both `TitleBar.Left` and `TitleBar.Right` insets) and GTK theme appearance (circular style and theme colors instead of Windows grays and red close hover) for hidden-titlebar window buttons (#3748, #3749).
- Map `WindowMaterial` and `SetWindowMaterial` on composited Linux displays with a three-tier translucent CSS provider (and CSS `backdrop-filter` blur on GTK 4.22+), degrading cleanly to opaque and `WindowMaterialNone` without a compositor (#3750).
