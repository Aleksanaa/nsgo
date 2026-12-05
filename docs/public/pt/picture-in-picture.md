---
title: Picture in Picture
description: Reproduza vídeo em Picture in Picture nas plataformas Apple, Android e web, ou mostre sua própria view no iOS.
group: Recursos de plataforma
order: 72
---

## Um vídeo

No iOS, declare primeiro a reprodução em segundo plano:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Ative `PictureInPicture`, guarde um `Ref` e inicie a partir do seu próprio botão quando `Possible` for true:

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "Picture in Picture", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` entra no modo quando um app iOS ou Android vai para segundo plano.
- `OnPictureInPictureRestore` traz o player de volta quando o usuário retorna.
- Mantenha o vídeo montado enquanto ele toca na janela.
- Trate `Error`: o sistema pode recusar mesmo quando `Possible` era true.

Funciona no iOS, tvOS, macOS, Android e navegadores com a API padrão; `Supported: false` nos demais. Na web, inicie a partir de um toque.

Um host Android que incorpora o NSGo declara `android:supportsPictureInPicture="true"` e repassa `onPictureInPictureModeChanged` e `onUserLeaveHint` para a `NsgoView`.

## Sua própria view, no iOS

`mobile.PictureInPicture` mostra uma árvore sua na janela, com 320 × 180 pontos por padrão, como um vídeo com legendas desenhadas pelo app. Seu `Ref` o inicia e para; `OnPlay`, `OnPause` e `OnSkip` entregam os botões da janela, e `PausedFunc`, `PositionFunc` e `DurationFunc` descrevem a reprodução. Visualizações web e shaders não aparecem ali. A revisão da App Store pode recusar usos sem relação com vídeo.

Experimente os dois com `nsgo dev -target ios examples/pip`.

## Testes

`nsgotest.PictureInPictureSupport(supported, possible)` define o que o sistema oferece; `app.ReportPictureInPicture` e `app.PictureInPictureControl` agem como o sistema.
