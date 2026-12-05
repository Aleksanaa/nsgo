---
title: 鴻蒙
description: 為鴻蒙建置 Go 應用程式併為 HAP 簽署。
group: 建置與發佈
order: 91
---

試驗性支援。應用程式以 WebAssembly 執行，由 ArkUI 繪製檢視，所以文字、輸入框和捲動都是系統自己的。

## 執行

```sh
nsgo build -target harmonyos -run
```

它把 `.hap` 寫入 `dist/releases`；`PATH` 上有 `hdc` 時，會安裝到已連線的裝置或模擬器上並啟動。`nsgo test -target harmonyos` 在模擬器上執行測試。

- 要用應用程式自己的 `id` 作為包名，把 `hvigorw` 放到 `PATH` 上，並把 `OHOS_BASE_SDK_HOME` 設為 API 26 的 OpenHarmony SDK。沒有 SDK 時，`build.harmonyos_bundles` 會填充 id。
- `harmonyos.permissions` 列出應用程式請求的權限，比如 `MICROPHONE`。
- [架構說明](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)列出 ArkUI 能繪製的內容。

## 簽署的 HAP

模擬器可以安裝未簽署的 HAP；手機需要用 AppGallery Connect 的材料簽署（[華為的指南](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)）：

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

設定 `NSGO_HARMONY_KEYSTORE_PASSWORD` 和 `NSGO_HARMONY_KEY_PASSWORD`。簽署需要 SDK、`hvigorw` 和 Java。`nsgo doctor` 會檢查配置。
