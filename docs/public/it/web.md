---
title: Pubblicare sul web
description: Pubblica un'app NSGo con titoli veri, metadati di pagina, risorse su CDN, archiviazione e supporto offline.
group: Compilazione e rilascio
order: 87
---

## Compilare l'app

```sh
nsgo build -target web
```

Servi la cartella via HTTP. I nomi dei file contengono hash del contenuto, quindi mettili in cache per sempre; riconvalida `index.html`, `nsgo.json` e `manifest.webmanifest`.

- Una Content Security Policy rigorosa funziona: `script-src 'self' 'wasm-unsafe-eval'`, senza stili inline nei browser moderni.
- Servi `.wasm` come `application/wasm`, e i suoi `.br` e `.gz` precompressi con il `Content-Encoding` corrispondente.

## Titoli e link

- Una vista con `Role: core.RoleHeader` diventa da `h1` a `h6`, secondo il suo `AccessibilityLevel`.
- `ui.Link` e `base.Link` diventano vere ancore: il clic centrale e il menu dei link del browser funzionano. `core.View.Web.Href` fa lo stesso per una tua vista.

## Metadati di pagina

`web.Head` imposta titolo e descrizione della pagina mentre è visibile:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Prerenderizza le pagine al deploy per le anteprime dei link.

## Servire le risorse da una CDN

Ogni file si carica relativamente a `nsgo.json`, quindi un'altra origine può ospitarli:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Permetti CORS dall'origine della pagina. L'[incorporamento](embedding.md#web) monta invece in un elemento.

## Archiviazione web

L'archiviazione usa `localStorage`, 5 MiB. Per arrivare a 64 MiB, usa IndexedDB:

```yaml
web:
  storage: indexeddb
```

Il cambio non sposta i dati esistenti ([Archiviazione](files.md#archiviazione)).

## Pacchetti web offline

Metti in cache l'app alla prima visita, così si apre offline:

```yaml
web:
  offline: true
```

Servila via HTTPS. Una nuova versione subentra quando si chiudono le schede della vecchia.
