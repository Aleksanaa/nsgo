---
title: 簽署與公證
description: 為每個平台的套件簽署，為 Windows 下載簽署，以及公證 Mac 應用程式。
group: 建置與發佈
order: 84
---

## 簽署

在 `nsgo.yaml` 中指定簽署檔案：

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # 為 macOS 應用簽名，省略時為臨時簽名
  profile: assets/AppStore.mobileprovision  # 為 iOS、tvOS 或 watchOS 殼 IPA 簽名
  keystore: assets/release.p12              # 與 key_alias 一起為 APK 簽名
  certificate: assets/codesign.pfx          # 為 Windows 應用及其安裝包簽名
  # watch_profile: assets/Watch.mobileprovision      # 為獨立手錶 IPA 中的 <id>.watchkitapp 簽名（萬用字元描述檔案時可省略）
  # widgets_profile: assets/Widgets.mobileprovision  # iOS 擴充套件的描述檔案；Mac App Store 構建使用 macOS 描述檔案
  # share_profile: assets/Share.mobileprovision      # 為 IPA 中的分享擴充套件簽名
  # clip_profile: assets/Clip.mobileprovision        # 為 IPA 中的輕 App 簽名
```

- 密碼來自環境變數：`NSGO_KEYSTORE_PASSWORD`、`NSGO_KEY_PASSWORD` 和 `NSGO_CERTIFICATE_PASSWORD`。
- `-team` 為 iPhone 建置簽署；`-profile`、`-macos-profile` 等 `-…-profile` 參數覆蓋描述檔案。
- Apple Watch 應用程式建置為僅限手錶的 IPA；用 `sign.watch_profile` 給手錶應用程式單獨的描述檔案，或使用通配描述檔案。

## 為 Windows 包簽署

`sign.certificate`（一個 `.pfx`）為可執行檔案、它的程式庫、安裝程式和 MSIX 簽署。簽署在 Go 中完成，所以 Mac 不需要 Windows SDK 就能為 Windows 建置簽署：

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # 為簽名加時間戳的 RFC 3161 伺服器
```

硬體令牌或雲服務中的證書透過你自己的命令簽署，其中 `%1` 是要簽署的檔案：

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

簽署證明發布者；[SmartScreen 信譽](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)另外積累。

## 公證

經過公證的 Mac 應用程式開啟時不會出現 Gatekeeper 警告。先儲存一次憑據：

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

然後用 Developer ID 簽署並指定憑據：

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # 上面的鑰匙串配置；也可用 -notarize hello
```

`build` 用強化執行時簽署，提交磁碟映像，等待幾分鐘後裝訂票據。在 CI 中改為設定 App Store Connect API 金鑰的 `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID` 和 `NSGO_NOTARY_ISSUER`。`apple.info` 中的使用說明（比如麥克風的）會新增強化執行時需要的權限。
