---
title: nsgo.yaml
description: 每次构建都读取的项目文件：目标、构建参数与标签、最低系统版本、图标和启动画面。
group: 构建与发布
order: 31
---

`nsgo` 会拒绝此文件中的未知键，包括各配置段中拼写错误的键。`apple.info` 和 `macos.entitlements` 等自由格式映射仍可使用平台专属的键。

使用 Go 编写的工具可以通过 `github.com/nsgo-dev/nsgo/project` 以与 `nsgo build` 一致的模式、校验和默认值读取 `nsgo.yaml`：`project.Load(dir)` 将文件严格解码为 `*project.Config`，相对 `dir` 解析 `Build.Output`（默认为 `dist`）等路径，且不发起任何网络或 Git 调用；`(*project.Config).Channel()` 返回实际生效的分发渠道（`updates.channel`，未设置且配置了 `updates.key` 时为 `direct`，否则为 `none`）。

```yaml
name: Hello
id: dev.example.hello   # 应用的 ID；省略时为 dev.nsgo. 加上 name 中的字母和数字
version: 0.1.0
build_number: 1         # CFBundleVersion 和 Android 的 versionCode；省略时由 version 推出
# copyright: © 2026 Example  # Windows 可执行文件的详细信息和安装程序，以及 macOS 的“关于”面板
# appearance: dark      # 无论系统设置如何，都使用 light 或 dark
# i18n: { dir: locales, source: en, coverage: warn }  # coverage: off 关闭依赖文案的翻译覆盖率警告
icon:
  apple: assets/AppIcon.icon  # macOS、iOS 和 watchOS，或仅用于 macOS 的 .icns
  windows: assets/IconWindows.png  # 可选的 Windows 图标
  linux: assets/IconLinux.png      # 可选的 Linux 图标
  png: assets/Icon.png        # 其他所有目标
  tvos: assets/AppIconTV.brandassets  # Apple TV 的分层图标和顶部横幅，或一张宽图
  watchos: assets/AppIconWatch.icon   # Apple Watch 自己的图标，按圆形绘制，或一张方图
  android:
    png: assets/IconAndroid.png  # 可选位图，也可不配置自适应层
    foreground: assets/IconForeground.png  # Android 自适应图标：432 像素，标志放在中央 264 像素内
    background: "#1F1F1F"                 # 颜色或方形 PNG
    monochrome: assets/IconMonochrome.png  # 可选：Android 13 主题图标着色的形状
dev:
  target: native        # native、web、ios、ios_simulator、tvos、tvos_simulator、watchos、watchos_simulator、android、harmonyos、miniprogram_<平台> 或 minigame_<平台>
  hot_reload: true      # false 时只构建一次，不监听文件
  # icon: { png: assets/Icon-dev.png }  # 在 dev 构建中替换 icon 的文件；默认取 assets/*-dev.*
build:
  output: dist
  tags: []              # 应用每次构建、测试和检查都使用的 Go 构建标签，例如 timetzdata
  release_tags: [release]  # 发布构建额外使用的 Go 构建标签
  ldflags: []           # 应用自己的链接器参数，例如 -X main.releaseDate=2026-11-17
  open: false           # true 时构建后打开输出目录
  installers: true      # false 时不生成磁盘映像、Windows 安装程序和 Linux 软件包
  # skip_installers: [macos]  # 不生成所列桌面系统的安装程序
  jobs: 0               # 同时构建的目标数；0 为 CPU 数的一半，1 为逐个构建
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # 「通过 Apple 登录」的授权，用于 iOS、tvOS 和 Mac App Store 构建
# apple: { purchases: true }  # App 内购买所经由的 StoreKit 库，放进 macOS、iOS 和 tvOS 包
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # 向 PrivacyInfo.xcprivacy 添加应用使用的 API 和跟踪声明
# apple: { requires_full_screen: false }  # 让 iPad 在分屏、侧拉和台前调度中运行 App，支持全部四种方向
# apple: { orientations: [portrait, landscape_left] }  # 全屏 App 在 iPad 上支持的方向
# apple: { multiple_scenes: true }  # 允许在 iPad 上打开 App 的多个窗口，每个窗口显示主视图并有各自的状态
# apple: { info: { UIBackgroundModes: [audio] } }  # iOS 画中画的后台播放模式
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # 运行时所需之外的清单权限
# android: { recording: true }  # microphone.RecordWAV 录音所用的麦克风服务，连同 RECORD_AUDIO、前台服务权限和 POST_NOTIFICATIONS；从 Android 13 起 RecordWAV 会一并申请后者以显示录音通知，用户拒绝时照常录音
# android: { background_downloads: true }  # cx.Download 使用的 dataSync 前台服务
# android: { data_sync: true }  # mobile.StartDataSync 使用的通用 dataSync 前台服务
# android: { background_motion: true }  # 显式启用限时运动 shortService，流还需通知标题
# android: { loopback_cleartext: true }  # 允许 APK 和 App Bundle 通过明文 HTTP 访问回环地址
# windows: { command_line: true }  # 添加 <name>.com 控制台伴侣，把参数和标准流转给 <name>.exe；store 构建不含
# windows: { publisher: Example Ltd }  # Windows 可执行文件的详细信息、安装程序和卸载项显示的发布者；省略时为 windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # Linux 软件包的维护者，省略时为应用名
# linux: { categories: [Office, Dictionary] }  # 应用桌面入口的 freedesktop 菜单分类，至少有一个 Office、Utility、Game 这样的主分类，否则菜单把它归到“其他”；自定义分类以 X- 开头
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # .deb 和 Arch 软件包在 GTK 4 和 WebKitGTK 6 之外还依赖和推荐的包，按 dpkg 或 pacman 的写法填写
# release: { github: me/hello }  # 安装脚本和自动更新从其 Releases 安装的 GitHub 仓库，省略时取 Git 远程 origin 的；tag_prefix 默认为 v
# updates: { key: <公钥> }  # 应用按平台和渠道更新的方式，见“自动更新”
# store: { dir: store }     # 商店列表目录（按语言存放的 YAML 和 Markdown）
# registries: { "@acme": https://nsgo.acme.example/registry.yaml, "@team": tools/registry.yaml }  # 供 nsgo add @名称/条目 使用的自定义注册表
# plugins: { github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx: { limits: default } }  # go.mod 声明的、加入 build、dev、check 和 test 的工具及其设置：见“插件”
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # 小程序的设置
# minigame: { appid: { wechat: wx0123456789abcdef }, orientation: landscape, ios_high_performance: false, webgl: false, subpackages: [{ name: levels, resources: [levels], preload: false }] }  # 小游戏的设置
```

## 目标

只写操作系统名的目标表示它的全部架构（`windows` 即 `windows_arm64` 和 `windows_x64`；`android` 仅表示 `android_arm64`，因 x86_64 构建需要 NDK），可用于 `targets`、`nsgo build -target` 和 `nsgo check -target`。需要写入或检查 `targets` 的工具可以通过 `github.com/nsgo-dev/nsgo/targets` 共用工具自己的目标表：`targets.Names()` 列出所有可接受的名字，`targets.Expand` 按 `nsgo build` 的方式展开 `all`、`tui`、`miniprogram`、`minigame` 和裸操作系统名。`macos_universal` 不在 `macos` 和 `all` 之内：它构建 macOS 的两种架构并合成一个应用（库和小组件也一并合成）。Steam 渠道使用合成后的应用包。安装器构建会生成一个磁盘映像，直接分发渠道还会生成一份 Sparkle feed。`nsgo test -target` 也接受测试实际运行的那个架构的名字：桌面系统是本机的架构，Android 是 `arm64`。所以在 x64 的 Windows 机器上 `windows_x64` 即 `windows` 目标；目标不在其上运行的架构会被拒绝，并提示应使用的名字。

## 参数、标签与链接器参数

命令行参数会替换同名的值，例如 `-target`、`-version` 或 `-output`；`-h` 列出全部参数。

`build.ldflags` 是应用自己的链接器参数，每一项按 go build 的 `-ldflags` 的写法书写，例如 `-X main.releaseDate=2026-11-17` 或 `-X 'main.channel=beta builds'`。链接应用的每次构建都会使用它们：`dev` 及其每次重新加载、`build`（包括 `-embed`）和 `test`（包括 `-target`），覆盖所有目标。`build` 和 `test` 的 `-ldflags` 会追加到其后而不是替换它们，需要多个值时可以重复使用。它们排在工具自己的 `-X` 参数之前，而链接器以同一变量的最后一个值为准，因此 `core.App` 中的名称、ID 和版本始终取自 `nsgo.yaml`。工具会给 go 传入自己的 `-ldflags`，它会替换 `GOFLAGS` 中的 `-ldflags`，所以链接器参数应写在这里；无窗口 `test` 中写在目录之后的 `-ldflags` 属于 go test，会替换它们全部。

工具为应用运行的每个 go 命令都使用 `build.tags`：`dev` 及其每次重新加载、`build`（包括 `-embed`）、`test`（包括 `-target`）和 `check`，覆盖所有目标。NSGo 自己的标签（例如 `dev` 中的 `nsgodev`、目标测试中的 `nsgotest`）会加在它们之后，`GOFLAGS` 中 `-tags` 的标签也会合并进来，而不是被替换；`GOFLAGS` 的其余选项照常生效。

`build.release_tags` 在 `nsgo build -release`（也可同时使用 `-embed`）以及 `store` 或 `steam` 渠道构建时追加到 `build.tags`；渠道可通过 `-channel` 或 `updates.channel` 指定。不使用这些渠道的普通构建、`nsgo dev`（即使指定 `-release`）和 `nsgo test` 都不会追加这些标签。`nsgo check` 会针对本机或每个指定目标分别运行两次 `go vet`，一次使用额外标签，一次不使用。两个列表都要求每项只写一个 Go 构建标签。

发布 Go 应用产物时不会重新构建。直接分发请先运行 `nsgo build -release`；商店分发请先使用相应渠道构建。

每个构建在启动时还接受 NSGo 自己的参数，例如 `--nsgo-fps`（[运行与调试](../debugging.md#所有构建都接受的参数)）。在 `nsgo dev` 中，Command/Control+R 可从所有打开的窗口重新加载；当应用函数仍有其他窗口运行时，主视图关闭后也仍然可用。

## 最低系统版本

`apple.info.LSMinimumSystemVersion` 提高 macOS 包的最低系统版本，`apple.info.MinimumOSVersion` 则提高所选 iOS、tvOS 或 watchOS 包的最低版本。用带引号的版本字符串，如 `"14.2"`、`"18.0"`，包含一到三个数字部分。运行时最低要求是 macOS 13.0（Go 1.27）、iOS 15.0、tvOS 17.0、watchOS 26.0；低于要求或格式错误会报错。移动平台共用的键必须满足每个所选目标，轻 App 仍用自己的 `app_clip.minimum`。这些值用于包元数据、图标编译、签名项目和应用链接；嵌入式 iOS 框架也采用它们，Mac Catalyst 至少为 16.0，以满足 Go 的 macOS 13 要求。

## 图标

`icon.windows` 与 `icon.linux` 分别指定用于应用包、安装程序和商店图标的正方形 PNG。默认读取 `assets/IconWindows.png`、`assets/IconLinux.png`，再回退到 `icon.png`；`dev.icon` 接受相同设置和带 `-dev` 的默认文件。`icon.android.png` 独立指定 Android 位图，也可以不配置自适应层。其他目标仍使用共享的 `icon.png` 回退。

macOS 上的 Icon Composer `.icon` 需要 Xcode 26 或更新版本。使用较旧的 Xcode 时，NSGo 优先使用同名的 `.icns`，再回退到所选的 `icon.png`（`dev` 有 `Icon-dev.png` 时使用它），并提示分层图标不可用。

Apple TV 的图标不是方形，而是一张分层卡片：`tvos` 取 Xcode 的 `.brandassets`（其中的 `App Icon` 堆栈和顶部横幅），或一张如 1280×768 的宽图，工具用它的边缘色铺底、让图铺满卡片，并居中生成顶部横幅；两者都没有时，`png` 按卡片高度的四分之三居中。Apple Watch 会把图标裁成圆形，所以 `watchos` 取按 watchOS 圆形绘制的 `.icon` 或一张方图；没有它时依次用 `apple` 和 `png`。两者与 `apple`、`png` 一样默认取 `assets/AppIconTV.*` 和 `assets/AppIconWatch.*`。

在 Android 上，`icon.android.foreground` 与 `background` 让启动图标成为自适应图标，启动器按自己的形状裁剪、按需移动它，而不是把 `png` 缩小放在启动器自己的底板上。每个图层是 108 dp 的方形，PNG 缩放到 432 像素；启动器显示中央 72 dp（288 像素），并用一个可能裁到中央 66 dp（264 像素）以外任何部分的形状遮罩它，所以标志要放在这个圆内，背景铺满整个方形。`background` 是一张 PNG，或 `"#1F1F1F"` 这样的颜色。`monochrome` 是一个只看透明度的形状，用户打开主题图标时，Android 13 及以后的版本给它着色；没有它时，图标在那里保持原色。安装包仍保留 `icon.android.png`（没有时用 `icon.png`）作为普通位图图标，但 Android 9（NSGo 支持的最低版本）及以后的启动器都会选用自适应图标；没有 `png` 时，工具用前景叠在背景上画出它。不配置自适应层时，启动器显示 Android 位图，没有时用共享的 `png`。

## Android 上的明文 HTTP

`android.uses_cleartext_traffic: true` 让独立 APK 或 App Bundle 通过清单标志和网络安全策略允许任意主机的明文 HTTP；两项设置同时为 true 时，它优先。仅允许回环地址时用 `android.loopback_cleartext: true` 允许 APK 或 App Bundle 通过明文 HTTP 访问 `localhost`、`127.0.0.1` 和 `::1`，例如播放应用自己的本地服务器提供的视频。该网络安全策略禁止访问其他主机时使用明文。嵌入 AAR 时，在宿主应用中配置 Android 网络安全策略。

## Android 原生类

在应用的 `nsgo.yaml` 中列出预编译的 Android 类，即可通过 `core.Native` 使用自定义 View。

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

相对路径以 `nsgo.yaml` 所在目录为基准。每个路径指向一个 `.dex` 文件，或一个包含 D8 输出的 JAR，其中 `classes.dex`、`classes2.dex` 等文件位于归档根目录。准备这些文件时，给 D8 传入 `--min-api 28`。有了预编译文件，NSGo 在 arm64 目标上只用 Go 就能构建 APK 或 Android App Bundle。Android 开发会话会在所列文件发生变化时重新构建。嵌入式 AAR 所用的 Java 依赖由宿主的 Android 构建提供。[D8 文档](https://developer.android.com/tools/d8)

[Android 原生示例](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) 注册了一个带公开 `Context` 构造函数的类，并通过 Go 属性配置它。
