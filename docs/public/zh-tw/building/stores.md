---
title: 應用程式商店
description: 建置商店套件，發佈到 Google Play 和 App Store Connect，編寫商店資訊，以及資源包和 Steam depot。
group: 建置與發佈
order: 85
---

## 商店套件

`-channel store`（或 `updates.channel: store`）為各商店建置安裝套件，由商店負責更新，不再生成安裝程式：

| 目標 | 安裝套件 |
| --- | --- |
| macOS | 供 Mac App Store 使用的沙盒 `.pkg` |
| Windows | 供 Microsoft Store 使用的 `.msix`，由商店簽署 |
| Linux | 一個 `.flatpak`，以及供 Flathub 使用的清單 |
| Android | 供 Google Play 使用的 `.aab` App Bundle，用你的上傳金鑰簽署 |

每個商店需要一些設定：

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType，Mac App Store 要求填寫
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # 網路、使用者選擇的檔案和 apple.info 說明的許可權之外的授權
windows:
  store:                               # 按 Partner Center 的“產品標識”填寫
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # 應用使用的裝置，由 Windows 向使用者詢問
linux:
  summary: Says hello                  # 軟體中心顯示的一句話簡介
  license: MIT                         # SPDX 表示式；預設為 LicenseRef-proprietary
  # flatpak_runtime: "51"              # GNOME 執行時的版本
android:
  target_sdk: 36                       # Google Play 要求的 targetSdkVersion
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # Mac App Store 的描述檔案
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # 預設取鑰匙串中描述檔案所屬團隊的安裝器身份
```

- Google Play 要求 API 36，這是預設值。
- 用 `sign.macos_profile` 為 Mac 安裝包簽署。有小工具時，再加一個共用 `apple.app_group` 的 macOS `sign.widgets_profile`。
- `-target macos` 生成一個通用 `.pkg`；`-target android_arm64,android_x64` 生成一個通用 `.aab`。
- 在 Partner Center 上傳 `.msix`，在 Play Console 上傳 `.aab`，或按下文發佈。把 `flatpak/<id>.yml` 提交到 Flathub。

## 發佈到 Google Play

在 Play Console 中給服務賬號發佈權限（[設定](https://developers.google.com/android-publisher/getting_started)），然後：

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- 憑據來自 `NSGO_PLAY_SERVICE_ACCOUNT`（金鑰檔案或其 JSON），否則使用 Google 的應用程式預設憑據，比如 CI 中的 Workload Identity Federation。
- `-track` 是 `internal`、`production` 或封閉測試。
- `-rollout 0.1` 開始分階段發佈：

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

之後不必重新上傳就能管理發佈進度：

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## 商店資訊

把標題、描述、更新說明和截圖放在儲存庫的 `store/` 下：

```text
store/
  listing.yaml              # version: 1、default_locale、app_store 與 google_play 設定
  en-US/
    listing.yaml            # version: 1、title、subtitle、short_description、keywords、URL 與媒體路徑
    description.md          # 完整描述（可選檔案，代替 YAML 中的 description）
    release_notes.md        # 更新說明（可選檔案，代替 YAML 中的 release_notes）
    promotional_text.md     # App Store 宣傳文字（可選檔案）
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

```sh
nsgo publish -store all -dry-run                  # 僅校驗字數限制、語言與媒體檔案，不上傳
nsgo publish -store appstore,play                 # 校驗並上傳至 App Store Connect 與 Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` 檢查長度、語言和媒體檔案，不上傳。App Store Connect 使用 `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID` 和 `NSGO_APP_STORE_ISSUER`，或公證用的金鑰。

### 商店合規

記錄各商店問卷的完成情況；商店建置會提醒你仍為 `false` 的項：

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

請完成 Apple 的[年齡分級](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)、[隱私](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)和[加密](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)問卷、Google 的[資料安全](https://support.google.com/googleplay/android-developer/answer/10787469)和 Steam 的[內容調查](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)。`apple.info.ITSAppUsesNonExemptEncryption` 在建置中回答加密問題。

## App Store Connect

用 App Store 描述檔案為 iOS IPA 簽署，或用安裝器身份為 macOS `.pkg` 簽署，然後上傳：

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

工具會檢查建置號，並報告 TestFlight 的處理結果。每次上傳都要提高 `build_number`。在 App Store Connect 中提交稽核。

須知：

- 每個 Apple 包都帶有隱私清單；`apple.privacy` 新增應用程式自己的宣告。
- 捲動邊緣效果和部分背景模糊使用 Core Animation 的私有 API，與 Apple 自己的控制項相同；App Review 有可能提出異議。
- `apple.multiple_scenes: true` 讓 iPad 使用者開啟應用程式的多個視窗。

## 商店資源套件

大型資源可以與基礎應用程式分開下載，支援 Android 和 iOS：

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` 隨應用程式一起到達；`fast-follow` 緊隨其後。
- 在 goroutine 中用 `mobile.AssetPackReady` 和 `mobile.OpenAssetPackFile` 讀取。
- iOS 需要 Xcode 26、App Group 和 `sign.asset_packs_profile`；把 `.aar` 檔案與 IPA 一起上傳（[Apple 的指南](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)）。

## Steam depot

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

把每個 `dist/<name>-<version>-<target>` 目錄上傳到對應的 depot，由 Steam 負責更新。Linux x64 depot 為 Steam Linux Runtime 附帶 GTK 4；請把 `nsgo-gtk/` 放在啟動器旁邊。本地測試時，設定 `steam: {app_id: 480}`，換成你的 App ID。
