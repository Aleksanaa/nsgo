---
title: Phát hành trên web
description: Phát hành ứng dụng NSGo với tiêu đề thật, siêu dữ liệu trang, tài nguyên trên CDN, lưu trữ và hỗ trợ offline.
group: Xây dựng và phát hành
order: 87
---

## Build ứng dụng

```sh
nsgo build -target web
```

Phục vụ thư mục qua HTTP. Tên tệp chứa hash nội dung, nên hãy lưu đệm chúng mãi mãi; xác thực lại `index.html`, `nsgo.json` và `manifest.webmanifest`.

- Content Security Policy chặt chẽ vẫn hoạt động: `script-src 'self' 'wasm-unsafe-eval'`, không cần style nội tuyến trên trình duyệt hiện đại.
- Phục vụ `.wasm` với `application/wasm`, và các tệp `.br` và `.gz` nén sẵn với `Content-Encoding` tương ứng.

## Tiêu đề và liên kết

- View có `Role: core.RoleHeader` trở thành `h1` đến `h6`, theo `AccessibilityLevel` của nó.
- `ui.Link` và `base.Link` trở thành anchor thật: nhấp chuột giữa và menu liên kết của trình duyệt đều hoạt động. `core.View.Web.Href` làm tương tự cho view của riêng bạn.

## Siêu dữ liệu trang

`web.Head` đặt tiêu đề và mô tả của trang khi nó đang hiển thị:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Kết xuất trước các trang khi triển khai để có bản xem trước liên kết.

## Phục vụ tài nguyên từ CDN

Mọi tệp tải tương đối với `nsgo.json`, nên một origin khác có thể lưu trữ chúng:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Cho phép CORS từ origin của trang. [Nhúng](embedding.md#web) thì gắn vào một phần tử.

## Lưu trữ web

Lưu trữ dùng `localStorage`, 5 MiB. Để có tới 64 MiB, hãy dùng IndexedDB:

```yaml
web:
  storage: indexeddb
```

Chuyển đổi không di chuyển dữ liệu hiện có ([Lưu trữ](files.md#lưu-trữ)).

## Gói web offline

Lưu đệm ứng dụng ở lần truy cập đầu, để nó mở được khi offline:

```yaml
web:
  offline: true
```

Phục vụ qua HTTPS. Bản phát hành mới thay thế khi các tab của bản cũ đóng lại.
