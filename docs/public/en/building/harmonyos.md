---
title: HarmonyOS
description: Build a Go app for HarmonyOS and sign its HAP.
group: Build and release
order: 91
---

Experimental. The app runs as WebAssembly, and ArkUI draws its views, so text, fields and scrolling are the system's.

## Run

```sh
nsgo build -target harmonyos -run
```

This writes a `.hap` to `dist/releases`, and with `hdc` on `PATH`, installs and starts it on the connected device or emulator. `nsgo test -target harmonyos` runs tests on an emulator.

- To use the app's own `id` as the bundle name, put `hvigorw` on `PATH` and set `OHOS_BASE_SDK_HOME` to an OpenHarmony SDK with API 26. Without it, `build.harmonyos_bundles` pads the id, needing no SDK.
- `harmonyos.permissions` lists what the app asks for, such as `MICROPHONE`.
- [The architecture notes](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) list what ArkUI draws.

## Signed HAPs

Emulators install unsigned HAPs; phones need signing with AppGallery Connect materials ([Huawei's guide](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Set `NSGO_HARMONY_KEYSTORE_PASSWORD` and `NSGO_HARMONY_KEY_PASSWORD`. Signing needs the SDK, `hvigorw` and Java. `nsgo doctor` checks the setup.
