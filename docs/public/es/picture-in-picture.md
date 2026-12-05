---
title: Imagen en imagen
description: Reproduce vídeo en imagen en imagen en plataformas Apple, Android y la web, o muestra tu propia vista en iOS.
group: Funciones de plataforma
order: 72
---

## Un vídeo

En iOS, declara primero la reproducción en segundo plano:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Activa `PictureInPicture`, guarda un `Ref` e inícialo desde tu propio botón cuando `Possible` sea true:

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

- `AutoPictureInPicture` entra cuando una app de iOS o Android pasa a segundo plano.
- `OnPictureInPictureRestore` devuelve el reproductor cuando el usuario vuelve.
- Mantén el vídeo montado mientras se reproduce en la ventana.
- Gestiona `Error`: el sistema puede negarse aunque `Possible` fuera true.

Funciona en iOS, tvOS, macOS, Android y navegadores con la API estándar; en otros sitios, `Supported: false`. En la web, inícialo desde una pulsación.

Un anfitrión Android que integra NSGo declara `android:supportsPictureInPicture="true"` y reenvía `onPictureInPictureModeChanged` y `onUserLeaveHint` a `NsgoView`.

## Tu propia vista, en iOS

`mobile.PictureInPicture` muestra un árbol propio en la ventana, de 320 × 180 puntos por defecto, como un vídeo con subtítulos dibujados por la app. Su `Ref` lo inicia y lo detiene; `OnPlay`, `OnPause` y `OnSkip` entregan los botones de la ventana, y `PausedFunc`, `PositionFunc` y `DurationFunc` describen la reproducción. Las vistas web y los shaders no se ven ahí. La revisión de la App Store puede rechazar usos ajenos al vídeo.

Prueba ambos con `nsgo dev -target ios examples/pip`.

## Pruebas

`nsgotest.PictureInPictureSupport(supported, possible)` fija lo que ofrece el sistema; `app.ReportPictureInPicture` y `app.PictureInPictureControl` actúan como el sistema.
