---
title: 发布 Web 应用
description: 发布带真实标题、页面元数据、CDN 资源、存储和离线支持的 NSGo 应用。
group: 构建与发布
order: 87
---

## 构建应用

```sh
nsgo build -target web
```

通过 HTTP 提供这个目录。文件名带有内容哈希，可以永久缓存；`index.html`、`nsgo.json` 和 `manifest.webmanifest` 需要重新验证。

- 严格的内容安全策略也能用：`script-src 'self' 'wasm-unsafe-eval'`，现代浏览器不需要内联样式。
- 以 `application/wasm` 提供 `.wasm`，预压缩的 `.br` 和 `.gz` 配上对应的 `Content-Encoding`。

## 标题与链接

- `Role: core.RoleHeader` 的视图会按 `AccessibilityLevel` 变成 `h1` 到 `h6`。
- `ui.Link` 和 `base.Link` 是真正的链接：中键点击和浏览器的链接菜单都能用。`core.View.Web.Href` 让你自己的视图也这样。

## 页面元数据

`web.Head` 在页面显示期间设置标题和描述：

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

如需链接预览，请在部署时预渲染页面。

## 从 CDN 提供资源

所有文件都相对 `nsgo.json` 加载，所以可以放在其他源上：

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

请允许页面所在源的 CORS 请求。[嵌入](embedding.md#web)介绍了挂载到某个元素中的方式。

## Web 存储

存储使用 `localStorage`，5 MiB。要使用最多 64 MiB，改用 IndexedDB：

```yaml
web:
  storage: indexeddb
```

切换不会迁移已有数据（[存储](files.md#存储)）。

## 离线 Web 包

首次访问时缓存应用，让它能离线打开：

```yaml
web:
  offline: true
```

请通过 HTTPS 提供。旧版本的标签页都关闭后，新版本才会接管。
