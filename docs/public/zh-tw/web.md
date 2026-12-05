---
title: 發佈 Web 應用程式
description: 發佈帶真實標題、頁面後設資料、CDN 資源、儲存和離線支援的 NSGo 應用程式。
group: 建置與發佈
order: 87
---

## 建置應用程式

```sh
nsgo build -target web
```

透過 HTTP 提供這個目錄。檔名帶有內容雜湊，可以永久快取；`index.html`、`nsgo.json` 和 `manifest.webmanifest` 需要重新驗證。

- 嚴格的內容安全策略也能用：`script-src 'self' 'wasm-unsafe-eval'`，現代瀏覽器不需要內聯樣式。
- 以 `application/wasm` 提供 `.wasm`，預壓縮的 `.br` 和 `.gz` 配上對應的 `Content-Encoding`。

## 標題與連結

- `Role: core.RoleHeader` 的檢視會按 `AccessibilityLevel` 變成 `h1` 到 `h6`。
- `ui.Link` 和 `base.Link` 是真正的連結：中鍵點選和瀏覽器的連結選單都能用。`core.View.Web.Href` 讓你自己的檢視也這樣。

## 頁面後設資料

`web.Head` 在頁面顯示期間設定標題和描述：

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

如需連結預覽，請在部署時預渲染頁面。

## 從 CDN 提供資源

所有檔案都相對 `nsgo.json` 載入，所以可以放在其他源上：

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

請允許頁面所在源的 CORS 請求。[嵌入](embedding.md#web)介紹了掛載到某個元素中的方式。

## Web 儲存

儲存使用 `localStorage`，5 MiB。要使用最多 64 MiB，改用 IndexedDB：

```yaml
web:
  storage: indexeddb
```

切換不會遷移已有資料（[儲存](files.md#儲存)）。

## 離線 Web 套件

首次訪問時快取應用程式，讓它能離線開啟：

```yaml
web:
  offline: true
```

請透過 HTTPS 提供。舊版本的分頁都關閉後，新版本才會接管。
