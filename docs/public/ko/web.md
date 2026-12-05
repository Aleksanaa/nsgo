---
title: 웹에 게시하기
description: 진짜 제목, 페이지 메타데이터, CDN 에셋, 저장소, 오프라인 지원과 함께 NSGo 앱을 게시합니다.
group: 빌드와 배포
order: 87
---

## 앱 빌드

```sh
nsgo build -target web
```

폴더를 HTTP로 제공합니다. 파일 이름에 내용 해시가 들어 있어 영원히 캐시할 수 있으며, `index.html`, `nsgo.json`, `manifest.webmanifest`는 다시 확인하게 합니다.

- 엄격한 콘텐츠 보안 정책도 됩니다: `script-src 'self' 'wasm-unsafe-eval'`. 최신 브라우저에서는 인라인 스타일이 필요 없습니다.
- `.wasm`은 `application/wasm`으로, 미리 압축한 `.br`과 `.gz`는 맞는 `Content-Encoding`으로 제공합니다.

## 제목과 링크

- `Role: core.RoleHeader`인 뷰는 `AccessibilityLevel`에 따라 `h1`~`h6`이 됩니다.
- `ui.Link`와 `base.Link`는 진짜 앵커가 되어 가운데 클릭과 브라우저의 링크 메뉴가 동작합니다. `core.View.Web.Href`로 직접 만든 뷰도 그렇게 합니다.

## 페이지 메타데이터

`web.Head`는 보이는 동안 페이지의 제목과 설명을 정합니다.

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

링크 미리보기를 위해 배포할 때 페이지를 미리 렌더링하세요.

## CDN에서 에셋 제공

모든 파일은 `nsgo.json` 기준으로 불러오므로 다른 출처에 둘 수 있습니다.

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

페이지 출처의 CORS를 허용하세요. 요소에 마운트하려면 [임베딩](embedding.md#web)을 보세요.

## 웹 저장소

저장소는 `localStorage`이며 5 MiB입니다. 최대 64 MiB를 쓰려면 IndexedDB로 바꿉니다.

```yaml
web:
  storage: indexeddb
```

바꿔도 기존 데이터는 옮겨지지 않습니다([저장소](files.md#저장소)).

## 오프라인 웹 패키지

첫 방문에 앱을 캐시해 오프라인에서도 열리게 합니다.

```yaml
web:
  offline: true
```

HTTPS로 제공하세요. 새 릴리스는 이전 릴리스의 탭이 모두 닫힌 뒤 넘겨받습니다.
