---
title: Image dans l'image
description: Lire une vidéo en image dans l'image sur les plateformes Apple, Android et le web, ou afficher votre propre vue sur iOS.
group: Fonctionnalités plateforme
order: 72
---

## Une vidéo

Sur iOS, déclarez d'abord la lecture en arrière-plan :

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Activez `PictureInPicture`, gardez un `Ref`, et démarrez depuis votre propre bouton une fois que `Possible` vaut true :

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

- `AutoPictureInPicture` y entre quand une application iOS ou Android passe en arrière-plan.
- `OnPictureInPictureRestore` ramène le lecteur quand l'utilisateur revient.
- Gardez la vidéo montée pendant qu'elle joue dans la fenêtre.
- Gérez `Error` : le système peut refuser même quand `Possible` valait true.

Cela fonctionne sur iOS, tvOS, macOS, Android et les navigateurs dotés de l'API standard ; `Supported: false` ailleurs. Sur le web, démarrez depuis un appui.

Un hôte Android qui intègre NSGo déclare `android:supportsPictureInPicture="true"` et transmet `onPictureInPictureModeChanged` et `onUserLeaveHint` à `NsgoView`.

## Votre propre vue, sur iOS

`mobile.PictureInPicture` affiche un arbre à vous dans la fenêtre, 320 × 180 points par défaut, comme une vidéo avec des sous-titres dessinés par l'application. Son `Ref` le démarre et l'arrête ; `OnPlay`, `OnPause` et `OnSkip` transmettent les boutons de la fenêtre, et `PausedFunc`, `PositionFunc` et `DurationFunc` décrivent la lecture. Les vues web et les shaders n'y apparaissent pas. La revue de l'App Store peut refuser les usages sans rapport avec la vidéo.

Essayez les deux avec `nsgo dev -target ios examples/pip`.

## Tests

`nsgotest.PictureInPictureSupport(supported, possible)` fixe ce qu'offre le système ; `app.ReportPictureInPicture` et `app.PictureInPictureControl` jouent le rôle du système.
