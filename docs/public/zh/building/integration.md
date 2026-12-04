---
title: 系统集成
description: 登录时启动、打开文档和链接、接收分享、在快速查看中预览文件，以及轻 App（App Clip）。
group: 构建与发布
order: 32
---

## 登录时启动

`desktop.SetLaunchAtLogin(cx, on)` 通过平台的登录机制登记应用，`desktop.LaunchAtLogin(cx, done)` 读取状态。当前工具构建的 MSIX 会自动声明一个默认禁用的启动任务；启用时遵循用户在“启动应用”中的开关和管理员策略。普通 Windows 和 Linux 安装仍使用 Run 注册表项和 XDG 自启动文件，macOS 使用应用包的原生登录服务。

Flatpak 请求 Background portal，可能出现授权提示，无需开放宿主配置目录。随后读取状态会等待原生响应。该 portal 没有只读的自启动状态查询接口：Flatpak 只能返回本次运行中最后一次确认的结果，收到响应前为 false，无法获知应用外的改动，也无法在下次运行时恢复状态。

由外部工具打包的 Snap 需要在应用上声明自启动文件名：

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo 把该文件写到 `$SNAP_USER_DATA/.config/autostart`，由 snapd 通过应用的包装命令启动。`desktop.LaunchedAtLogin(cx)` 在应用构建前区分登录启动，也能识别 MSIX 的 StartupTask 激活。

## 文件类型

`file_types` 登记应用能打开的文档：macOS 上从访达、程序坞和“打开方式”打开，Windows 上通过 Windows 安装程序或 MSIX 出现在资源管理器的“打开方式”里，Linux 上通过 Debian、Arch、AppImage 和 Flatpak 包的桌面项登记，iOS 上通过“打开方式”导入：

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # 默认为 <id>.<第一个扩展名>；用别人的 ID 则导入该类型
    # icon: assets/Flow.icns       # macOS 文档图标；也可用正方形 PNG
    # role: viewer                 # 默认为 editor
    # conforms: [public.json]      # 默认为 public.data
    # mime: [application/json]     # 已有的 MIME 类型；省略时 Linux 自行推断
```

Windows 安装程序把应用加进“打开方式”，不替换用户的默认程序，并在升级和卸载时移除自己的登记。Linux 用固定的表查出常见扩展名的 MIME 类型；应用自有类型中表里没有的扩展名得到 `application/x-<类型 ID>` 和一份共享 MIME-info 定义。`mime` 改用已有的类型；导入的类型若有表里没有的扩展名，必须写它。只运行 AppImage 不会登记任何东西，要由桌面集成工具安装它的桌面项和定义。

应用用 `desktop.OnOpenFiles` 接收这些文件，在 Windows 和 Linux 上也包括应用运行时再次启动所带的文件，在 iOS 上包括场景收到的文档。启动应用时带来的文件会等到第一个处理函数注册：

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

在 Windows 和 Linux 上，无论是首次启动还是应用运行时再次启动，NSGo 都会先移除自己的标志，再扫描第一个 `--` 之前的参数，只把指向现有普通文件的路径（包括本地 `file:` URL）以绝对路径交给处理函数。默认扫描不解析应用的子命令或标志，所以 `app -- editor scene.flow` 中的两个参数都不会被当作文件打开。

如果需要区分文档、子命令和标志的值，可以向 `nsgo.Run` 传入 `nsgo.LaunchFiles(parse)`。解析函数收到第一个 `--` 之前的参数，不含可执行文件名和 NSGo 自己的标志，其中的本地 `file:` URL 已转换为路径；在 Linux 上，其中的链接也会传给它。它返回文件路径，相对路径由 NSGo 在发起启动的进程中按其工作目录解析为绝对路径，再交给正在运行的实例。返回 `nil` 可让本次启动不打开文件；传入 `nsgo.LaunchFiles(nil)` 可完全禁用命令行文件打开，包括系统的“打开方式”，以及在 Windows 和 Linux 上选中最近使用的文件，因为这两者都会带着文件路径重新启动应用。`--` 之后的链接仍会交给 `OnOpenLinks`；在 Windows 上，由链接触发的启动不会打开文件，也不会调用解析函数。

iOS 把普通文档导入为应用自有的临时文件，保留原来的文件名。读取文件提供程序时会在 UI 线程之外协调访问，并在处理函数执行前结束安全作用域。要长期保留，请把导入文件移到 `cx.DataDir()`；编辑只影响副本。iOS 使用应用的文档图标，`icon` 只用于 macOS。App Clip 和 tvOS 包不登记文档类型。文件不会混入 `OnOpenLinks`。

`desktop.AddRecentFile(cx, path)` 记录用户打开过的文档：macOS 上列进程序坞菜单和“文件 › 打开最近使用”，Windows 上列进跳转列表的“最近”，Linux 上记录到桌面的最近使用文件。选中后同样交给这个处理函数。`desktop.ClearRecentFiles` 清除应用自己的登记，Linux 上保留其他应用对同一文件的记录，也遵循 GTK 的历史记录设置。

`desktop.SetDockMenu(cx, items)` 设置应用图标上的操作：macOS 的程序坞菜单、Windows 的跳转列表任务，以及 Linux 的 Ubuntu dock、Plasma 和 Dash to Dock 支持的 quicklist。Linux 需要安装与应用 `id` 匹配的桌面项，支持子菜单、分隔线、勾选和禁用项。菜单属于设置它的作用域；应用各窗口中最后一次设置的菜单生效。

## 链接

`url_schemes` 让应用拥有自己的链接，例如 `myapp://settings`，可以从浏览器、其他应用或 `open`、`start`、`xdg-open` 命令打开它。macOS、iOS 和 Android 应用、Windows 的安装程序和 MSIX 包，以及 Linux 的桌面项（Debian、Arch、AppImage 和 Flatpak 包都带着它）会注册这些链接，卸载时一并移除。

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # 完整应用的 HTTPS 主机
```

应用用 `desktop.OnOpenLinks` 接收这些链接，运行中也能收到：在 Windows 和 Linux 上，第二次启动会把链接交给正在运行的应用后退出。启动应用时带来的链接会等到第一个处理函数注册。任何人都能构造这样的链接，而且在 Windows 和 Linux 上，应用启动时带的任何 URL 都会交给处理函数，所以先检查 scheme，并在链接改变任何东西之前征得用户确认：

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

在 iOS 和 Android 上，应用用 `mobile.OnOpenLinks` 接收启动时和运行中打开的链接。在 iOS 模拟器上可以用 `xcrun simctl openurl booted myapp://settings` 打开，在 Android 上可以用 `adb shell am start -a android.intent.action.VIEW -d myapp://settings` 打开。测试里用 `app.OpenLinks("myapp://settings")` 送入链接。

为 iOS 通用链接声明 `app_links: [links.example.com]`。每项是明确的 DNS 主机名，不包含协议、路径、端口、IP 地址或通配符；名称统一为小写，拒绝重复。工具把 `applinks:<host>` 写入完整应用的 Associated Domains entitlement，包括由 Xcode 自动签名的构建；IPA 的描述文件必须授予它。轻 App 继续使用 `app_clip.domains` 对应的独立 `appclips:` 声明。

每个主机必须在 `https://<host>/.well-known/apple-app-site-association` 提供包含完整应用标识的关联文件；仅配置包元数据不能授权通用链接。[Apple 的关联要求](https://developer.apple.com/documentation/xcode/supporting-associated-domains)介绍服务端配置。模拟器的临时签名不包含受限 developer entitlement，因此 delegate 测试不能证明服务端关联已验证。

在 iOS 上，`mobile.OpenedURL(cx)` 响应式返回最近的轻 App 调用、通用链接或自定义 scheme URL，初始值在根组件挂载前就可读取。自定义 scheme 仍交给 `mobile.OnOpenLinks`，处理函数执行时调用 URL 已更新。文件仍走 `OnOpenFiles`，不会替换调用 URL。Android/Web 的调用链接支持由 #1475 单独跟踪。

## Android App Links

`app_links` 声明哪些 HTTPS 主机的链接可以打开完整 Android 应用：

```yaml
app_links: [example.com, shop.example.com]
```

APK 和 App Bundle 为每个主机声明带有 `autoVerify` 的可浏览 `ACTION_VIEW` 过滤器。只填写 DNS 主机名，不带协议、路径、端口、通配符或 IP 地址。在 `https://<host>/.well-known/assetlinks.json` 提供应用包名和签名证书指纹，Android 验证关联后才把链接交给应用；工具不会发布关联文件，配置方式见 [Android 验证指南](https://developer.android.com/training/app-links/verify-applinks)。嵌入式 Android 宿主自行声明过滤器，并把接受的链接交给它的 `NsgoView`。

`mobile.OpenedURL(cx)` 在根组件第一次运行前就能读到调用链接，另一个链接打开运行中的应用时也会变化；`mobile.OnOpenLinks` 仍会收到每个接受的链接。整页 Web 应用通过 `mobile.OpenedURL` 读取当前页面地址，包括浏览器历史和片段变化；嵌入其他页面的应用不读取宿主页面的地址。还需要由应用写入地址时，使用 [`cx.AppURL`](../addresses.md)。

## 接收 Android 分享

在 `nsgo.yaml` 中声明应用可以从 Android 分享面板接收的 MIME 类型：

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK 和 App Bundle 都会为单项和多项分享注册这些类型。用 [`mobile.OnShared`](../services.md#打开链接与文件) 接收每次分享。

## 接收 iOS 分享

用 UTI 声明分享扩展接收的类型，将网址和文本放在宽泛的文件类型之前：

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # share_open_app: true  # 保存分享后打开应用；需要 url_schemes
  # app_group: group.com.example.app  # 默认为 group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

工具将 Go 实现的 `<id>.share` 扩展打包进应用。真机运行时由 Xcode 为应用和扩展签名并注册 App Group；构建 IPA 时，`sign.profile` 与 `sign.share_profile` 必须为两者授予同一个 App Group。App Clip、tvOS 和 watchOS 不包含分享扩展。

扩展在把每批最多 128 项、512 MiB 的文件复制到 App Group 时显示应用的图标和名称，然后提示已保存、打开应用即可继续，或说明失败原因，再关闭分享面板。这些文字是 `github.com/nsgo-dev/nsgo/mobile/locales` 的 `shareSaved`、`shareFailed`、`shareTooLarge`、`shareDone` 和 `shareCancel`，按应用目录中最符合用户语言的那种显示；应用的目录可以在这个导入路径下[提供](../localization.md#nsgo-自己的文案)它们，用 `{app}` 表示应用名。`mobile.OnShared` 在应用处于活动状态或用户下次打开时接收这些批次；在交付之前，应用或扩展退出不会丢失批次。iOS 没有支持 Share 扩展自动启动或切到主应用的公开 API，因此此流程不会自动打开应用。

`apple.share_open_app: true` 仍会打开它：分享保存后，扩展用 [`url_schemes`](#链接) 的第一个打开 `<scheme>://nsgo-share`，代替确认提示；只有应用没有打开时才显示确认提示。应用在变为活动状态时通过 `mobile.OnShared` 收到分享，并通过 `mobile.OnOpenLinks` 和 `mobile.OpenedURL` 收到这个链接，可凭主机名 `nsgo-share` 把它与应用自己的链接区分开。扩展通过响应链调用 `UIApplication` 的 `openURL:options:completionHandler:`，这不在 Apple 为扩展公开的 API 之内：App Review 可能因此拒绝应用，将来的 iOS 也可能让它失效，届时会重新显示确认提示。默认关闭。

## 轻 App（App Clip）

轻 App 是 iOS 应用中的一小部分，用户从链接、App Clip 码或 NFC 标签打开它，无需安装应用。`app_clip` 把它编进 iOS 包，它有自己的 main 包，只链接自己显示的内容：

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

轻 App 用 `mobile.OpenedURL` 读取打开它的链接，再从另一个链接打开时它随之变化；`mobile.IsAppClip` 说明代码是否作为轻 App 运行。系统下载的轻 App 最大 15 MB，iOS 17 起只从链接打开时最大 100 MB，超出时 `build` 会拒绝；链接 `ui` 的轻 App 约 11 MB。`dev -target ios_simulator -clip https://example.com/order?table=12` 在模拟器中单独运行轻 App，如同从该链接打开；`-target ios` 则在 iPhone 上运行，并打印该链接的二维码：在“设置 → 开发者 → Local Experiences”中登记链接后，用相机扫码。如果开发符号使轻 App 超出二维码调用的大小限制，请使用 `-release`。Apple 只为 Apple Developer Program 的团队签名轻 App，个人团队不行。

`dev -target ios` 和 `build -run -target ios` 也会把轻 App 保留在完整应用中：Xcode 用独立目标签名轻 App，在签名应用前将它嵌入。自动签名需要 Xcode 中已登录的付费团队账号，并为应用和轻 App 各自提供描述文件。上架 App Store 时需要为 `<id>` 开启 App Clips，用 `sign.clip_profile` 为轻 App 签名，并在这些域名上提供 apple-app-site-association 文件。仓库中的 `examples/appclip` 是一个咖啡馆，它的轻 App 在桌边点单。

要把订单等本地数据交给完整应用，在 `app_clip` 之外显式设置应用组：

```yaml
apple:
  app_group: group.dev.example.hello
```

轻 App 和完整应用随后通过应用组容器共享 `cx.DataDir()` 和 `cx.Storage()`。完整应用启动时可读取轻 App 写入的数据目录文件和键值记录；`cx.LogsDir()` 跟随数据目录，两者的缓存仍各自独立。Xcode 签名为两个目标声明该应用组；使用描述文件时，为两个 App ID 启用同一组，并在 `sign.profile` 和 `sign.clip_profile` 中授予它。缺少授权会拒绝签名，无法访问容器则停止启动。宿主显式指定的数据目录仍优先。

未设置 `apple.app_group` 时，两者各自使用沙盒存储。启用该设置不会迁移此前保存在沙盒中的数据，仅有小组件的应用也保持原有存储位置。共享密钥应保存在钥匙串中，不要放入明文存储。咖啡馆示例会持久保存轻 App 的订单，并在完整应用中显示。

在轻 App 中由用户主动触发 `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)`，可请求 StoreKit 推荐它对应的完整应用。`AppClipOverlayBottomRaised` 为底栏留出空间。返回的函数关闭该请求；作用域清理也会关闭它，旧请求不会关闭新请求。在原生 iOS 轻 App 之外调用不产生效果。App Store 决定能否加载和显示推荐，因此这个调用不报告推荐已显示或应用已安装。轻 App 的任务应在不安装完整应用时也能完成。[Apple 的浮层说明](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## 小组件与实时活动

`build` 和 `dev` 会用 Xcode 的 Swift 编译器把绘制应用的小组件和实时活动的扩展编进 macOS 和 iOS 包，不需要单独的步骤。在 iOS 上，应用与小组件共享一个 App Group：用 `-run` 装到 iPhone 时，Xcode 会为两者签名并注册它；打 IPA 时需要为 `<id>` 和 `<id>.widgets` 都开启它，并用 `sign.widgets_profile` 为扩展签名。Android 独立 APK 和 AAB 会根据 `widgets` 包含 App Widget 提供程序与资源，由预编译的 Java 运行时绘制时间线，应用构建无需 SDK 或 Java 编译器。Android 16 把实时活动显示为 Live Update，不需要扩展。[小组件](../widgets.md)和[实时活动](../live-activities.md)介绍它们的配置和 API。
