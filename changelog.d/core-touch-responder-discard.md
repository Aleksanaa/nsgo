### Fixed

- Clear active touch responder, native-blocking and per-finger path state when a node unmounts or a pan-claim gesture ends, preventing nil-pointer panics on subsequent touch events and stuck native scroll blocking (#3857).
