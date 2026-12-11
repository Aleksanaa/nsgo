### Fixed

- Return JSON success and error envelopes from the HarmonyOS ArkTS host's picked-folder `listdir` and `readfile` bridge methods, reject files above the 16 MiB synchronous bridge cap before allocating an `ArrayBuffer`, and rebuild the committed host (#3988).
