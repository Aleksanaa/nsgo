---
title: Visualizações web, vídeo e câmera
description: Mostre páginas web, reproduza vídeo e visualize a câmera dentro do app.
group: Conceitos principais
order: 25
---

## Visualizações web

`core.WebView` mostra uma página web ou HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Anexe um `core.Ref` para chamar `Load`, `Reload`, `GoBack`, `GoForward` e `Evaluate`.
- `OnNavigationStateChange` informa a URL, o título e o histórico.
- `UserAgent` substitui o user agent; `UserAgentSuffix` acrescenta a ele.
- `InjectedJavaScriptBeforeContent` executa um script antes dos da página.

tvOS e miniprogramas não têm visualização web: `cx.Env().HasWebView()` é false neles, e a view informa um erro por `OnError`. Mostre outra coisa nesses alvos.

### Permissões e limites

- **Câmera e microfone**: defina `Media` como `core.WebCamera`, `core.WebMicrophone` ou ambos, e declare as permissões no `nsgo.yaml` ([permissões](permissions.md)).
- **O que uma página pode carregar**: `Subresources` restringe scripts, imagens e requisições, como `&core.WebSubresources{Schemes: []string{"data"}}` para HTML que você não escreveu.
- **Popups**: `OnOpenWindow` recebe pedidos de nova janela; abra a URL você mesmo ou ignore.
- **Downloads**: `OnDownload` salva arquivos na pasta de dados do app; sem ele, downloads são cancelados.
- **Som**: `Muted` silencia a página.
- **Layout de celular**: `Mobile` mostra uma página como um celular mostraria, em desktops.

## Vídeo

`core.Video` reproduz um arquivo ou URL no player da plataforma.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` e `Muted` controlam a reprodução; suas formas `Func` seguem sinais. `OnPlay` e `OnPause` informam os controles embutidos, então mantenha seu estado sincronizado.
- `OnLoad` dá `VideoInfo`, como se a velocidade pode mudar.
- `Headers` envia cabeçalhos HTTP, como `Referer`, no Android, nas plataformas Apple e no Linux.
- `AudioSource` toca o som de um arquivo separado nas plataformas Apple.
- Vídeo transparente funciona com HEVC alpha nas plataformas Apple, WebM VP9 alpha no Linux e navegadores compatíveis. Onde o alpha não pode ser mantido, `OnError` recebe um `*core.MediaError` com `core.MediaErrorAlphaUnsupported`.

No Linux, vídeo precisa dos plug-ins do GStreamer, incluindo `scaletempo` para mudar a velocidade e `souphttpsrc` para HTTP.

## Visualização da câmera

`core.CameraPreview` mostra a câmera ao vivo dentro do seu layout, no macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` escolhe uma das `cx.Env().Cameras()`; vazio significa a câmera padrão.
- Ela pede a permissão da câmera na primeira vez, o que precisa de `NSCameraUsageDescription` em `apple.info`. Uma recusa chega a `OnError` com `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` diz se a plataforma oferece suporte.
