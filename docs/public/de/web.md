---
title: Im Web veröffentlichen
description: Eine NSGo-App mit echten Überschriften, Seitenmetadaten, CDN-Assets, Speicher und Offline-Unterstützung veröffentlichen.
group: Erstellen und veröffentlichen
order: 87
---

## Die App bauen

```sh
nsgo build -target web
```

Liefere den Ordner über HTTP aus. Dateinamen tragen Inhalts-Hashes, also cache sie für immer; validiere `index.html`, `nsgo.json` und `manifest.webmanifest` neu.

- Eine strenge Content Security Policy funktioniert: `script-src 'self' 'wasm-unsafe-eval'`, ohne Inline-Stile in modernen Browsern.
- Liefere `.wasm` als `application/wasm` aus, und seine vorkomprimierten `.br` und `.gz` mit dem passenden `Content-Encoding`.

## Überschriften und Links

- Eine View mit `Role: core.RoleHeader` wird zu `h1` bis `h6`, nach ihrem `AccessibilityLevel`.
- `ui.Link` und `base.Link` werden zu echten Ankern: Mittelklick und das Link-Menü des Browsers funktionieren. `core.View.Web.Href` tut dasselbe für eine eigene View.

## Seitenmetadaten

`web.Head` setzt Titel und Beschreibung der Seite, solange sie angezeigt wird:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Rendere Seiten beim Deployment vor, für Link-Vorschauen.

## Assets von einem CDN ausliefern

Jede Datei lädt relativ zu `nsgo.json`, also kann ein anderer Ursprung sie hosten:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Erlaube CORS vom Ursprung der Seite. [Einbetten](embedding.md#web) hängt stattdessen in ein Element ein.

## Webspeicher

Der Speicher nutzt `localStorage`, 5 MiB. Für bis zu 64 MiB nutze IndexedDB:

```yaml
web:
  storage: indexeddb
```

Ein Wechsel verschiebt vorhandene Daten nicht ([Speicher](files.md#speicher)).

## Offline-Webpakete

Cache die App bei ihrem ersten Besuch, damit sie offline öffnet:

```yaml
web:
  offline: true
```

Liefere über HTTPS aus. Ein neues Release übernimmt, sobald die Tabs des alten geschlossen sind.
