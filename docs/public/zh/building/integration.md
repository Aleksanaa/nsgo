---
title: 系统集成
description: 登录时启动、打开文档和链接、接收分享、QuickLook 预览和轻 App。
group: 构建与发布
order: 82
---

## 登录时启动

`desktop.SetLaunchAtLogin(cx, on)` 让应用在登录时启动，`desktop.LaunchAtLogin(cx, done)` 读取这个设置。`desktop.LaunchedAtLogin(cx)` 说明这次启动是否来自登录，便于隐藏启动。Flatpak 会通过 portal 询问用户。Snap 需要自己声明自启动文件：

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

## 文件类型

`file_types` 注册应用能打开的文档，支持 macOS、Windows、Linux 和 iOS：

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # 默认为 <id>.<第一个扩展名>；用别人的 ID 则导入该类型
    # icon: assets/Flow.icns       # macOS 文档图标；也可用正方形 PNG
    # role: viewer                 # 默认为 editor
    # conforms: [public.json]      # 默认为 public.data
    # mime: [application/json]     # 已有的 MIME 类型；省略时 Linux 自行推断
  # - name: Project Folder
  #   folders: true                # 支持打开文件夹（macOS 注册 Alternate 级别的 public.folder；Linux 添加 inode/directory）
```

应用通过 `desktop.OnOpenFiles` 接收它们，应用已在运行时也一样：

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

- 在 Windows 和 Linux 上，启动参数中的文件路径会被打开；`nsgo.LaunchFiles(parse)` 让命令行应用自己决定哪些参数是文件。
- iOS 会把文档复制成临时文件；要保留请移到 `cx.DataDir()`。
- `desktop.AddRecentFile` 加入"最近打开"和跳转列表。若应用以文件夹作为项目单位，请在 `file_types` 中声明 `folders: true`，让 macOS 在"最近打开"与程序坞菜单中保留文件夹（`LSHandlerRank: Alternate`，不会抢占访达默认打开方式）并在 Linux 的桌面条目中加入 `inode/directory`；Linux 的 `GtkRecentManager` 本身支持记录文件夹，而 Windows 跳转列表仅对注册了文件夹关联的应用显示文件夹。
- `desktop.SetDockMenu` 设置程序坞或任务栏图标上的操作。

## 链接

`url_schemes` 给应用自己的链接，比如 `myapp://settings`：

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # 完整应用的 HTTPS 主机
```

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

- 在手机上用 `mobile.OnOpenLinks`。
- 任何人都能构造这样的链接：请检查它，并在它改变任何东西之前询问用户。
- 用 `xcrun simctl openurl booted myapp://settings` 或 `adb shell am start -a android.intent.action.VIEW -d myapp://settings` 试一试，测试中用 `app.OpenLinks`。
- `app_links` 列出 iOS 通用链接的 HTTPS 主机。每个主机必须提供指明该应用的 `apple-app-site-association` 文件（[Apple 的指南](https://developer.apple.com/documentation/xcode/supporting-associated-domains)）。
- `mobile.OpenedURL(cx)` 读取打开应用的链接。

## Android App Links

同样的 `app_links` 让 HTTPS 链接在 Android 应用中打开：

```yaml
app_links: [example.com, shop.example.com]
```

每个主机需要提供 `/.well-known/assetlinks.json`，写明应用 ID 和证书指纹（[Android 的指南](https://developer.android.com/training/app-links/verify-applinks)）。

## 接收 Android 分享

列出应用从分享面板接受的类型，再用 [`mobile.OnShared`](../services.md#打开链接与文件) 接收：

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

## 接收 iOS 分享

`build` 会添加一个分享扩展，保存分享的内容，应用下次打开时用 `mobile.OnShared` 接收：

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # share_open_app: true  # 保存分享后打开应用；需要 url_schemes
  # app_group: group.com.example.app  # 默认为 group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

- 打包 IPA 时，在描述文件中给 `<id>` 和 `<id>.share` 同一个 App Group。
- iOS 不允许分享扩展打开它的应用。`share_open_app: true` 通过一条未公开的途径做到，App Review 可能拒绝。
- 扩展的文字可以[翻译](../localization.md#nsgo-自己的文案)。

## QuickLook 预览

在 macOS 上，访达可以用 NSGo 视图预览应用的文档并生成缩略图：

```yaml
quicklook:
  main: ./cmd/quicklook      # Go main package calling nsgo.RunQuickLook
  # id: dev.example.app.quicklook  # <id>.quicklook by default
  # types: [dev.example.app.doc]   # defaults to all UTIs declared in file_types
quicklook_thumbnail:
  main: ./cmd/thumbnail      # Go main package calling nsgo.RunQuickLookThumbnail
  # id: dev.example.app.thumbnail  # <id>.thumbnail by default
  # types: [dev.example.app.doc]   # defaults to all UTIs declared in file_types
```

预览的包调用 `nsgo.RunQuickLook(Preview)`，得到文件路径；缩略图的包调用 `nsgo.RunQuickLookThumbnail(Thumbnail)`，得到路径和尺寸。两者都在沙盒中运行，只能读取那个文件。缩略图不能绘制 GPU 视图、视频或网页。

## 轻 App（App Clip）

轻 App 是 iOS 应用的一小部分，从链接、二维码或 NFC 标签运行，无需安装：

```yaml
app_clip:
  main: ./clip              # 轻 App 的 main 包，默认为应用自己的
  domains: [example.com]    # 哪些域名的链接打开它
  # name: Hello Clip        # 默认为 "<name> Clip"
  # id: dev.example.hello.Clip  # 默认为 <id>.Clip
  # minimum: "17.0"         # 默认 16.0；17.0 在只从链接打开时允许 100 MB
  # notifications: true     # 请求一天内的通知
  # location: true          # 让轻 App 确认打开它的位置
```

- `mobile.OpenedURL` 读取打开它的链接；`mobile.IsAppClip` 说明代码是否作为轻 App 运行。
- 轻 App 最大 15 MB（iOS 17 起只由链接打开时为 100 MB）；使用 `ui` 的轻 App 约 11 MB。
- `nsgo dev -target ios_simulator -clip https://example.com/order?table=12` 单独运行它。
- 轻 App 需要付费的 Apple 开发者团队。上架 App Store 时用 `sign.clip_profile` 签名。
- `mobile.ShowAppClipOverlay` 推荐完整应用。

要把数据交给完整应用，共用一个 App Group；两者会使用同样的 `cx.DataDir()` 和 `cx.Storage()`：

```yaml
apple:
  app_group: group.dev.example.hello
```

见 `examples/appclip`。

## 小组件与实时活动

`build` 和 `dev` 用 Xcode 的 Swift 编译器编译小组件扩展。打包 IPA 时，给 `<id>` 和 `<id>.widgets` 同一个 App Group，并用 `sign.widgets_profile` 为扩展签名。Android 无需额外设置。见[小组件](../widgets.md)和[实时活动](../live-activities.md)。
