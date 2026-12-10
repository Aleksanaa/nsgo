---
title: 小程式
description: 把 Go 應用程式作為微信、QQ、支付寶和抖音小程式執行，並上傳。
group: 建置與發佈
order: 89
---

試驗性支援。用 Go 寫的應用程式可以作為小程式執行，TSX 應用程式不行。即時遊戲請建置為[小遊戲](mini-games.md)。

## 執行

```sh
nsgo dev -target miniprogram_wechat
```

它會在平台的開發者工具中開啟應用程式，儲存後自動重新建置。

| 目標 | 開發者工具 |
| --- | --- |
| `miniprogram_wechat` | [微信開發者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)，需開啟服務埠（設定 → 安全設定） |
| `miniprogram_qq` | [QQ 小程式開發者工具](https://q.qq.com/wiki/tools/devtool/)，限 macOS |
| `miniprogram_alipay` | [支付寶小程式開發者工具](https://opendocs.alipay.com/mini/ide/download)，限 macOS |
| `miniprogram_douyin` | [抖音開發者工具](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)，限 macOS |

在 `nsgo.yaml` 中填寫各平台的 AppID。沒有時，微信以測試號預覽。

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # 放到 2 MB 主包之外的資源
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## 限制

- **每個套件 2 MB**：主包以及每個分包各不能超過 2 MB。當模組壓縮後超過 2 MB 時，除非在 `nsgo.yaml` 中設定了 `wasm.split: off`，否則 `nsgo build` 會在連結後自動將其拆分到多個分包（`nsgo-app`、`nsgo-app-1`……以及可選的 `nsgo-data-0` 資料塊）。可透過 `wasm.mode` 選擇模式（預設為 `shared`；當宿主無法跨實例匯入可變 WebAssembly 全域變數時使用 `memregs`；或使用 `data` 保留單個 `.wasm` 並將資料外置到分包），並透過 `core.Deferred` / `wasm.chunks` 將較重的頁面延遲到按需載入的分包（可選透過 `subpackage:` 與 `miniprogram.subpackages` 合併放置）。用 `miniprogram.subpackages` 按 `resources/` 下的檔案、目錄或 `path.Match` 模式把大資源移出主包：分包在應用程式第一次讀取其中檔案（`Scope.ReadAsset`、圖片、影片或打包字體）時載入，設定 `preload: true` 則在應用程式啟動前載入。
- **不可用**：網頁檢視、自定義原生元件、著色器和 `gpu`。
- **畫布**：QQ、支付寶和抖音的畫布每次變化都以圖片傳送，動畫會卡頓。微信能即時繪製帶動畫的畫布。
- **只在微信上測試過**。支付寶暫不支援返回、關鍵幀動畫和鍵盤高度。

## 須知

- 平台的導覽欄顯示應用程式的標題。設定 `miniprogram.custom_navigation: true` 後，應用程式改為佔滿頁面。
- 支付寶和較舊的抖音沒有安全隨機源，`Env.HasSecureRandom()` 為 false。金鑰、令牌請在伺服器上生成。
- 要在微信上使用 `Speak`，先在公眾平台啟用「微信同聲傳譯」外掛（`wx069ba97219f66d99`），再設定 `miniprogram.wechat_speech_plugin: "0.3.5"`。

## 預覽與上傳

只支援微信和抖音，小程式和[小遊戲](mini-games.md)都適用。先建置：

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # 本機能否上傳？
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # 生成預覽二維碼
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "新頁面"  # 上傳送審
```

安裝平台的工具，並登入一次：

| 平台 | 安裝 | 登入 |
| --- | --- | --- |
| 微信 | `npm i -g miniprogram-ci` | 把 `NSGO_MINIPROGRAM_UPLOAD_KEY` 設為程式碼上傳金鑰（公眾平台 → 開發設定） |
| 微信，不用金鑰 | — | 登入微信開發者工具 |
| 抖音小程式 | `npm i -g tt-ide-cli` | `tma login` |
| 抖音小遊戲 | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID 取自 `nsgo.yaml`，`NSGO_MINIPROGRAM_APP_ID` 可以覆蓋它。微信拒絕本機 IP 時，錯誤資訊會給出要加入金鑰白名單的地址。

## 小程式與小遊戲的宿主介面

`miniprogram` 包呼叫微信和抖音的分享、廣告、支付、訂閱訊息、好友排行和遊戲圈按鈕。在其他平台上，呼叫返回 `miniprogram.ErrUnsupported`。

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "挑戰第 " + level.Get() + " 關", Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| 介面 | 微信小遊戲 | 微信小程式 | 抖音小遊戲 | 抖音小程式 |
| --- | --- | --- | --- | --- |
| `LaunchOptions`、`OnShow`、`OnShareRequest`、`ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`、`ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`、`NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`、`RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **分享**：分享選單分享 `OnShareRequest` 返回的卡片；卡片以它的 `Query` 開啟應用程式，`LaunchOptions` 和 `OnShow` 可以讀到。
- **支付**：`RequestPayment` 的欄位由應用程式伺服器簽署。發貨前請在伺服器上確認每筆訂單。
- **好友排行**：見[小遊戲](mini-games.md#好友排行)。
- **判斷平台**：`miniprogram.Current()` 告訴應用程式以小程式還是小遊戲執行、在哪個平台上。可以據此隱藏稽核不允許的內容，比如指向應用程式外的連結。
