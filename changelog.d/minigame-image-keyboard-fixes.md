### Fixed

- Answer `Scope.ImageSize` and `Scope.PrefetchImage` in WeChat and Douyin mini games, which have no `getImageInfo`, by loading the image through `createImage` after its subpackage, and stop a mini program's `ImageSize` from panicking when the host fails it without a result (Refs #2671).
- Load a mini game's or mini program canvas's image that did not load again on a later draw after a backoff, and at once when the app asks for it through `Scope.ImageSize` or `Scope.PrefetchImage`, where it stayed failed (Refs #2671).
- Stop a mini game from freezing when a field is removed while the keyboard is open and the host answers `hideKeyboard` at once (Refs #2671).
- Keep a mini game's text field focused, with the keyboard's input reaching it, when the app moves the focus to it from another field in one update, where the closing of the first field's keyboard blurred it (Refs #2671).
- Take a mini game's AppID in `nsgo publish miniprogram` as `nsgo build` does: `minigame.appid`, then the built project's, then `miniprogram.appid` with a warning (Refs #2723).
- Start `nsgo test -env GOOS=js -env GOARCH=wasm` under a usual shell's environment, which Go's `wasm_exec.js` refused as longer than its limit.
