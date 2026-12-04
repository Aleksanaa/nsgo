---
title: 小程式與小遊戲
description: 將 Go 應用建置為微信、QQ、支付寶和抖音的小程式與小遊戲，預覽、上傳，並呼叫宿主 API。
group: 建置與發佈
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

每個目標都會產生供該平台開發者工具使用的專案（同時位於 `dist/releases/miniprogram/<platform>`），`-run` 與 `dev` 會開啟該工具；`dev` 會在你存檔時重新建置，並讓開發者工具重新載入：

| 目標 | 平台 | 工具 |
| --- | --- | --- |
| `miniprogram_wechat` | 微信（WeChat） | [微信開發者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)，需開啟服務連接埠（設定 › 安全設定） |
| `miniprogram_qq` | QQ | [QQ 開發者工具](https://q.qq.com/wiki/tools/devtool/)，於 macOS 上 |
| `miniprogram_alipay` | 支付寶（Alipay） | [支付寶小程式開發者工具](https://opendocs.alipay.com/mini/ide/download)，於 macOS 上 |
| `miniprogram_douyin` | 抖音（Douyin）及字節跳動旗下其他應用 | [抖音開發者工具](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)，於 macOS 上 |

`miniprogram.appid` 設定應用程式在各平台（`wechat`、`qq`、`alipay`、`douyin`）的小程式 AppID；若未設定，微信開發者工具會使用遊客 AppID 預覽，而其他工具則會提示輸入 AppID。在微信上，`-run` 與每次 `dev` 重建會透過 CLI 關閉並自動開啟專案，使開發者工具編譯最新檔案。此行為已於 DevTools 2.01.2510290 上驗證。平台的導覽列會顯示應用程式標題；啟用 `custom_navigation` 後，應用程式會填滿整個頁面，並透過安全區域避開膠囊選單按鈕。應用程式會將手機系統讀取為 `Env.Simulated` 為 true（與在網頁上使用 `--nsgo-os` 時相同）：堆疊中的頁面會顯示各自獨立的 `Header`，因為沒有系統標題列取代它。QQ、支付寶與抖音尚未在各自工具中實測，且支付寶目前尚未支援由應用程式接管返回鍵、關鍵影格與鍵盤高度。

小程式目前仍屬於實驗性功能。小程式僅能執行 Go 應用程式，且各平台將應用程式壓縮後的模組大小限制在 2 MB 以內：使用 `base` 建置的幾個畫面（如 `examples/gallery-miniprogram`）可符合限制，使用 `ui` 控制項的應用程式目前則尚無法符合，超出時 `build` 會給出提示。著色器在小程式中不會繪製任何內容，且網頁檢視、影片、原生元件與應用程式的自訂字型檔案目前尚未顯示。
