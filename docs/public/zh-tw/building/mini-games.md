---
title: 小遊戲
description: 把 Go 遊戲作為微信和抖音小遊戲執行。
group: 建置與發佈
order: 90
---

試驗性支援。小遊戲沒有頁面：Go 把整個應用程式畫在一塊畫布上，適合即時遊戲。兩個平台的開發者工具都還沒有實際執行過。

## 執行

```sh
nsgo dev -target minigame_wechat
```

抖音用 `minigame_douyin`，`minigame` 同時建置兩者。它會在平台的開發者工具中開啟遊戲。上傳方式與[小程式](mini-programs.md#預覽與上傳)相同。

## 配置

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # 或 portrait（預設）
  subpackages:                # 放到 4 MB 主包之外的資源
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

小遊戲有自己的 AppID，不是小程式的。微信開發者工具沒有 AppID 時打不開小遊戲，可以先用[測試號](https://developers.weixin.qq.com/sandbox)的 AppID。

## 支援什麼

- 點按、長按，以及帶慣性和回彈的捲動
- 畫布、圖片、使用平台鍵盤的文字欄位、聲音、字型、振動反饋、剪貼簿和連結
- `net/http`、`fetch` 和 `WebSocket`

暫不支援：過渡動畫（變化會立即呈現）、遮罩和濾鏡、返回鍵、主題切換、`core.Download`，以及抖音上的 `Scope.Secrets`。

## 避開膠囊按鈕

宿主的選單和關閉按鈕蓋在螢幕右上角，並接收那裡的觸控。把你的按鈕放在 `miniprogram.MenuButton(cx)` 給出的範圍之外。

## 大小

主包最多 4 MB，整個遊戲在微信上最多 30 MB、在抖音上最多 20 MB。超出時 `build` 會指出是什麼太大。

用 `subpackages` 把大資源移出主套件，可以按 `resources/` 下的檔案、目錄或模式指定。分包在遊戲第一次讀取其中檔案時載入；設定 `preload: true` 則在遊戲啟動前載入。

## 著色器

編譯著色器或使用 `gpu` 的遊戲透過 WebGL 2 繪製，其他遊戲以 2D 繪製，體積小約 0.5 MB。也可以用 `webgl: false` 或 `true` 自己指定。

- 微信在 iOS 上只有高效能模式才有 WebGL 2：先在公眾平台為遊戲開通，再設定 `ios_high_performance: true`，並在 iPhone 上測試。
- WebGL 2 不可用時，著色器什麼都不畫，`Env.SupportsGPU()` 為 false。

## 網路

`net/http`、`fetch` 和 `WebSocket` 無需變更即可使用。在公眾平台把你的 `https` 和 `wss` 域名加入合法域名。微信不支援 `PATCH`，最多同時開啟 5 個 socket。

## 好友排行

設定 `minigame.friend_ranking: true`。用 `SetCloudStorage` 儲存玩家的分數，再用 `ShowRanking` 把好友的分數畫進一張圖片：

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

它預設關閉，因為開啟後遊戲無法讀回自己畫布的內容。抖音用 `ttgame` 代替 `wxgame`。廣告、支付等其他宿主介面見[小程式](mini-programs.md#小程式與小遊戲的宿主介面)。
