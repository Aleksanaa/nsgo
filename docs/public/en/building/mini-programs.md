---
title: Mini programs
description: Run Go apps as WeChat, QQ, Alipay and Douyin mini programs, and upload them.
group: Build and release
order: 89
---

Experimental. A Go app, not a TSX one, runs as a mini program. For real-time games, build a [mini game](mini-games.md).

## Run

```sh
nsgo dev -target miniprogram_wechat
```

This opens the app in the platform's developer tool and rebuilds it on save.

| Target | Developer tool |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), with the service port on (Settings → Security) |
| `miniprogram_qq` | [QQ's developer tool](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Douyin's developer tool](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Set each platform's AppID in `nsgo.yaml`. Without one, WeChat previews with a tourist AppID.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # resources kept out of the 2 MB main package
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Limits

- **2 MB per package.** The main package and each subpackage must each fit in 2 MB. When a module exceeds 2 MB compressed, `nsgo build` automatically splits it after linking across subpackages (`nsgo-app`, `nsgo-app-1`, … and optional `nsgo-data-0` blobs) unless `wasm.split: off` is set in `nsgo.yaml`. Use `wasm.mode` (`shared` by default, `memregs` when a host cannot import mutable WebAssembly globals across instances, or `data` to keep a single `.wasm` with externalized data subpackages) and `core.Deferred` / `wasm.chunks` to defer heavy screens into on-demand subpackages (optionally co-located with `miniprogram.subpackages` via `subpackage:`). Move big resources into `miniprogram.subpackages` by file, folder or `path.Match` pattern under `resources/`: a subpackage loads the first time the app reads one of its files (`Scope.ReadAsset`, images, videos or bundled fonts), or before the app starts with `preload: true`.
- **Unavailable**: web views, custom native components, shaders and `gpu`.
- **Canvases**: QQ, Alipay and Douyin send a canvas as a picture each time it changes, so animation stutters. WeChat draws animated canvases live.
- **Tested on WeChat only.** On Alipay, going back, keyframes and the keyboard's height do not work yet.

## Good to know

- The platform's navigation bar shows the app's title. `miniprogram.custom_navigation: true` lets the app fill the page instead.
- Alipay and older Douyin have no secure random source, so `Env.HasSecureRandom()` is false there. Make keys and tokens on your server.
- For `Speak` on WeChat, enable the WechatSI plugin (`wx069ba97219f66d99`) in the MP console and set `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Preview and upload

WeChat and Douyin only, for mini programs and [mini games](mini-games.md). Build first:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Install the platform's tool and sign in once:

| Platform | Install | Sign in |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Set `NSGO_MINIPROGRAM_UPLOAD_KEY` to the code upload key (MP console → Development settings) |
| WeChat, without a key | — | Log in to WeChat DevTools |
| Douyin mini programs | `npm i -g tt-ide-cli` | `tma login` |
| Douyin mini games | `npm i -g tt-minigame-ide-cli` | `tmg login` |

The AppID comes from `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` overrides it. If WeChat refuses this machine's IP, the error names the address to add to the key's allowlist.

## Mini program and mini game host APIs

Package `miniprogram` reaches WeChat's and Douyin's sharing, ads, payments, subscribe messages, friend ranking and game club button. Elsewhere, its calls return `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | WeChat game | WeChat program | Douyin game | Douyin program |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Sharing**: the share menu shares the card `OnShareRequest` returns, and the card opens the app with its `Query`, which `LaunchOptions` and `OnShow` read.
- **Payments**: the app's server signs `RequestPayment`'s fields. Confirm each order on the server before delivering it. In headless tests with `core.MiniProgramPayment` enabled in the environment, set `nsgotest.App.MiniProgramPayment` and inspect `nsgotest.App.MiniProgramPayments`.
- **Friend ranking**: see [mini games](mini-games.md#friend-ranking).
- **Platform checks**: `miniprogram.Current()` says whether the app runs as a mini program or a mini game, and on which platform. Use it to hide what review refuses, such as links out of the app.
