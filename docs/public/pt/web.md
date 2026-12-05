---
title: Publicar na web
description: Publique um app NSGo com títulos reais, metadados de página, recursos em CDN, armazenamento e suporte offline.
group: Compilação e publicação
order: 87
---

## Compilar o app

```sh
nsgo build -target web
```

Sirva a pasta por HTTP. Os nomes de arquivo têm hashes de conteúdo, então faça cache para sempre; revalide `index.html`, `nsgo.json` e `manifest.webmanifest`.

- Uma Content Security Policy estrita funciona: `script-src 'self' 'wasm-unsafe-eval'`, sem estilos inline em navegadores modernos.
- Sirva `.wasm` como `application/wasm`, e seus `.br` e `.gz` pré-comprimidos com o `Content-Encoding` correspondente.

## Títulos e links

- Uma view com `Role: core.RoleHeader` vira `h1` a `h6`, conforme seu `AccessibilityLevel`.
- `ui.Link` e `base.Link` viram âncoras reais: o clique do meio e o menu de link do navegador funcionam. `core.View.Web.Href` faz o mesmo para uma view sua.

## Metadados de página

`web.Head` define o título e a descrição da página enquanto ela aparece:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Pré-renderize as páginas no deploy para as prévias de links.

## Servir recursos de uma CDN

Cada arquivo carrega relativo ao `nsgo.json`, então outra origem pode hospedá-los:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Permita CORS a partir da origem da página. A [incorporação](embedding.md#web) monta em um elemento.

## Armazenamento web

O armazenamento usa `localStorage`, 5 MiB. Para até 64 MiB, use IndexedDB:

```yaml
web:
  storage: indexeddb
```

Trocar não move os dados existentes ([Armazenamento](files.md#armazenamento)).

## Pacotes web offline

Faça cache do app na primeira visita, para ele abrir offline:

```yaml
web:
  offline: true
```

Sirva por HTTPS. Uma nova versão assume quando as abas da antiga fecham.
