---
title: 小程序与小游戏
description: 把 Go 应用构建为微信、QQ、支付宝和抖音的小程序与小游戏，预览、上传，并调用宿主接口。
group: 构建与发布
order: 39
---

```sh
nsgo build -target miniprogram_wechat -run
nsgo dev -target miniprogram_alipay
```

每个目标写出对应平台开发者工具的项目，也放在 `dist/releases/miniprogram/<平台>`，`-run` 和 `dev` 会用该工具打开；`dev` 在你保存时重新构建，工具随之刷新：

| 目标 | 平台 | 工具 |
| --- | --- | --- |
| `miniprogram_wechat` | 微信 | [微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)，需开启服务端口（设置 → 安全设置） |
| `miniprogram_qq` | QQ | [QQ 小程序开发者工具](https://q.qq.com/wiki/tools/devtool/)，限 macOS |
| `miniprogram_alipay` | 支付宝 | [支付宝小程序开发者工具](https://opendocs.alipay.com/mini/ide/download)，限 macOS |
| `miniprogram_douyin` | 抖音及字节系其他应用 | [抖音开发者工具](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)，限 macOS |

`miniprogram.appid` 按平台（`wechat`、`qq`、`alipay`、`douyin`）设置小程序的 AppID；没有时微信开发者工具以测试号预览，其他工具会要求填写。微信的 `-run` 和 `dev` 每次重新构建都会通过 CLI 关闭并自动打开项目，因此开发者工具会编译最新文件。此流程已用 2.01.2510290 版开发者工具检查。平台的导航栏显示应用的标题；开启 `custom_navigation` 后应用占满页面，安全区让它避开右上角的胶囊按钮。在微信公众平台启用官方「微信同声传译」插件（`wx069ba97219f66d99`）后，可将 `miniprogram.wechat_speech_plugin` 设为插件版本（例如 `"0.3.5"`），在微信的 `app.json` 中声明该插件以启用 `Speak`。应用读到的是手机的操作系统，`Env.Simulated` 为 true，与网页的 `--nsgo-os` 相同：导航栈的页面显示自己的 `Header`，没有系统标题栏代替它。`crypto/rand` 在应用启动前从平台的安全随机源（`wx.getRandomValues`、`tt.getRandomValues`）取种子。平台没有安全随机源时应用照常启动，但 `crypto/rand` 改由弱熵（时间和 `Math.random`）取种子，`Env.HasSecureRandom()` 返回 false：支付宝没有这样的接口，抖音的沙盒和 2.87.0 以下的抖音基础库也是如此。生成密钥、令牌等机密的应用应检查它，为 false 时改在服务器上生成，或关闭相应功能。QQ、支付宝和抖音尚未在各自的工具中试过；支付宝暂不支持由应用处理返回、关键帧动画和键盘高度。

小程序为试验性支持。小程序只运行 Go 应用，且各平台把应用压缩后的模块限制在 2 MB 以内：基于 `base` 的几个页面的应用放得下，`examples/gallery-miniprogram` 就是一例，用 `ui` 控件的应用暂时放不下，放不下时 `build` 会说明。网页视图（`<web-view>` 必须占满整个页面）、自定义原生组件和着色器（`nsgo_noshader`）在小程序中不可用，会报告 `errors.ErrUnsupported`（`core.CodeUnavailable`）；应用编译着色器或链接 `gpu` 时 `build` 和 `check` 会给出警告，因为这时 `MustCompileWGSL` 和 `MustCompileShader` 会在启动时 panic；应用自带字体文件（`loadFontFace`）、`TintColor` 着色图片、偏离基线的行内视图、文本选区与 `<video>` 视频播放已接入四个平台的模板，但尚未在各平台开发者工具中实测。

在微信上，带动画或每秒重绘多次的画布（`core.Canvas`）每次变化都直接画在页面里属于它自己的画布上；只画一次或偶尔重绘的画布（如图标）仍显示为图片。QQ、支付宝和抖音则把它显示为图片：每次变化都编码成 PNG 发给页面，全屏画布每帧要传几 MB，所以每帧重绘的画布在这些平台上像幻灯片一样一张张播放；`game: true` 的应用以它们为目标时，`build` 和 `dev` 会给出警告。实时游戏请构建为[小游戏](#小游戏)，或构建 `miniprogram_wechat`。

## 预览与上传

`nsgo publish miniprogram` 通过平台自己的命令行工具预览或上传微信、抖音的构建：`minigame_wechat`、`minigame_douyin`、`miniprogram_wechat` 或 `miniprogram_douyin`。它使用 `dist/releases/minigame/<平台>` 或 `dist/releases/miniprogram/<平台>` 中的项目，也可以用构建好的项目目录（含 `project.config.json` 的目录）代替应用目录：

```sh
nsgo build -target minigame_wechat
nsgo publish miniprogram -target minigame_wechat -check
nsgo publish miniprogram -target minigame_wechat -preview qr.png
nsgo publish miniprogram -target minigame_wechat -version 1.2.0 -desc "新关卡"
```

不带 `-preview` 时，它上传 `-version`（`major.minor.patch`，默认为应用的 `version`）和 `-desc`（最多 200 个字符，默认为 `nsgo <version>`），供平台审核。`-preview` 把预览二维码写入 PNG 文件并打印它的 `file://` URL；`-check` 只检查本机能否上传。AppID 取 `NSGO_MINIPROGRAM_APP_ID`，否则取 `build` 为项目确定的 AppID：小程序取 `miniprogram.appid.<平台>`；小游戏取 `minigame.appid.<平台>`，否则取构建出的 `project.config.json` 中保留的 AppID，再否则取 `miniprogram.appid.<平台>` 并给出同样的警告；仍没有时取项目构建时的 AppID；测试号 AppID 不能上传，命令会拒绝。

| 平台 | `PATH` 上的工具 | 登录方式 |
| --- | --- | --- |
| 微信，设置了 `NSGO_MINIPROGRAM_UPLOAD_KEY` | `miniprogram-ci`（`npm install -g miniprogram-ci`） | 微信公众平台（开发管理、开发设置）中的代码上传密钥，PEM 文本或密钥文件的路径 |
| 微信，未设置 | 微信开发者工具的 CLI，需开启服务端口 | 开发者工具的登录 |
| 抖音小游戏 | `tmg`（`npm install -g tt-minigame-ide-cli`） | 在本机执行过一次 `tmg login` |
| 抖音小程序 | `tma`（`npm install -g tt-ide-cli`） | 把 `NSGO_MINIPROGRAM_UPLOAD_KEY` 作为 CLI token，否则用 `tma login` |

使用微信密钥时，`-check` 会预览一个临时项目；如果密钥的 IP 白名单不包括本机，它会给出要添加的地址，每次上传被拒时也会。Node 优先通过 IPv4 解析微信的服务器，因为轮换的临时 IPv6 地址会让白名单中的地址失效。以文本给出的密钥写入一个私有临时文件，命令结束后删除；错误信息不会显示密钥、它的路径或 PEM 内容。不使用微信密钥时，`-check` 询问开发者工具是否已登录；抖音小游戏用 `tmg version` 检查，它需要 `tmg login`；抖音小程序用 `tma check-session` 检查登录，有 token 时只保存 token，因为 `tma` 在使用前无法检查 token。`tmg` 和 `tma` 在某一步失败后仍以成功状态退出，所以命令改为读取它们的输出：工具报告成功才算上传成功，写出了二维码才算预览成功，未登录时会说明要做哪种登录。每一步都有时限：检查 2 分钟，预览 5 分钟，上传 15 分钟。

## 小游戏

```sh
nsgo build -target minigame_wechat -run
nsgo dev -target minigame_douyin
```

`minigame_wechat` 和 `minigame_douyin`（`minigame` 构建两者）把应用作为微信或抖音小游戏而不是小程序运行，写到 `dist/releases/minigame/<平台>`，用该平台小程序的同一个开发者工具以游戏项目打开。小游戏没有页面：每当有变化，Go 就在那一帧把应用的视图画到游戏的屏幕画布上；点按、长按、按下与抬起，以及带惯性、边缘回弹和分页的滚动，都由 Go 从屏幕的触摸中识别。画布直接画在屏幕上，图片用游戏的 `createImage` 加载。向下拉可刷新的滚动视图越过顶部即可刷新，内容上方会画出指示器。布局、出现和样式的过渡动画暂不播放，变化会立即呈现；遮罩、滤镜和背景滤镜暂不绘制。

编译着色器（`core.CompileWGSL`、`core.CompileShader` 及其 `Must` 形式）或链接 `gpu` 的游戏会带着着色器编译器构建，屏幕通过 WebGL 2 绘制：着色器视图、`ShaderEffect`、画布着色器和 `gpu.View` 画在它们在视图中的位置上，遵循裁剪框和不透明度，`Env.SupportsGPU()` 为 true。`build` 根据游戏链接的包而不是实际调用作出判断，因此一个只含未被调用的 `core.CompileShader` 的包也会让游戏走 WebGL 2；`build` 会指出是哪个包和哪个调用。`minigame.webgl: false` 无论游戏链接了什么都保持 2D 屏幕并去掉编译器，此时着色器报告 `errors.ErrUnsupported`，`Must` 形式的编译函数会 panic；`true` 则让不编译着色器的游戏也走 WebGL 2。两者都不用的游戏仍不带编译器，压缩后小 0.4 到 0.5 MB，屏幕以 2D 绘制，省去 WebGL 2 在视图变化的每一帧上传的屏幕大小的纹理。微信在 Android 上从微信 8.0.24 起提供 WebGL 2，在 iOS 上只有高性能模式（iOS 15 及以上，由 `ios_high_performance` 开启）或高性能+模式（iOS 14 及以上）才有；微信说明 iOS 高性能模式下的 WebGL 2 仍有不少问题，请在 iPhone 上验证游戏用到的功能。微信游戏用 WebGL 2 绘制却没有开启 `ios_high_performance` 时，`build` 会给出警告；需要高性能模式的 JIT 而不需要着色器的游戏，可同时设置 `webgl: false`。游戏在屏幕取用 WebGL 2 之前先在单独的画布上试用；没有 WebGL 1 回退，因此在它不可用的宿主上屏幕以 2D 绘制：着色器视图为空，效果直接显示其子视图，`Env.SupportsGPU()` 为 false，`gpu.View` 报告 `gpu.ErrUnsupported`。只有 `gpu.View` 或动画着色器变化的帧沿用上一帧视图的 2D 绘制；视图变化的帧会为两个着色器或 GPU 视图之间的每一段视图上传一张屏幕大小的纹理。过渡、屏幕和导航着色器、背景画面、`gpu.View` 的多重采样和圆角都不绘制，WebGL 上下文丢失后也不会恢复。

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }  # 游戏自己的 AppID，不是小程序的
  orientation: landscape        # portrait（默认）或 landscape
  ios_high_performance: false   # 微信的 iOS 高性能模式，需先在公众平台为游戏开通
  webgl: false                  # 始终以 2D 绘制屏幕、不带着色器编译器；不设置时根据游戏链接的包决定
  subpackages:                  # 移出 4 MB 主包的资源
    - name: shared
      resources: [sprites/chars, audio, ui/title.jpg]   # resources/ 下的文件、目录或 path.Match 模式
      preload: true             # 游戏启动前加载
    - name: chapter1
      resources: ["sprites/monsters/ch1_*", ground/1.jpg]  # 游戏第一次读取其中文件时加载
  friend_ranking: true          # miniprogram 包的 ShowRanking 所用的开放数据域
```

小游戏与小程序分开注册，有自己的 AppID：没有 `minigame.appid` 时，`build` 保留开发者工具写进项目的 AppID，之后才取 `miniprogram.appid` 并给出警告。微信开发者工具不能用 `touristappid` 打开小游戏，所以微信小游戏没有 AppID 时 `build` 会给出警告；游戏有自己的 AppID 之前，可以用[测试号](https://developers.weixin.qq.com/sandbox)的 AppID。模块放在 `nsgo-app` 分包中，Go 启动前加载。应用的资源放在主包的 `resources/`，`minigame.subpackages` 移走的除外，它们放到 `subpackages/<名字>/resources/`：每一项给出分包的名字和它包含的 `resources/` 下的文件、目录或模式，`build` 在 `game.json` 中声明该分包，拒绝被两个分包同时包含的文件和不包含任何文件的条目，并为游戏记下每个资源所在的分包。`preload: true` 的分包与模块一起加载，期间显示 `launch_screen` 配色的进度条；其他分包在游戏第一次通过 `Scope.ReadAsset`、图片、音效、播放器或字体读取其中文件时加载，无论多少处同时读取都只加载一次，加载失败会作为这次读取的错误返回；`Scope.ReadAsset`、音效、播放器和字体在下次读取时重试，未能加载的图片（无论原因）在退避时间过后，下次绘制时重新加载：从 2 秒开始，每连续失败一次加倍，最长 2 分钟；如果它所在的分包已因其他读取加载完成，则立即重新加载；`Scope.ImageSize` 和 `Scope.PrefetchImage` 会立即重新加载它及其分包，因此“重试”按钮不必等待退避时间。`build` 在两个平台上都把主包限制在 4 MB 以内（[微信](https://developers.weixin.qq.com/minigame/dev/guide/base-ability/subPackage/useSubPackage.html)、[抖音](https://developer.open-douyin.com/docs/resource/zh-CN/mini-game/develop/guide/dev-guide/bytedance-mini-game)），整个游戏在微信上不超过 30 MB、在抖音上不超过 20 MB，抖音的每个分包也不超过 20 MB，均在资源分配到各包之后计算；模块放不下时会去掉内联重新构建，仍放不下时 `build` 会指出是哪个包超了，主包超出时还会列出主包中最大的几个资源。为游戏资源分组的工具应在 `nsgo build` 之前把分组写进 `minigame.subpackages`，而不是在构建之后移动文件：主包的大小限制和运行时的资源映射都不允许后者；nsgo-dev/game 目前还没有为小游戏这样做。`ios_high_performance` 设置微信的 `iOSHighPerformance`，在 iOS 上以 JIT 运行 WebAssembly 并提供 WebGL 2，但游戏可用的内存更少，需先在公众平台为该游戏开通此模式。`friend_ranking` 为游戏加上 NSGo 的开放数据域 `nsgo-open/`，并在 `game.json` 的 `openDataContext` 中声明，供 `miniprogram` 包的好友排行使用（[宿主接口](#小程序与小游戏的宿主接口)）；声明后两个平台都禁止对游戏自己的画布调用 `toDataURL` 和 `toTempFilePath`，因此默认关闭。

宿主把胶囊按钮（菜单和关闭）放在屏幕右上角，落在上面的触摸由宿主接收。`Env.SafeArea()` 仍是系统的安全区，背景可以照常铺满屏幕；`miniprogram.MenuButton(cx)` 给出胶囊的范围（以点为单位，core 中为 `Env.MenuButton()`），以跟踪方式读取，屏幕尺寸变化或旋转时随之更新，在其他目标上为零值：按钮和文字应避开它，例如把右上角的按钮移到它的下方或左侧。

音效、播放器和 `audio.NewOutput` 通过宿主的 WebAudioContext 和 InnerAudioContext 播放，一开始就能出声，无需先点按解锁，游戏切到后台时暂停；播放器的字节和 data URL 会先写进用户数据目录再播放。

用户点按或应用聚焦文本框时会打开平台的键盘，正在编辑的文字显示在键盘上方平台自己的输入栏里（密码框的文字也会显示）；键盘的确认按钮按文本框的提交方式提交，键盘收起时文本框失去焦点，框内在文字之后画光标，不画选区。应用字体（`nsgo.Fonts`、`Scope.RegisterFont`）写入游戏的用户数据目录后用游戏的 `loadFont` 加载。振动反馈、剪贴板和打开链接与小程序相同，没有返回键。`Scope.Secrets` 在微信基础库 2.21.3 及以上使用微信的加密存储，在抖音上不可用，因为抖音的存储不提供加密。小游戏收不到主题切换事件，外观保持游戏启动时的样子。

小游戏中可以使用 `net/http`、`fetch` 和 `WebSocket`：NSGo 在 Go 运行的全局对象上，基于平台的 `request` 和 `connectSocket` 提供 `fetch`、`Headers`、`AbortController` 和 `WebSocket`，因此 `http.DefaultClient` 和为浏览器 API 写的代码无需改动即可运行。每个响应都会完整缓冲后再交给 Go 读取。发布版游戏只能访问在公众平台配置为合法域名的请求和 socket 域名（`https` 和 `wss`），访问其他域名会以平台的消息失败，例如 `net/http: fetch() failed: TypeError: request:fail url not in domain list`；开发期间可以在开发者工具中跳过此校验。微信的 `request` 不支持 `PATCH`，这类请求在发出前即失败；`redirect: "manual"` 只在平台支持时才停在重定向处，否则会跟随重定向；`credentials`、`mode` 和 `cache` 会被忽略；微信同时最多打开 5 个 socket。`core.Download` 不可用。

小游戏为试验性支持，小程序缺少的能力小游戏同样缺少。两个平台的开发者工具都还没有实际运行过。`crypto/rand` 的种子与小程序相同：平台有安全随机源时取自它，否则取自弱熵，`Env.HasSecureRandom()` 返回 false。抖音没有为小游戏提供安全随机源的接口文档，因此在真机上确认之前，抖音小游戏可能返回 false。

## 小程序与小游戏的宿主接口

`miniprogram` 包调用微信和抖音小程序、小游戏用于增长和变现的宿主接口：启动参数、分享、托管数据和好友排行、广告、虚拟支付、订阅消息以及游戏圈按钮。只要 `cx.Env().HasMiniProgramAPI` 对相应接口不为 true，每个调用都返回 `miniprogram.ErrUnsupported`（包装了 `errors.ErrUnsupported`）：其他所有目标、QQ 和支付宝，以及平台未为该类应用提供此接口时都是如此。回调都在引擎 goroutine 上执行。

```go
if l, err := miniprogram.LaunchOptions(cx); err == nil {
	level.Set(l.Query["level"]) // 以 Query "level=3" 分享的卡片打开时为 "3"
}
miniprogram.OnShow(cx, func(l miniprogram.Launch) { level.Set(l.Query["level"]) })
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "挑战第 " + level.Get() + " 关", Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(func(err error) { /* 在其他平台上 errors.Is(err, miniprogram.ErrUnsupported) */ })
```

| 接口 | 微信小游戏 | 微信小程序 | 抖音小游戏 | 抖音小程序 |
| --- | --- | --- | --- | --- |
| `LaunchOptions`、`OnShow`、`OnShareRequest`、`ShowShareMenu` | 支持 | 支持 | 支持 | 支持 |
| `Share` | 支持 | — | 支持 | — |
| `ShareTicketInfo` | 支持 | 支持 | — | — |
| `SetCloudStorage` | 支持 | — | 支持 | — |
| `ShowRanking` | 需 `friend_ranking` | — | 需 `friend_ranking` | — |
| `NewRewardedAd`、`NewInterstitialAd` | 支持 | 支持 | 支持 | — |
| `NewBannerAd` | 支持 | — | 支持 | — |
| `RequestPayment`、`RequestSubscribeMessage` | 支持 | 支持 | 支持 | — |
| `NewGameClubButton` | 支持 | — | — | — |

分享菜单分享 `OnShareRequest` 的函数返回的卡片，函数读取的信号变化时重新取卡片；未设置时以平台的标题和图片分享应用。小程序的卡片以其 `Query` 打开应用。在应用请求之前，菜单中的分享项保持平台的默认状态：平台默认不显示时（微信，以及基础库 2.91.0 以下的抖音小程序），应用调用 `ShowShareMenu` 或 `OnShareRequest` 后才显示，`OnShareRequest` 的作用域结束时再次隐藏，除非 `ShowShareMenu` 请求过；抖音小程序从 2.91.0 起在每个页面都显示分享项。`Share` 从游戏自己的按钮打开分享面板；微信不返回结果，所以面板一经请求，`done` 就收到 nil。`ShowShareMenu(cx, true, …)` 让分享到群的卡片在启动参数中带上微信群的 shareTicket，`ShareTicketInfo` 用它取得交给应用服务器解密的数据，`ShowRanking` 也可用它显示该群的排行。

好友排行需要在 `nsgo.yaml` 中设置 `minigame.friend_ranking`，它为游戏加上 NSGo 的开放数据域（[构建](#小游戏)）。`SetCloudStorage` 写入用户的分数，值为 JSON，其中 `wxgame`（微信）或 `ttgame`（抖音）对象含 `score` 和 `update_time`，也可以是一个数字；`ShowRanking` 让开放数据域按该键绘制好友的分数，从高到低，来源为 `miniprogram.RankingImage` 的图片按排行的尺寸显示它：

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

`miniprogram.Current()` 在所有目标上都能告诉应用以什么身份运行：`Kind` 为 `miniprogram.MiniGame`、`miniprogram.MiniProgram` 或 `miniprogram.None`，`Platform` 为宿主应用（`miniprogram.WeChat`、`Douyin`、`QQ` 或 `Alipay`）。它在整次运行中不变，可以据此去掉平台审核不允许的内容，例如微信中指向应用外部的链接：

```go
if miniprogram.Current().Kind == miniprogram.None {
	children = append(children, ui.Button{Text: "隐私政策", OnPress: func() { cx.OpenURL(policyURL, nil) }})
}
```

小程序没有开放数据域，只能通过自己的服务器做好友排行。`RequestPayment` 传入平台自己的字段（由应用服务器签名），与应用内购买一样返回 `core.PurchaseCancelled`、`core.PurchaseFailed` 或 `core.PurchasesUnavailable`；发货前请在服务器上确认每笔订单。广告、游戏圈按钮和排行由宿主绘制在应用上方，应用的截图中不会出现。
