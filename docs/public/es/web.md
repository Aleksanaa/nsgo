---
title: Publicar en la web
description: Publica una app NSGo con encabezados reales, metadatos de página, recursos en CDN, almacenamiento y soporte sin conexión.
group: Compilación y publicación
order: 87
---

## Compilar la app

```sh
nsgo build -target web
```

Sirve la carpeta por HTTP. Los nombres de archivo llevan hashes de contenido, así que puedes guardarlos en caché para siempre; revalida `index.html`, `nsgo.json` y `manifest.webmanifest`.

- Una Content Security Policy estricta funciona: `script-src 'self' 'wasm-unsafe-eval'`, sin estilos en línea en navegadores modernos.
- Sirve `.wasm` como `application/wasm`, y sus `.br` y `.gz` precomprimidos con el `Content-Encoding` correspondiente.

## Encabezados y enlaces

- Una vista con `Role: core.RoleHeader` se convierte en `h1` a `h6`, según su `AccessibilityLevel`.
- `ui.Link` y `base.Link` se convierten en anclas reales: el clic central y el menú de enlaces del navegador funcionan. `core.View.Web.Href` hace lo mismo con una vista propia.

## Metadatos de página

`web.Head` fija el título y la descripción de la página mientras se muestra:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Prerenderiza las páginas al desplegar para las vistas previas de enlaces.

## Servir recursos desde una CDN

Cada archivo se carga en relación con `nsgo.json`, así que otro origen puede alojarlos:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Permite CORS desde el origen de la página. [Integración](embedding.md#web) monta en un elemento en su lugar.

## Almacenamiento web

El almacenamiento usa `localStorage`, 5 MiB. Para hasta 64 MiB, usa IndexedDB:

```yaml
web:
  storage: indexeddb
```

Cambiar no mueve los datos existentes ([Almacenamiento](files.md#almacenamiento)).

## Paquetes web sin conexión

Guarda la app en caché en su primera visita, para que se abra sin conexión:

```yaml
web:
  offline: true
```

Sírvela por HTTPS. Una versión nueva toma el relevo cuando se cierran las pestañas de la anterior.
