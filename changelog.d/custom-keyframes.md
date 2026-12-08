### Added

- Add `core.CustomKeyframes` and `core.KeyframeStep` for custom keyframe animation stops across opacity, scale, horizontal and vertical translation, rotation and per-step easing, with reduced-motion handling across all targets (#2873).

### Breaking

- Change `core.Keyframes` from `uint8` to a comparable value type holding either a built-in set (`core.KeyframesSpin`, `core.KeyframesPing`, `core.KeyframesPulse`, `core.KeyframesBounce`, now variables rather than constants) or a custom set from `core.CustomKeyframes` (#2873): replace any `k != 0` check with `k.Active()` (or `anim.Active()`) and compare custom animations with `Equal`.
