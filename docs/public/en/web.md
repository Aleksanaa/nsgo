---
title: Publishing on the web
description: Publish an NSGo app with real headings, page metadata, CDN assets, storage and offline support.
group: Build and release
order: 87
---

## Build the app

```sh
nsgo build -target web
```

Serve the folder over HTTP. File names carry content hashes, so cache them forever; revalidate `index.html`, `nsgo.json` and `manifest.webmanifest`.

- A strict Content Security Policy works: `script-src 'self' 'wasm-unsafe-eval'`, with no inline styles needed on modern browsers.
- `index.html` preloads the WebAssembly module (`<link rel="preload" as="fetch" crossorigin>`) and `modulepreload`s the loader so the download starts with the page.
- A release writes `.wasm.gzip` beside `.wasm` and decodes it in the browser with `DecompressionStream`, so static hosts that do not negotiate `Content-Encoding` still transfer the compressed module. Hosts that also send `Content-Encoding: gzip` keep working; `.wasm.br` and `.wasm.gz` remain for servers that negotiate encoding on `.wasm`.
- Choose the client-decoded copy with `web.compress` in `nsgo.yaml`: `gzip` (default), `brotli` (uses `DecompressionStream("br")` where available and falls back to plain `.wasm`), or `off`.

## Headings and links

- A view with `Role: core.RoleHeader` becomes `h1` to `h6`, by its `AccessibilityLevel`.
- `ui.Link` and `base.Link` become real anchors: middle-click and the browser's link menu work. `core.View.Web.Href` does the same for a view of your own.

## Page metadata

For search results and link previews, set static metadata in `nsgo.yaml`:

```yaml
web:
  url: https://example.com/
  description: Your saved notes, offline and synced.
  image: assets/share.jpg
  locale: en_US
```

`nsgo build -target web` writes `<meta name="description">`, `<link rel="canonical">`, Open Graph tags (`og:title` and `og:site_name` from `name`, `og:description`, `og:url`, `og:image` with its type and dimensions, `og:locale`) and Twitter card tags (`summary_large_image` when `web.image` is set, otherwise `summary`) into `index.html`, copying `web.image` (PNG, JPEG, WebP or GIF) with a content hash and making `og:image` absolute when `web.url` is set. `web.description` is also written to `manifest.webmanifest`. `nsgo check` reports a relative `web.url`, an invalid `web.locale` or a missing or unreadable `web.image`. Without these fields, `index.html` is unchanged.

`web.Head` updates the page's title and description while a view shows:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

## Load timings

`web.LoadTimings()` returns the browser loader's startup milestones (`FetchStart`, `ResponseEnd`, `CompileEnd` and `MainStart`), each as a `time.Duration` since the page's time origin (`core.ProcessStart()`), from the `performance.mark`s the loader sets. It returns the zero value on non-web targets.

## Serve assets from a CDN

Every file loads relative to `nsgo.json`, so another origin can host them:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Allow CORS from the page's origin. [Embedding](embedding.md#web) mounts into an element instead.

## Installed web app

`manifest.webmanifest` carries the app's source language (`lang`, matching `<html lang>`), `launch_screen` background colors (also written as `<meta name="theme-color">` when `appearance` is unset), and an optional preferred orientation (`any`, `portrait` or `landscape`):

```yaml
web:
  orientation: landscape
```

## Web storage

Storage uses `localStorage`, 5 MiB. For up to 64 MiB, use IndexedDB:

```yaml
web:
  storage: indexeddb
```

Switching does not move existing data ([Storage](files.md#storage)).

## Custom head tags

`web.head` inserts validated `<script>`, `<meta>` and `<link>` tags at the start of `<head>` in release and dev builds, before the loader and `web.host` run — for portal SDKs such as Poki, analytics scripts, `<meta>` policies or preconnect links:

```yaml
web:
  head:
    - script:
        src: https://game-cdn.poki.com/scripts/v2/poki-sdk.js
    - meta:
        http-equiv: Content-Security-Policy
        content: "default-src 'self' https://game-cdn.poki.com"
    - link:
        rel: preconnect
        href: https://game-cdn.poki.com
```

`script` accepts `src` plus `type`, `async`, `defer`, `nomodule`, `integrity`, `crossorigin`, `referrerpolicy`, `fetchpriority` and `data-*` attributes; `meta` takes one of `name`, `property` or `http-equiv` with `content` and optional `media`; `link` takes `rel`, `href` and standard link attributes.

## Offline web packages

Cache the whole release on its first visit, so it opens offline:

```yaml
web:
  offline: true
```

To precache only the initial assets during service worker install and cache the rest on first fetch — verified against their hashes in the same versioned cache — list `precache` globs with `runtime: cache-first`:

```yaml
web:
  offline:
    precache:
      - resources/level1/**
    runtime: cache-first
```

The app's page, module, loader, icons and launch assets are always precached. Serve over HTTPS. A new release takes over once the old one's tabs close.

## Full screen and device hints

- Check `desktop.CanFullScreen(cx)` (which reads `document.fullscreenEnabled`) before showing a full-screen toggle, and register `desktop.OnFullScreenError(cx, fn)` to hear `desktop.ErrFullScreenNotAllowed` (missing user activation or an iframe without `allow="fullscreen"`) or `desktop.ErrFullScreenUnsupported`. `cx.OnOrientationError` reports `core.ErrOrientationNotAllowed` and `core.ErrOrientationUnsupported` for `RequestOrientation`.
- Read `cx.Env().HardwareConcurrency()` (`navigator.hardwareConcurrency`), `cx.Env().DeviceMemoryGB()` (`navigator.deviceMemory`, 0 when absent) and `gpu.Device.Capabilities().Adapter` (`GPUAdapter.info` on WebGPU, `WEBGL_debug_renderer_info` on WebGL 2, and `API`, `webgpu` or `webgl2`) to tune quality presets and worker counts.
