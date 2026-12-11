### Fixed

- Add full web surface teardown (`WindowDestroy`, `pagehide`, and `player.unmount()` in `nsgo.js`) so unmounting releases listeners, observers, timers, view resources, IndexedDB handles, realm iframes, and `globalThis` loader entries without leaking (#3846).
