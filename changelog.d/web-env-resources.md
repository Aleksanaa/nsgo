### Fixed

- Start published web apps with dozens of resources, which showed a blank page because the loader put `nsgo.json` and the resource map in the Go environment, over the 8 KiB `wasm_exec.js` allows (#2894 by @houko).
