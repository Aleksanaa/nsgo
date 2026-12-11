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

Serve the output folder over HTTP. Cache generated files with content hashes forever; revalidate the entry files and fixed-path public files ([caching and repeat visits](#caching-and-repeat-visits)).

- A strict Content Security Policy works: `script-src 'self' 'wasm-unsafe-eval'`, with no inline styles needed on modern browsers.
- `index.html` preloads the WebAssembly module (`<link rel="preload" as="fetch" crossorigin>`) and `modulepreload`s the loader so the download starts with the page.
- A release writes `.wasm.gzip` beside `.wasm` and decodes it in the browser with `DecompressionStream`, so static hosts that do not negotiate `Content-Encoding` still transfer the compressed module. Hosts that also send `Content-Encoding: gzip` keep working; `.wasm.br` and `.wasm.gz` remain for servers that negotiate encoding on `.wasm`.
- Choose the client-decoded copy with `web.compress` in `nsgo.yaml`: `gzip` (default), `brotli` (uses `DecompressionStream("br")` where available and falls back to plain `.wasm`), or `off`.

## Fixed-path files

Put `robots.txt`, `.well-known/security.txt` or other files that need stable URLs in `public/` beside `nsgo.yaml`. `nsgo build -target web` copies the bytes and relative paths to the output root without hashing their names; `nsgo dev -target web` serves the same files. If there is no `public/` directory, nothing is copied.

To use another directory, set its path relative to `nsgo.yaml`:

```yaml
web:
  public: assets/site
```

An explicitly configured directory must exist, stay inside the project and be separate from `build.output`. Everything regular there is public, including dotfiles; symlinks and special files are rejected. Files and directories cannot replace generated output such as `index.html`, `nsgo.json`, the release manifest or hashed assets. The `/_nsgo` path is reserved by the tool. Fixed-path files are not included in the offline cache or in native or mini program packages.

## Headings and links

- A view with `Role: core.RoleHeader` becomes `h1` to `h6`, by its `AccessibilityLevel`.
- `ui.Link` and `base.Link` become real anchors: middle-click and the browser's link menu work. `core.View.Web.Href` does the same for a view of your own.

## Page metadata

For search results and link previews, set static metadata in `nsgo.yaml`:

```yaml
web:
  title: Notes — Offline and synced
  url: https://example.com/
  description: Your saved notes, offline and synced.
  image: assets/share.jpg
  locale: en_US
```

`web.title` sets the static `<title>`, `og:title` and `twitter:title` in the built `index.html`. Set it on its own if you only need a display title. When it is unset, the title falls back to `name`. The site name (`og:site_name`), launch branding and build output names still follow `name`.

`web.description` adds a page description and goes into `manifest.webmanifest` too. `web.url` sets the canonical link and `og:url`. `web.image` (PNG, JPEG, WebP or GIF) is copied with a content hash, and its Open Graph tags include the type and dimensions. Its URL is absolute when `web.url` is set. Twitter cards use `summary_large_image` with an image and `summary` without one. `web.locale` sets `og:locale`. If none of these fields or `web.title` is set, the build omits the social tags. `nsgo check` reports a relative `web.url`, an invalid `web.locale` or a missing or unreadable `web.image`.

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

## Caching and repeat visits

A release names generated assets by their content. The browser therefore downloads the module again only when the release changes: no separate version endpoint or client-side cache is needed. Configure each host that serves the files, a CDN included:

| Files | `Cache-Control` |
| --- | --- |
| `index.html`, `nsgo.json`, `manifest.webmanifest`, and `nsgo-sw.js` when `web.offline` is on | `no-cache` |
| Fixed-path public files | `no-cache` |
| Generated files with a content hash | `public, max-age=31536000, immutable` |

- `nsgo.json` is the release descriptor: it names the hashed module, loader, worker, scripts and resources. Its content changes when any of them does, and `updater.Check` compares it with HTTP caching disabled.
- A host that cannot set a header per file may serve everything with `no-cache`: each hashed file then costs one revalidation, answered with `304 Not Modified` when the host sends `ETag` or `Last-Modified`, instead of a download. `no-cache` stores the file and revalidates it; `no-store` would download it every time.
- The first visit benefits from the module preload, `web.compress`'s compressed copy and the host's Brotli or gzip negotiation. Repeat visits should transfer no module.
- To keep repeat visits working after the HTTP cache evicts the module, or offline, enable [Offline web packages](#offline-web-packages). Its service worker precaches the module with integrity hashes in a cache named after the release, and serves it without the network.

Do not add a version endpoint, a second Cache API layer or version metadata in `localStorage`: they add a startup round trip, duplicate the service worker's cache, and can serve a release the browser's cache would have updated.

## Installed web app

`manifest.webmanifest` carries the app's source language (`lang`, matching `<html lang>`) and optional preferred orientation (`any`, `portrait` or `landscape`):

```yaml
web:
  orientation: landscape
```

The launch background sets the manifest's `theme_color` and `background_color` and the page's `<meta name="theme-color">`. With `appearance: dark`, `launch_screen.dark.background` overrides `launch_screen.background`; with `appearance: light`, only the base background applies. Without a configured background, a pinned appearance uses black for dark or white for light. With automatic appearance, the manifest uses the base background and the page emits light and dark `media` variants if the backgrounds differ.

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

Cache the app and its packaged resources on the first visit, so it opens offline:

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

The app's page, primary module, boot and data chunks, loader, icons and launch assets are always precached. `web.offline: true` precaches all packaged resources and lazy WebAssembly chunks; the mapping form precaches only matching paths (including `chunks/<name>` or `chunks/**`) and caches remaining verified assets on first fetch. Serve over HTTPS. A new release takes over once the old one's tabs close.

## Full screen and device hints

- Check `desktop.CanFullScreen(cx)` (which reads `document.fullscreenEnabled`) before showing a full-screen toggle, and register `desktop.OnFullScreenError(cx, fn)` to hear `desktop.ErrFullScreenNotAllowed` (missing user activation or an iframe without `allow="fullscreen"`) or `desktop.ErrFullScreenUnsupported`. `cx.OnOrientationError` reports `core.ErrOrientationNotAllowed` and `core.ErrOrientationUnsupported` for `RequestOrientation`.
- Read `cx.Env().HardwareConcurrency()` (`navigator.hardwareConcurrency`), `cx.Env().DeviceMemoryGB()` (`navigator.deviceMemory`, 0 when absent) and `gpu.Device.Capabilities().Adapter` (`GPUAdapter.info` on WebGPU, `WEBGL_debug_renderer_info` on WebGL 2, and `API`, `webgpu` or `webgl2`) to tune quality presets and worker counts.

## Splitting WebAssembly

Large Go WebAssembly modules can be split after linking into a primary module, startup chunks, externalized linear-memory data chunks and on-demand lazy chunks. On native targets, `core.Deferred` and `core.LoadChunk` run synchronously with no overhead.

Mark a lazy boundary in Go with `core.Deferred` (or call `core.LoadChunk(ctx, name)` directly before invoking deferred code):

```go
core.Deferred{
	Chunk:    "editor",
	Fallback: func(cx *core.Scope) core.Node { return ui.Spinner{} },
	Content:  editor.Page,
	Error: func(cx *core.Scope, err error, retry func()) core.Node {
		return ui.Button{Text: "Retry", OnPress: retry}
	},
}
```

Configure splitting in `nsgo.yaml` under `wasm`:

```yaml
wasm:
  split: auto              # auto (default), always, or off
  mode: shared             # shared (Memory+Table+Globals), memregs (Memory+Table), or data (single Wasm + external data)
  max_chunk_bytes: 1500000 # optional soft uncompressed byte budget per emitted .wasm chunk
  externalize_data: false  # move linear-memory data segments into separate .nsgd chunks
  chunks:
    - name: editor
      packages:
        - github.com/nsgo-dev/nsgo/ui/editor
        - github.com/nsgo-dev/nsgo/base/editor
      subpackage: edit_assets # optional mini program / mini game subpackage to co-locate code and resources
```

`nsgo build` discovers `core.Deferred` entry symbols in the app's Go packages and merges them with `wasm.chunks`, keeping package `init()` functions and shared runtime code in the primary module while moving exclusively owned packages into each lazy chunk. When a long-lived browser tab requests a deleted lazy chunk after a newer release is deployed, `core.LoadChunk` and `core.Deferred.Error` return `*core.ChunkVersionMismatchError` (wrapping `core.ErrChunkVersionMismatch`) so the app can prompt for a clean reload instead of treating it as a transient network error.
