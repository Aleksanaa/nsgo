### Fixed

- Forward `fontFamily` and skip the redundant second `measureTextSize` call when unwrapped text fits in HarmonyOS `Bridge.measure`, and coalesce `TouchMove`, `scroll`, and `zoom` ArkWeb `runJavaScript` dispatches while keeping `Down`/`Up`/`Cancel` and discrete events lossless and ordered (#3852).
