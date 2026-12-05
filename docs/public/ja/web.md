---
title: Web での公開
description: 本物の見出し、ページのメタデータ、CDN のアセット、ストレージ、オフライン対応で NSGo アプリを公開する。
group: ビルドとリリース
order: 87
---

## アプリをビルドする

```sh
nsgo build -target web
```

フォルダを HTTP で配信します。ファイル名には内容のハッシュが入るので永久にキャッシュでき、`index.html`、`nsgo.json`、`manifest.webmanifest` は再検証させます。

- 厳しいコンテンツセキュリティポリシーも使えます：`script-src 'self' 'wasm-unsafe-eval'`。最近のブラウザではインラインスタイルは不要です。
- `.wasm` は `application/wasm` で、事前圧縮した `.br` と `.gz` は対応する `Content-Encoding` で配信します。

## 見出しとリンク

- `Role: core.RoleHeader` のビューは `AccessibilityLevel` に応じて `h1`〜`h6` になります。
- `ui.Link` と `base.Link` は本物のアンカーになり、中クリックとブラウザのリンクメニューが使えます。`core.View.Web.Href` で自分のビューも同じにできます。

## ページのメタデータ

`web.Head` は表示中のページのタイトルと説明を設定します。

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

リンクのプレビューのために、デプロイ時にページを事前レンダリングしてください。

## CDN からアセットを配信する

すべてのファイルは `nsgo.json` からの相対で読み込まれるので、別のオリジンに置けます。

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

ページのオリジンからの CORS を許可してください。要素へのマウントは[埋め込み](embedding.md#web)を参照してください。

## Web ストレージ

ストレージは `localStorage` で 5 MiB です。最大 64 MiB を使うには IndexedDB にします。

```yaml
web:
  storage: indexeddb
```

切り替えても既存のデータは移りません（[ストレージ](files.md#ストレージ)）。

## オフラインの Web パッケージ

最初の訪問でアプリをキャッシュし、オフラインでも開けるようにします。

```yaml
web:
  offline: true
```

HTTPS で配信してください。新しいリリースは古いもののタブがすべて閉じてから引き継ぎます。
