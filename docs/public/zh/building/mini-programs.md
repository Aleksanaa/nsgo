---
title: 小程序
description: 把 Go 应用作为微信、QQ、支付宝和抖音小程序运行，并上传。
group: 构建与发布
order: 89
---

试验性支持。用 Go 写的应用可以作为小程序运行，TSX 应用不行。实时游戏请构建为[小游戏](mini-games.md)。

## 运行

```sh
nsgo dev -target miniprogram_wechat
```

它会在平台的开发者工具中打开应用，保存后自动重新构建。

| 目标 | 开发者工具 |
| --- | --- |
| `miniprogram_wechat` | [微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)，需开启服务端口（设置 → 安全设置） |
| `miniprogram_qq` | [QQ 小程序开发者工具](https://q.qq.com/wiki/tools/devtool/)，限 macOS |
| `miniprogram_alipay` | [支付宝小程序开发者工具](https://opendocs.alipay.com/mini/ide/download)，限 macOS |
| `miniprogram_douyin` | [抖音开发者工具](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)，限 macOS |

在 `nsgo.yaml` 中填写各平台的 AppID。没有时，微信以测试号预览。

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # 放到 2 MB 主包之外的资源
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## 限制

- **每个包 2 MB**：主包以及每个分包各不能超过 2 MB。当模块压缩后超过 2 MB 时，除非在 `nsgo.yaml` 中设置了 `wasm.split: off`，否则 `nsgo build` 会在链接后自动将其拆分到多个分包（`nsgo-app`、`nsgo-app-1`……以及可选的 `nsgo-data-0` 数据块）。可通过 `wasm.mode` 选择模式（默认为 `shared`；当宿主无法跨实例导入可变 WebAssembly 全局变量时使用 `memregs`；或使用 `data` 保留单个 `.wasm` 并将数据外置到分包），并通过 `core.Deferred` / `wasm.chunks` 将较重的页面延迟到按需加载的分包（可选通过 `subpackage:` 与 `miniprogram.subpackages` 合并放置）。用 `miniprogram.subpackages` 按 `resources/` 下的文件、目录或 `path.Match` 模式把大资源移出主包：分包在应用第一次读取其中文件（`Scope.ReadAsset`、图片、视频或打包字体）时加载，设置 `preload: true` 则在应用启动前加载。
- **不可用**：网页视图、自定义原生组件、着色器和 `gpu`。
- **画布**：QQ、支付宝和抖音的画布每次变化都以图片发送，动画会卡顿。微信能实时绘制带动画的画布。
- **只在微信上测试过**。支付宝暂不支持返回、关键帧动画和键盘高度。

## 须知

- 平台的导航栏显示应用的标题。设置 `miniprogram.custom_navigation: true` 后，应用改为占满页面。
- 支付宝和较旧的抖音没有安全随机源，`Env.HasSecureRandom()` 为 false。密钥、令牌请在服务器上生成。
- 要在微信上使用 `Speak`，先在公众平台启用「微信同声传译」插件（`wx069ba97219f66d99`），再设置 `miniprogram.wechat_speech_plugin: "0.3.5"`。

## 预览与上传

只支持微信和抖音，小程序和[小游戏](mini-games.md)都适用。先构建：

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # 本机能否上传？
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # 生成预览二维码
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "新页面"  # 上传送审
```

安装平台的工具，并登录一次：

| 平台 | 安装 | 登录 |
| --- | --- | --- |
| 微信 | `npm i -g miniprogram-ci` | 把 `NSGO_MINIPROGRAM_UPLOAD_KEY` 设为代码上传密钥（公众平台 → 开发设置） |
| 微信，不用密钥 | — | 登录微信开发者工具 |
| 抖音小程序 | `npm i -g tt-ide-cli` | `tma login` |
| 抖音小游戏 | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID 取自 `nsgo.yaml`，`NSGO_MINIPROGRAM_APP_ID` 可以覆盖它。微信拒绝本机 IP 时，错误信息会给出要加入密钥白名单的地址。

## 小程序与小游戏的宿主接口

`miniprogram` 包调用微信和抖音的分享、广告、支付、订阅消息、好友排行和游戏圈按钮。在其他平台上，调用返回 `miniprogram.ErrUnsupported`。

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "挑战第 " + level.Get() + " 关", Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| 接口 | 微信小游戏 | 微信小程序 | 抖音小游戏 | 抖音小程序 |
| --- | --- | --- | --- | --- |
| `LaunchOptions`、`OnShow`、`OnShareRequest`、`ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`、`ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`、`NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`、`RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **分享**：分享菜单分享 `OnShareRequest` 返回的卡片；卡片以它的 `Query` 打开应用，`LaunchOptions` 和 `OnShow` 可以读到。
- **支付**：`RequestPayment` 的字段由应用服务器签名。发货前请在服务器上确认每笔订单。
- **好友排行**：见[小游戏](mini-games.md#好友排行)。
- **判断平台**：`miniprogram.Current()` 告诉应用以小程序还是小游戏运行、在哪个平台上。可以据此隐藏审核不允许的内容，比如指向应用外的链接。
