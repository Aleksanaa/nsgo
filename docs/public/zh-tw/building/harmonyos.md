---
title: 鴻蒙
description: 建置 Go 應用的鴻蒙預覽版，並為 HAP 簽署。
group: 建置與發佈
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` 會在 `dist/releases` 中產生 `<name>-<version>-harmonyos.hap`。引擎作為 WebAssembly 在 ArkWeb 中執行，並由 ArkTS 宿主透過 ArkUI 檢視繪製其掛載的內容，因此文字、輸入欄位、捲動與對話框皆為系統原生元件。當 `PATH` 中有 `hdc` 時，`-run` 會將 HAP 安裝至已連接的實機或模擬器並啟動它；`nsgo test -target harmonyos` 則會以獨立的 `.nsgotest` 套件身分識別碼，在模擬器上透過未簽署的 HAP 執行應用程式測試，並在執行結束後移除該測試用 HAP，確保原本已安裝的應用程式不受影響。

若要從範本編譯 ArkTS 宿主並使用應用程式自身的 `id` 作為套件名稱，請將 `hvigorw` 加入 `PATH` 並將 `OHOS_BASE_SDK_HOME` 指向包含 API 26（`26.0.0`，即範本的編譯與目標 SDK 版本）的 OpenHarmony SDK。`build.harmonyos_bundles` 可選擇 `auto`（預設值）、`exact`（強制需要 SDK）或 `padded`（將 ID 填充至已提交宿主專案的固定長度，無需 SDK）。目標測試使用相同設定，並會印出實際打包的宿主類型。`harmonyos.permissions` 列出應用程式請求的 `ohos.permission` 權限名稱（例如 `MICROPHONE` 與 `CAMERA`），而 `widget.title` 則決定主畫面卡片顯示的標題。

HarmonyOS 目前屬於預覽功能。模擬器可直接安裝未簽署的 HAP。[架構筆記](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)列出了預覽版支援繪製的 ArkUI 功能。

## 已簽署的 HAP

設定 `harmonyos.signing` 即可使用 AppGallery Connect 的憑證資料簽署 HAP。在華為手機上直接安裝需要使用針對該裝置的除錯憑證與描述檔。公開發佈時請改用發佈簽署資料。[華為簽署指南](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

路徑皆相對於 `nsgo.yaml`。請在環境變數中設定 `NSGO_HARMONY_KEYSTORE_PASSWORD` 與 `NSGO_HARMONY_KEY_PASSWORD`。簽署過程會使用 SDK 內的 `hap-sign-tool.jar` 以及來自 `JAVA_HOME` 或 `PATH` 的 Java。建置必須保留應用程式精確的 `id` 以符合描述檔，因此即使在 `auto` 模式下進行簽署也必須具備 SDK 與 `hvigorw`。在應用程式目錄執行 `go tool nsgo doctor` 可在不需輸入密碼的情況下檢查簽署組態與描述檔套件名稱。`build -run` 會將已簽署的 HAP 交給 `hdc` 安裝。
