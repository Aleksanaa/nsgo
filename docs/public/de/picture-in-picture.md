---
title: Bild-in-Bild
description: Video im Bild-in-Bild auf Apple-Plattformen, Android und im Web abspielen oder auf iOS eine eigene View zeigen.
group: Plattformfunktionen
order: 72
---

## Ein Video

Auf iOS deklariere zuerst die Wiedergabe im Hintergrund:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Aktiviere `PictureInPicture`, behalte eine `Ref` und starte es über deinen eigenen Button, sobald `Possible` true ist:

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

- `AutoPictureInPicture` wechselt hinein, wenn eine iOS- oder Android-App in den Hintergrund geht.
- `OnPictureInPictureRestore` holt den Player zurück, wenn der Nutzer zurückkehrt.
- Halte das Video eingehängt, solange es im Fenster spielt.
- Behandle `Error`: Das System kann ablehnen, auch wenn `Possible` true war.

Es funktioniert auf iOS, tvOS, macOS, Android und Browsern mit der Standard-API; anderswo `Supported: false`. Im Web starte es aus einem Druck.

Ein Android-Host, der NSGo einbettet, deklariert `android:supportsPictureInPicture="true"` und leitet `onPictureInPictureModeChanged` und `onUserLeaveHint` an `NsgoView` weiter.

## Eine eigene View, auf iOS

`mobile.PictureInPicture` zeigt einen eigenen Baum im Fenster, standardmäßig 320 × 180 Punkte, etwa ein Video mit Untertiteln, die die App zeichnet. Seine `Ref` startet und stoppt es; `OnPlay`, `OnPause` und `OnSkip` liefern die Buttons des Fensters, und `PausedFunc`, `PositionFunc` und `DurationFunc` beschreiben die Wiedergabe. Webansichten und Shader erscheinen dort nicht. Die App-Store-Prüfung kann Verwendungen ohne Videobezug ablehnen.

Probiere beides mit `nsgo dev -target ios examples/pip`.

## Testen

`nsgotest.PictureInPictureSupport(supported, possible)` legt fest, was das System anbietet; `app.ReportPictureInPicture` und `app.PictureInPictureControl` handeln als System.
