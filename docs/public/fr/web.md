---
title: Publier sur le web
description: Publier une application NSGo avec de vrais titres, des métadonnées de page, des ressources sur CDN, du stockage et un mode hors ligne.
group: Compilation et publication
order: 87
---

## Compiler l'application

```sh
nsgo build -target web
```

Servez le dossier en HTTP. Les noms de fichiers portent des empreintes de contenu, mettez-les donc en cache pour toujours ; revalidez `index.html`, `nsgo.json` et `manifest.webmanifest`.

- Une Content Security Policy stricte fonctionne : `script-src 'self' 'wasm-unsafe-eval'`, sans styles en ligne sur les navigateurs modernes.
- Servez `.wasm` en `application/wasm`, et ses `.br` et `.gz` précompressés avec le `Content-Encoding` correspondant.

## Titres et liens

- Une vue avec `Role: core.RoleHeader` devient `h1` à `h6`, selon son `AccessibilityLevel`.
- `ui.Link` et `base.Link` deviennent de vraies ancres : le clic du milieu et le menu de lien du navigateur fonctionnent. `core.View.Web.Href` fait de même pour une vue à vous.

## Métadonnées de page

`web.Head` fixe le titre et la description de la page pendant qu'elle s'affiche :

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Prérendez les pages au déploiement pour les aperçus de liens.

## Servir les ressources depuis un CDN

Chaque fichier se charge relativement à `nsgo.json`, donc une autre origine peut les héberger :

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Autorisez CORS depuis l'origine de la page. L'[intégration](embedding.md#web) monte plutôt dans un élément.

## Stockage web

Le stockage utilise `localStorage`, 5 Mio. Pour jusqu'à 64 Mio, utilisez IndexedDB :

```yaml
web:
  storage: indexeddb
```

Changer ne déplace pas les données existantes ([Stockage](files.md#stockage)).

## Paquets web hors ligne

Mettez l'application en cache à sa première visite, pour qu'elle s'ouvre hors ligne :

```yaml
web:
  offline: true
```

Servez-la en HTTPS. Une nouvelle version prend le relais une fois les onglets de l'ancienne fermés.
