---
title: Vistas web, vídeo y cámara
description: Muestra páginas web, reproduce vídeo y previsualiza la cámara dentro de la app.
group: Conceptos básicos
order: 25
---

## Vistas web

`core.WebView` muestra una página web o HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Adjunta un `core.Ref` para llamar a `Load`, `Reload`, `GoBack`, `GoForward` y `Evaluate`.
- `OnNavigationStateChange` informa de la URL, el título y el historial.
- `UserAgent` sustituye el agente de usuario; `UserAgentSuffix` le añade texto.
- `InjectedJavaScriptBeforeContent` ejecuta un script antes que los de la página.

tvOS y los miniprogramas no tienen vista web: allí `cx.Env().HasWebView()` es false y la vista informa de un error en `OnError`. Muestra otra cosa en esos objetivos.

### Permisos y límites

- **Cámara y micrófono**: pon `Media` en `core.WebCamera`, `core.WebMicrophone` o ambos, y declara los permisos en `nsgo.yaml` ([permisos](permissions.md)).
- **Qué puede cargar una página**: `Subresources` restringe scripts, imágenes y peticiones, como `&core.WebSubresources{Schemes: []string{"data"}}` para HTML que no escribiste.
- **Ventanas emergentes**: `OnOpenWindow` recibe las peticiones de ventana nueva; abre la URL tú mismo o ignórala.
- **Descargas**: `OnDownload` guarda archivos en la carpeta de datos de la app; sin él, las descargas se cancelan.
- **Sonido**: `Muted` silencia la página.
- **Diseño de teléfono**: `Mobile` muestra una página como la vería un teléfono, en escritorio.

## Vídeo

`core.Video` reproduce un archivo o URL en el reproductor de la plataforma.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` y `Muted` controlan la reproducción; sus formas `Func` siguen a señales. `OnPlay` y `OnPause` informan de los controles integrados, así que mantén tu estado sincronizado.
- `OnLoad` da `VideoInfo`, como si se puede cambiar la velocidad.
- `Headers` envía cabeceras HTTP, como `Referer`, en Android, plataformas Apple y Linux.
- `AudioSource` reproduce el sonido desde un archivo aparte en plataformas Apple.
- El vídeo transparente funciona con HEVC con alfa en plataformas Apple, y VP9 con alfa en WebM en Linux y navegadores compatibles. Si no se puede conservar el alfa, `OnError` recibe un `*core.MediaError` con `core.MediaErrorAlphaUnsupported`.

En Linux, el vídeo necesita los plugins de GStreamer, incluidos `scaletempo` para cambiar la velocidad y `souphttpsrc` para HTTP.

## Vista previa de la cámara

`core.CameraPreview` muestra la cámara en directo dentro de tu diseño, en macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` elige una de `cx.Env().Cameras()`; vacío significa la cámara por defecto.
- Pide permiso de cámara la primera vez, lo que necesita `NSCameraUsageDescription` en `apple.info`. Una negativa llega a `OnError` con `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` indica si la plataforma lo admite.
