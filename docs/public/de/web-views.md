---
title: Webansichten, Video und Kamera
description: Webseiten anzeigen, Video abspielen und die Kamera in der App als Vorschau zeigen.
group: Kernkonzepte
order: 25
---

## Webansichten

`core.WebView` zeigt eine Webseite oder HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Hänge eine `core.Ref` an, um `Load`, `Reload`, `GoBack`, `GoForward` und `Evaluate` aufzurufen.
- `OnNavigationStateChange` meldet URL, Titel und Verlauf.
- `UserAgent` ersetzt den User-Agent; `UserAgentSuffix` hängt etwas an.
- `InjectedJavaScriptBeforeContent` führt ein Skript vor den Skripten der Seite aus.

tvOS und Miniprogramme haben keine Webansicht: `cx.Env().HasWebView()` ist dort false, und die View meldet einen Fehler über `OnError`. Zeige auf diesen Zielen etwas anderes.

### Berechtigungen und Grenzen

- **Kamera und Mikrofon**: Setze `Media` auf `core.WebCamera`, `core.WebMicrophone` oder beides und deklariere die Berechtigungen in `nsgo.yaml` ([Berechtigungen](permissions.md)).
- **Was eine Seite laden darf**: `Subresources` beschränkt Skripte, Bilder und Anfragen, etwa `&core.WebSubresources{Schemes: []string{"data"}}` für HTML, das du nicht geschrieben hast.
- **Popups**: `OnOpenWindow` erhält Anfragen nach neuen Fenstern; öffne die URL selbst oder ignoriere sie.
- **Downloads**: `OnDownload` speichert Dateien im Datenordner der App; ohne es werden Downloads abgebrochen.
- **Ton**: `Muted` schaltet die Seite stumm.
- **Telefon-Layout**: `Mobile` zeigt eine Seite auf Desktops so, wie ein Telefon es täte.

## Video

`core.Video` spielt eine Datei oder URL im Player der Plattform ab.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` und `Muted` steuern die Wiedergabe; ihre `Func`-Formen folgen Signalen. `OnPlay` und `OnPause` melden die eingebauten Bedienelemente, also halte deinen Zustand synchron.
- `OnLoad` liefert `VideoInfo`, etwa ob sich die Geschwindigkeit ändern lässt.
- `Headers` sendet HTTP-Header wie `Referer`, auf Android, Apple-Plattformen und Linux.
- `AudioSource` spielt auf Apple-Plattformen Ton aus einer separaten Datei.
- Transparentes Video funktioniert mit HEVC-Alpha auf Apple-Plattformen, VP9-Alpha-WebM unter Linux und in unterstützenden Browsern. Wo Alpha nicht erhalten bleibt, bekommt `OnError` einen `*core.MediaError` mit `core.MediaErrorAlphaUnsupported`.

Unter Linux braucht Video die Plug-ins von GStreamer, darunter `scaletempo` für Geschwindigkeitsänderungen und `souphttpsrc` für HTTP.

## Kameravorschau

`core.CameraPreview` zeigt die Live-Kamera in deinem Layout, auf macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` wählt eine der `cx.Env().Cameras()`; leer bedeutet die Standardkamera.
- Sie fragt beim ersten Mal nach der Kameraberechtigung, was `NSCameraUsageDescription` in `apple.info` braucht. Eine Ablehnung erreicht `OnError` mit `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` sagt, ob die Plattform es unterstützt.
