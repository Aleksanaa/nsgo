---
title: Picture in Picture
description: Riproduci video in Picture in Picture sulle piattaforme Apple, Android e web, o mostra una tua vista su iOS.
group: Funzionalità di piattaforma
order: 72
---

## Un video

Su iOS, dichiara prima la riproduzione in background:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Abilita `PictureInPicture`, tieni un `Ref` e avvialo dal tuo pulsante quando `Possible` è true:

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

- `AutoPictureInPicture` lo attiva quando un'app iOS o Android va in background.
- `OnPictureInPictureRestore` riporta il player quando l'utente torna.
- Tieni il video montato mentre viene riprodotto nella finestra.
- Gestisci `Error`: il sistema può rifiutare anche quando `Possible` era true.

Funziona su iOS, tvOS, macOS, Android e nei browser con l'API standard; altrove `Supported: false`. Sul web, avvialo da una pressione.

Un host Android che incorpora NSGo dichiara `android:supportsPictureInPicture="true"` e inoltra `onPictureInPictureModeChanged` e `onUserLeaveHint` a `NsgoView`.

## Una tua vista, su iOS

`mobile.PictureInPicture` mostra nella finestra un albero tuo, 320 × 180 punti per impostazione predefinita, come un video con sottotitoli disegnati dall'app. Il suo `Ref` lo avvia e lo ferma; `OnPlay`, `OnPause` e `OnSkip` consegnano i pulsanti della finestra, e `PausedFunc`, `PositionFunc` e `DurationFunc` descrivono la riproduzione. Viste web e shader non compaiono lì. La revisione dell'App Store può rifiutare usi non legati al video.

Prova entrambi con `nsgo dev -target ios examples/pip`.

## Test

`nsgotest.PictureInPictureSupport(supported, possible)` imposta ciò che offre il sistema; `app.ReportPictureInPicture` e `app.PictureInPictureControl` agiscono come il sistema.
