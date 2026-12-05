---
title: Viste web, video e fotocamera
description: Mostra pagine web, riproduci video e visualizza la fotocamera dentro l'app.
group: Concetti chiave
order: 25
---

## Viste web

`core.WebView` mostra una pagina web o dell'HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Collega un `core.Ref` per chiamare `Load`, `Reload`, `GoBack`, `GoForward` ed `Evaluate`.
- `OnNavigationStateChange` riporta URL, titolo e cronologia.
- `UserAgent` sostituisce lo user agent; `UserAgentSuffix` vi aggiunge del testo.
- `InjectedJavaScriptBeforeContent` esegue uno script prima di quelli della pagina.

tvOS e i miniprogrammi non hanno viste web: lì `cx.Env().HasWebView()` è false, e la vista segnala un errore tramite `OnError`. Mostra altro su questi target.

### Permessi e limiti

- **Fotocamera e microfono**: imposta `Media` su `core.WebCamera`, `core.WebMicrophone` o entrambi, e dichiara i permessi in `nsgo.yaml` ([permessi](permissions.md)).
- **Cosa può caricare una pagina**: `Subresources` limita script, immagini e richieste, come `&core.WebSubresources{Schemes: []string{"data"}}` per HTML che non hai scritto tu.
- **Popup**: `OnOpenWindow` riceve le richieste di nuove finestre; apri l'URL tu stesso o ignorala.
- **Download**: `OnDownload` salva i file nella cartella dati dell'app; senza, i download vengono annullati.
- **Audio**: `Muted` silenzia la pagina.
- **Layout da telefono**: `Mobile` mostra una pagina come la vedrebbe un telefono, su desktop.

## Video

`core.Video` riproduce un file o un URL nel player della piattaforma.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` e `Muted` controllano la riproduzione; le loro forme `Func` seguono i segnali. `OnPlay` e `OnPause` riportano i controlli integrati, quindi mantieni sincronizzato il tuo stato.
- `OnLoad` dà `VideoInfo`, per esempio se la velocità può cambiare.
- `Headers` invia intestazioni HTTP, come `Referer`, su Android, piattaforme Apple e Linux.
- `AudioSource` riproduce l'audio da un file separato sulle piattaforme Apple.
- Il video trasparente funziona con HEVC alpha sulle piattaforme Apple, WebM VP9 alpha su Linux e nei browser che lo supportano. Dove l'alpha non si può mantenere, `OnError` riceve un `*core.MediaError` con `core.MediaErrorAlphaUnsupported`.

Su Linux, il video richiede i plug-in di GStreamer, tra cui `scaletempo` per cambiare velocità e `souphttpsrc` per HTTP.

## Anteprima della fotocamera

`core.CameraPreview` mostra la fotocamera dal vivo dentro il tuo layout, su macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` sceglie una delle `cx.Env().Cameras()`; vuoto significa la fotocamera predefinita.
- La prima volta chiede il permesso della fotocamera, che richiede `NSCameraUsageDescription` in `apple.info`. Un rifiuto arriva a `OnError` con `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` dice se la piattaforma lo supporta.
