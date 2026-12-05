---
title: Vues web, vidéo et caméra
description: Afficher des pages web, lire des vidéos et prévisualiser la caméra dans l'application.
group: Concepts clés
order: 25
---

## Vues web

`core.WebView` affiche une page web ou du HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Attachez un `core.Ref` pour appeler `Load`, `Reload`, `GoBack`, `GoForward` et `Evaluate`.
- `OnNavigationStateChange` rapporte l'URL, le titre et l'historique.
- `UserAgent` remplace l'agent utilisateur ; `UserAgentSuffix` y ajoute.
- `InjectedJavaScriptBeforeContent` exécute un script avant ceux de la page.

tvOS et les mini-programmes n'ont pas de vue web : `cx.Env().HasWebView()` y vaut false, et la vue signale une erreur via `OnError`. Affichez autre chose sur ces cibles.

### Autorisations et limites

- **Caméra et micro** : mettez `Media` à `core.WebCamera`, `core.WebMicrophone` ou les deux, et déclarez les autorisations dans `nsgo.yaml` ([autorisations](permissions.md)).
- **Ce qu'une page peut charger** : `Subresources` restreint scripts, images et requêtes, comme `&core.WebSubresources{Schemes: []string{"data"}}` pour du HTML que vous n'avez pas écrit.
- **Popups** : `OnOpenWindow` reçoit les demandes de nouvelle fenêtre ; ouvrez l'URL vous-même ou ignorez-la.
- **Téléchargements** : `OnDownload` enregistre les fichiers dans le dossier de données de l'application ; sans lui, ils sont annulés.
- **Son** : `Muted` coupe le son de la page.
- **Mise en page mobile** : `Mobile` affiche une page comme un téléphone, sur ordinateur.

## Vidéo

`core.Video` lit un fichier ou une URL dans le lecteur de la plateforme.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` et `Muted` contrôlent la lecture ; leurs formes `Func` suivent des signaux. `OnPlay` et `OnPause` rapportent les contrôles intégrés, gardez donc votre état synchronisé.
- `OnLoad` donne `VideoInfo`, par exemple si la vitesse peut changer.
- `Headers` envoie des en-têtes HTTP, comme `Referer`, sur Android, les plateformes Apple et Linux.
- `AudioSource` joue le son d'un fichier séparé sur les plateformes Apple.
- La vidéo transparente fonctionne avec HEVC alpha sur les plateformes Apple, WebM VP9 alpha sur Linux et les navigateurs compatibles. Là où l'alpha ne peut être gardé, `OnError` reçoit une `*core.MediaError` avec `core.MediaErrorAlphaUnsupported`.

Sur Linux, la vidéo demande les plug-ins GStreamer, dont `scaletempo` pour changer la vitesse et `souphttpsrc` pour HTTP.

## Aperçu caméra

`core.CameraPreview` affiche la caméra en direct dans votre mise en page, sur macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` choisit l'une des `cx.Env().Cameras()` ; vide signifie la caméra par défaut.
- Elle demande l'autorisation caméra la première fois, ce qui requiert `NSCameraUsageDescription` dans `apple.info`. Un refus arrive à `OnError` avec `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` dit si la plateforme le prend en charge.
