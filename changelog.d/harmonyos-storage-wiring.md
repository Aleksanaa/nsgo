### Fixed

- Persist `core.Store` entries across app restarts on HarmonyOS by wiring sandbox directories through `engine.Options.SetDirs` and falling back to ArkWeb `localStorage` keyed by `Options.ID` on older hosts without the sandbox file bridge (#3832).
