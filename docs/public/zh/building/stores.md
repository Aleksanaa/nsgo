---
title: 应用商店
description: 构建商店包，发布到 Google Play 和 App Store Connect，编写商店列表，分发资源包和 Steam depot。
group: 构建与发布
order: 35
---

`-channel store` 或 `updates.channel: store` 为各商店构建桌面和 Android 目标，由商店负责更新，不再生成安装程序和安装脚本：

| 目标 | 商店包 |
| --- | --- |
| macOS | 用于 Mac App Store 的 `<name>-<version>-macos-<arch>.pkg`：应用运行在 App Sandbox 中，用描述文件对应的身份签名，再用团队的安装器身份打包 |
| Windows | 用于 Microsoft Store 的 `<name>-<version>-windows-<arch>.msix`，发布时由商店签名 |
| Linux | 可直接安装的 `<name>-<version>-linux-<arch>.flatpak`，另带含 AppStream 元数据的 `.tar.gz` 和 `flatpak/<id>.yml`，供 Flathub 或 flatpak-builder 在 GNOME 运行时上构建 |
| Android | 用于 Google Play 的 App Bundle `<name>-<version>-android-<arch>.aab`，用上传密钥 `sign.keystore` 签名 |

MSIX 从各语言目录的 `appName` 读取显示名称，缺少匹配时回退到源语言；开始菜单、任务栏和商店图标包含 100%、125%、150%、200% 和 400% 版本。工具直接在 macOS 上生成资源索引，无需 Windows SDK。

在商店渠道，`-target macos` 选择两种 macOS 架构，和 `-target macos_universal` 一样，生成一份 `<name>-<version>-macos-universal.pkg`。使用 `-target android_arm64,android_x64` 生成一份包含 `arm64-v8a` 和 `x86_64` 的 `<name>-<version>-android-universal.aab`。构建 x86_64 需要 Android NDK。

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

未设置 `android.target_sdk` 时，运行时以 API 36 为目标。[Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) 自 2026 年 8 月 31 日起要求新移动应用和更新以 API 36 为最低目标。低于 API 36 时，Android App Bundle 构建失败，独立 APK 构建发出警告后继续。

没有小组件且未设置 `sign.macos_profile` 时，Mac 包不签名：它能在你的 Mac 上以沙盒方式运行，可用来测试沙盒，但无法上传。沙盒中的应用只能访问自己的容器、网络和用户选择的文件。带小组件的 store 构建需要 `<id>` 的 `sign.macos_profile`，以及 `<id>.widgets` 的 macOS `sign.widgets_profile`；两者必须属于同一团队，并授予 `apple.app_group`（默认 `group.<id>`）。应用与扩展都使用这个共享容器，不添加主目录例外。`-installers=false` 保留沙盒和 profile 签名，仅省略 `.pkg` 及安装器身份。用 Transporter 上传 `.pkg`，在 Partner Center 上传 `.msix`，在 Play Console 上传 `.aab`；Release 中有了清单引用的归档后，把 `flatpak/<id>.yml` 提交到 Flathub，也可以用 `flatpak-builder` 在本地构建。用 `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak` 安装 bundle；需已安装匹配的 GNOME 运行时，或在配置的远程仓库中可取得它。构建以 Go 写出 bundle，无需 Linux 工具链。商店包在未提供图标时使用透明图标，未设置 `linux.categories` 时归入 Utility。商店之外安装 MSIX 时，用 [`sign.certificate`](signing.md#为-windows-包签名) 签名；证书主题必须与 `windows.store.publisher` 一致，接收设备也必须信任证书。不配置签名时，由商店为上传的包签名。

## 发布到 Google Play

启用 Google Play Developer API，并在 Play Console › 用户和权限 中授予服务账号（或用户账号）发布此应用的权限。[Google Play API 设置](https://developers.google.com/android-publisher/getting_started)

`nsgo publish` 按以下顺序向 Google Play 进行身份验证：

1. **`NSGO_PLAY_SERVICE_ACCOUNT`**（设置时优先）：服务账号的 JSON 密钥内容或密钥文件路径。
2. **Application Default Credentials (ADC)**（未设置 `NSGO_PLAY_SERVICE_ACCOUNT` 时自动回退，使用 `https://www.googleapis.com/auth/androidpublisher` 作用域）：
   - **本地开发（无需密钥文件）**：运行 `gcloud auth application-default login --impersonate-service-account=<服务账号>` 模拟发布服务账号（需在 Google Cloud 中向你的账号授予该服务账号的 `roles/iam.serviceAccountTokenCreator` 角色；gcloud 默认 OAuth 客户端不能直接请求 `androidpublisher` 作用域，因此推荐使用服务账号模拟）。
   - **GitHub Actions 与 CI（无需密钥文件）**：通过 `google-github-actions/auth` 配置工作负载身份联合（Workload Identity Federation），它会自动生成 `external_account` 配置并设置 `GOOGLE_APPLICATION_CREDENTIALS`。
   - **其他 Google Cloud 环境**：`GOOGLE_APPLICATION_CREDENTIALS`、gcloud ADC 文件，或 GCE/Cloud Run 元数据服务器。

命令会输出所用凭据的类型和账号邮箱（绝不包含任何密钥）；当 Google Play 返回 HTTP 401 或 403 时，错误信息会指明被拒绝的身份，并提示在 Play Console › 用户和权限 中为其授予应用权限。

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

命令在 `build.output/releases` 中查找当前项目版本的 App Bundle。有多个构建时，在参数后传入 `.aab` 路径以选定文件。轨道填写 `internal`、`production` 或封闭测试的轨道 ID。命令从包中读取包名和版本代码，确认版本代码高于该轨道上的所有版本后，再上传包并提交发布。

不传 `-rollout` 时，新版本会面向该轨道的所有用户发布；生产轨道会明确提示这是 100% 全量发布。要先向 10% 的用户发布，并让其余用户继续使用上一已完成发布的版本：

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

发布名称和 Play 应用内更新优先级（0 至 5 的整数）均可省略。如果项目有[商店列表](#商店列表)，命令会在同一次编辑中将各语言的 Play 更新说明附到新上传的版本。直接传入 `.aab` 文件时，用 `-listings DIR` 指定更新说明的来源。命令不会上传其他商店列表元数据。

在项目目录中管理分阶段发布，无需再次上传 App Bundle：

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

发布比例必须大于 0 且小于 1。`increase` 只能提高当前比例，不能降低。`halt` 停止向新用户分发，`resume` 按此前的比例恢复分发，`complete` 将正在进行的发布扩展到 100%。已暂停的发布须先恢复，再提高比例或完成。这些操作要求轨道上恰好有一个分阶段发布。此前的更新被拒绝后，如果 Play 要求暂缓送审，请传入 `-changes-not-sent-for-review`，再到 Play Console › 发布概览中将已提交的更改送审。

## 商店列表

商店元数据（标题、副标题、简介、完整描述、关键词、更新说明、链接、截图和预览视频）以纯文本 YAML 和 Markdown 存放在仓库的 `store/` 目录中（可在 `nsgo.yaml` 中用 `store.dir` 修改）：

```text
store/
  listing.yaml              # version: 1、default_locale、app_store 与 google_play 设置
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

顶层和各语言的 `listing.yaml` 都必须包含 `version: 1` 并拒绝未知字段。规范的语言目录名（例如 `zh-Hans`）会自动映射到各商店的语言代码（App Store Connect 使用 `zh-Hans`，Google Play 使用 `zh-CN`），也可用 `app_store.locale` 或 `google_play.locale` 单独覆盖。

```sh
nsgo publish -store all -dry-run                  # 仅校验字数限制、语言与媒体文件，不上传
nsgo publish -store appstore,play                 # 校验并上传至 App Store Connect 与 Google Play
nsgo publish -store play -track production -version-code 10400
```

仅上传商店列表时，`-track`（或 `google_play.track`）还会更新该轨道的 Play 更新说明。如果轨道上有多个发布，必须用 `-version-code` 唯一指定目标。不指定版本代码时，轨道上只有一个发布就更新该发布；空轨道只会生成一份带更新说明的草稿，不会直接发布。用 `-changes-not-sent-for-review` 提交 Play 列表编辑而不送审。

校验会在读取凭据或发起任何 HTTP 请求之前完成，检查必填项、语言代码、URL 协议、媒体文件及数量（App Store 每种显示类型最多 10 张截图、3 段预览；Google Play 每种图片类型最多 8 张截图）以及字符上限（App Store：标题 30、副标题 30、关键词 100、宣传文本 170、描述 4000、更新说明 4000；Google Play：标题 30、简短描述 80、完整描述 4000、更新说明 500）。

上传凭据来自环境变量或 Google Application Default Credentials：App Store Connect 读取 `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID` 和 `NSGO_APP_STORE_ISSUER`（未设置时回退到公证密钥 `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID` 和 `NSGO_NOTARY_ISSUER`）；Google Play 优先读取 `NSGO_PLAY_SERVICE_ACCOUNT`（服务账号 JSON 文件路径或 JSON 文本），未设置时回退到 Application Default Credentials（`gcloud auth application-default login --impersonate-service-account=…`、`GOOGLE_APPLICATION_CREDENTIALS`、工作负载身份联合或 GCE 元数据）。

### 商店合规

可以在 `nsgo.yaml` 中记录各项发布问卷的进度。

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

完成问卷后将对应条目标记为 `true`。匹配的 `-channel store` 或 `-channel steam` 构建会提醒你处理仍为 `false` 的条目。无需在 YAML 中跟踪的条目可以省略。

- 在 App Store Connect 填写[年龄分级问卷](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)和[应用隐私信息](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)。
- 根据 Apple 的[加密出口合规问卷](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)，将应用的回答以 YAML 布尔值写入 `apple.info.ITSAppUsesNonExemptEncryption`。如果 Apple 提供批准代码，将其以字符串写入 `apple.info.ITSEncryptionExportComplianceCode`。也可以在上传时回答问卷并省略这些键。Apple 商店构建会检查这些键的类型和包内隐私清单的结构。
- 在 Play Console 填写[数据安全表单](https://support.google.com/googleplay/android-developer/answer/10787469)。仅通过内部测试轨道分发的应用可免填。
- 在提交游戏审核前，在 Steamworks 填写[内容调查](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)。

在 macOS 和 iOS 上，滚动视图的边缘效果（`Scroll.EdgeEffects`）、macOS 上没有指定 `IOS.BackdropMaterial` 的背景模糊 `Blur`，以及背景颜色滤镜（单独使用，或与没有指定 `IOS.BackdropMaterial` 的模糊组合使用）像 AppKit 和 UIKit 自己的材质与边缘效果一样，通过 Core Animation 的私有 `CABackdropLayer` 和 `CAFilter` 绘制，因为没有公开 API 能按半径模糊、让模糊程度在视图上渐变或对背景应用颜色矩阵。App Store 审核可能拒绝使用私有 API 的应用：NSGo 只在带边缘栏的滚动视图和这些背景滤镜中调用它们，但每个 macOS 和 iOS 构建都包含它们的名称。

`build` 写出的每个 Apple 包，即应用、它的小组件扩展、App Clip 和 Apple Watch 应用，以及 `-dynamic` 的 `-embed` 框架，都带有隐私清单 `PrivacyInfo.xcprivacy`，声明 NSGo 和 Go 运行时用到的需要理由的 API：用户默认设置（`CA92.1`）、文件时间戳（`C617.1`）和系统启动时间（`35F9.1`）。`apple.privacy` 添加应用自己的声明：`accessed_apis` 给出每个类别的理由，另有 `tracking`、`tracking_domains` 和 `collected_data`，后者的条目按 Apple 的命名写成 `NSPrivacyCollectedDataTypes` 的条目；`resources/` 中的 `PrivacyInfo.xcprivacy` 会与这些声明合并，而不是被替换。

iOS、tvOS 和 watchOS 的设备构建会在应用及其扩展中写入 App Store Connect 检查的 SDK 与 Xcode 元数据，并加入 `UIRequiredDeviceCapabilities: [arm64]`。模拟器构建不会写入这些仅设备条目；`apple.info` 中显式设置的值优先。`apple.multiple_scenes: true` 会在 iOS 应用的场景清单中将 `UIApplicationSupportsMultipleScenes` 设为 true，默认值为 false：此后用户可以在 iPad 上打开 App 的多个窗口，每个窗口都重新显示 App 的主视图，拥有各自的状态，同时共享 App 的信号和存储，直到用户关闭该窗口。

## Steam depot

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

可设定 `updates.channel: steam` 作为默认渠道。请选择 macOS、Windows 和 Linux 目标。将各个 `dist/<name>-<version>-<target>` 目录分别上传到对应的 Steam depot，并将 macOS 的应用包、Windows 和 Linux arm64 的可执行文件或 Linux x64 的 `steam-launch.sh` 设为启动选项。Steam 负责更新。产物不包含安装器、自更新程序或 `steam_appid.txt`。

Linux x64 depot 内含 Steam Linux Runtime 3.0 和 4.0 所需的 GTK 4 及其依赖，启动脚本仅在系统没有 GTK 4.14 或更新版本时使用它们。请把 `nsgo-gtk/` 与启动脚本放在同一目录：其中的 `licenses/` 收录这些库的许可证、构建所用的源码和构建脚本，这是 LGPL 对 GLib、Pango 和 GTK 的要求。Linux arm64 需要运行环境提供 GTK 4。

要在 Steam 客户端之外本地测试，在 `nsgo.yaml` 中设定 `steam: {app_id: 480}`，将 480 换成你的 Steamworks App ID。`nsgo dev` 会将 ID 写入原生构建目录内的 `steam_appid.txt`，并从该目录启动应用。[Steamworks API](https://partner.steamgames.com/doc/api/steam_api)、[SteamPipe](https://partner.steamgames.com/doc/sdk/uploading)。
