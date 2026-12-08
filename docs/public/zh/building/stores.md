---
title: 应用商店
description: 构建商店包，发布到 Google Play 和 App Store Connect，编写商店信息，以及资源包和 Steam depot。
group: 构建与发布
order: 85
---

## 商店包

`-channel store`（或 `updates.channel: store`）为各商店构建安装包，由商店负责更新，不再生成安装程序：

| 目标 | 安装包 |
| --- | --- |
| macOS | 供 Mac App Store 使用的沙盒 `.pkg` |
| Windows | 供 Microsoft Store 使用的 `.msix`，由商店签名 |
| Linux | 一个 `.flatpak`，以及供 Flathub 使用的清单 |
| Android | 供 Google Play 使用的 `.aab` App Bundle，用你的上传密钥签名 |

每个商店需要一些设置：

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType，Mac App Store 要求填写
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # 网络、用户选择的文件和 apple.info 说明的权限之外的授权
windows:
  store:                               # 按 Partner Center 的“产品标识”填写
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # 应用使用的设备，由 Windows 向用户询问
linux:
  summary: Says hello                  # 软件中心显示的一句话简介
  license: MIT                         # SPDX 表达式；默认为 LicenseRef-proprietary
  # flatpak_runtime: "51"              # GNOME 运行时的版本
android:
  target_sdk: 36                       # Google Play 要求的 targetSdkVersion
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # Mac App Store 的描述文件
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # 默认取钥匙串中描述文件所属团队的安装器身份
```

- Google Play 要求 API 36，这是默认值。
- 用 `sign.macos_profile` 为 Mac 安装包签名。有小组件时，再加一个共用 `apple.app_group` 的 macOS `sign.widgets_profile`。
- `-target macos` 生成一个通用 `.pkg`；`-target android_arm64,android_x64` 生成一个通用 `.aab`。
- 在 Partner Center 上传 `.msix`，在 Play Console 上传 `.aab`，或按下文发布。把 `flatpak/<id>.yml` 提交到 Flathub。

## 发布到 Google Play

在 Play Console 中给服务账号发布权限（[设置](https://developers.google.com/android-publisher/getting_started)），然后：

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- 凭据来自 `NSGO_PLAY_SERVICE_ACCOUNT`（密钥文件或其 JSON），否则使用 Google 的应用默认凭据，比如 CI 中的 Workload Identity Federation。
- `-track` 是 `internal`、`production` 或封闭测试。
- `-rollout 0.1` 开始分阶段发布：

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

之后不必重新上传就能管理发布进度：

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

不必重新上传即可在一次编辑中把已有版本提升到另一个轨道：

```sh
nsgo publish promote -from internal -to production -rollout 0.1
nsgo publish promote -from internal -to production -rollout 0.1 -listings store
nsgo publish promote -from internal -to production -rollout 0.1 -replace-staged
nsgo publish promote -from internal -to production -rollout 0.1 -dry-run
```

提升操作会把源轨道当前活跃发布（版本号、更新说明、发布名称与应用内更新优先级）复制到目标轨道，或通过 `-listings` 替换为本地化的更新说明。若源轨道没有活跃发布、目标轨道已包含该版本号，或目标轨道存在分阶段发布且未指定 `-replace-staged`，会在提交前拒绝并删除该编辑。

## 商店信息

把标题、描述、更新说明和截图放在仓库的 `store/` 下：

```text
store/
  listing.yaml              # version: 1、default_locale、app_store 与 google_play 设置
  data_safety.csv           # Google Play 数据安全 CSV 导出文件（可选）
  en-US/
    listing.yaml            # version: 1、title、subtitle、short_description、keywords、URL 与媒体路径
    description.md          # 完整描述（可选文件，代替 YAML 中的 description）
    release_notes.md        # 更新说明（可选文件，代替 YAML 中的 release_notes）
    promotional_text.md     # App Store 宣传文本（可选文件）
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

```sh
nsgo publish -store all -dry-run                  # 仅校验字数限制、语言、媒体与数据安全 CSV，不上传
nsgo publish -store appstore,play                 # 校验并上传至 App Store Connect 与 Google Play
nsgo publish -store play -track production -version-code 10400
nsgo publish -data-safety store/data_safety.csv   # 仅校验并上传 Google Play 数据安全 CSV
```

`-dry-run` 检查长度、语言、媒体文件和 Google Play 数据安全 CSV，不上传。App Store Connect 使用 `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID` 和 `NSGO_APP_STORE_ISSUER`，或公证用的密钥。

### Google Play 数据安全

从 Play Console 导出数据安全问卷 CSV，放在 `store/data_safety.csv`，或在 `store/listing.yaml` 中设置 `google_play.data_safety`、在 `nsgo.yaml` 中设置 `store.data_safety`，或通过 `-data-safety FILE` 指定。`nsgo publish -target android`、`nsgo publish -store play` 和 `nsgo publish -data-safety FILE` 会在发出任何请求前校验 CSV，通过 Google Play 的 `applications.dataSafety` 接口上传 `safetyLabels`，并在文件未改动时跳过重复上传。当前文件上传后，商店构建不再提示 `compliance.google_play.data_safety`。

### 商店合规

记录各商店问卷的完成情况；商店构建会提醒你仍为 `false` 的项：

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

请完成 Apple 的[年龄分级](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)、[隐私](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)和[加密](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)问卷、Google 的[数据安全](https://support.google.com/googleplay/android-developer/answer/10787469)和 Steam 的[内容调查](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)。`apple.info.ITSAppUsesNonExemptEncryption` 在构建中回答加密问题。

## App Store Connect

用 App Store 描述文件为 iOS IPA 签名，或用安装器身份为 macOS `.pkg` 签名，然后上传：

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

工具会检查构建号，并报告 TestFlight 的处理结果。每次上传都要提高 `build_number`。在 App Store Connect 中提交审核。

App Review 通过后，可以在任意操作系统上手动发布版本或控制 7 天分阶段发布（1%、2%、5%、10%、20%、50%、100%）：

```sh
nsgo publish -store appstore -phased-release              # 或在 store/listing.yaml 中设置 app_store.phased_release: true
nsgo publish appstore release                             # 发布处于 PENDING_DEVELOPER_RELEASE 状态的版本
nsgo publish appstore phased-release status               # 查看版本状态、发布天数与百分比
nsgo publish appstore phased-release enable               # 在发布前开启分阶段发布
nsgo publish appstore phased-release pause                # 暂停进行中的分阶段发布
nsgo publish appstore phased-release resume               # 恢复已暂停的分阶段发布
nsgo publish appstore phased-release complete             # 立即向 100% 用户发布
nsgo publish appstore phased-release disable              # 在发布前关闭尚未开始的分阶段发布
```

每条命令会从 `nsgo.yaml` 与可选的 `store/listing.yaml` 解析 bundle ID、平台与版本（可用 `-platform`、`-version`、`-bundle-id`、`-app-id` 或 `-listings` 覆盖），并在写入前拒绝 App Store Connect 不允许的状态操作。

须知：

- 每个 Apple 包都带有隐私清单；`apple.privacy` 添加应用自己的声明。
- 滚动边缘效果和部分背景模糊使用 Core Animation 的私有 API，与 Apple 自己的控件相同；App Review 有可能提出异议。
- `apple.multiple_scenes: true` 让 iPad 用户打开应用的多个窗口。

## 商店资源包

大型资源可以与基础应用分开下载，支持 Android 和 iOS：

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` 随应用一起到达；`fast-follow` 紧随其后。
- 在 goroutine 中用 `mobile.AssetPackReady` 和 `mobile.OpenAssetPackFile` 读取。
- iOS 需要 Xcode 26、App Group 和 `sign.asset_packs_profile`；把 `.aar` 文件与 IPA 一起上传（[Apple 的指南](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)）。

## Steam depot

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

把每个 `dist/<name>-<version>-<target>` 目录上传到对应的 depot，由 Steam 负责更新。Linux x64 depot 为 Steam Linux Runtime 附带 GTK 4；请把 `nsgo-gtk/` 放在启动器旁边。本地测试时，设置 `steam: {app_id: 480}`，换成你的 App ID。
