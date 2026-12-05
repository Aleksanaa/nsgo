---
title: Публикация в вебе
description: Публикуйте приложение NSGo с настоящими заголовками, метаданными страниц, ресурсами на CDN, хранилищем и работой офлайн.
group: Сборка и выпуск
order: 87
---

## Собрать приложение

```sh
nsgo build -target web
```

Раздавайте папку по HTTP. Имена файлов содержат хеши содержимого, поэтому кэшируйте их навсегда; перепроверяйте `index.html`, `nsgo.json` и `manifest.webmanifest`.

- Строгая Content Security Policy работает: `script-src 'self' 'wasm-unsafe-eval'`, без встроенных стилей в современных браузерах.
- Отдавайте `.wasm` как `application/wasm`, а его сжатые заранее `.br` и `.gz` — с соответствующим `Content-Encoding`.

## Заголовки и ссылки

- Представление с `Role: core.RoleHeader` становится `h1`–`h6` по своему `AccessibilityLevel`.
- `ui.Link` и `base.Link` становятся настоящими якорями: средний клик и меню ссылки браузера работают. `core.View.Web.Href` делает то же для вашего представления.

## Метаданные страницы

`web.Head` задаёт заголовок и описание страницы, пока она показана:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Для превью ссылок предварительно отрисовывайте страницы при развёртывании.

## Ресурсы с CDN

Каждый файл загружается относительно `nsgo.json`, поэтому их может хранить другой источник:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Разрешите CORS для источника страницы. [Встраивание](embedding.md#web) вместо этого монтирует в элемент.

## Веб-хранилище

Хранилище использует `localStorage`, 5 МиБ. Для объёма до 64 МиБ используйте IndexedDB:

```yaml
web:
  storage: indexeddb
```

Переключение не переносит существующие данные ([Хранилище](files.md#хранилище)).

## Офлайн-пакеты для веба

Кэшируйте приложение при первом посещении, чтобы оно открывалось офлайн:

```yaml
web:
  offline: true
```

Раздавайте по HTTPS. Новая версия вступает в силу, когда закроются вкладки старой.
