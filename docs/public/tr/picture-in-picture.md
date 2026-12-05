---
title: Resim içinde resim
description: Apple platformlarında, Android'de ve web'de videoyu resim içinde resim olarak oynatın ya da iOS'ta kendi görünümünüzü gösterin.
group: Platform özellikleri
order: 72
---

## Bir video

iOS'ta önce arka planda oynatmayı bildirin:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

`PictureInPicture`'ı etkinleştirin, bir `Ref` tutun ve `Possible` true olduğunda kendi düğmenizden başlatın:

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

- `AutoPictureInPicture`, bir iOS veya Android uygulaması arka plana geçtiğinde bu moda girer.
- `OnPictureInPictureRestore`, kullanıcı döndüğünde oynatıcıyı geri getirir.
- Video pencerede oynarken onu bağlı tutun.
- `Error`'ı işleyin: `Possible` true olsa bile sistem reddedebilir.

iOS, tvOS, macOS, Android ve standart API'li tarayıcılarda çalışır; başka yerlerde `Supported: false`. Web'de bir basıştan başlatın.

NSGo'yu gömen bir Android ana makinesi `android:supportsPictureInPicture="true"` bildirir ve `onPictureInPictureModeChanged` ile `onUserLeaveHint`'i `NsgoView`'a iletir.

## Kendi görünümünüz, iOS'ta

`mobile.PictureInPicture`, pencerede varsayılan olarak 320 × 180 noktalık kendi ağacınızı gösterir; örneğin uygulamanın çizdiği altyazılı bir video. `Ref`'i onu başlatır ve durdurur; `OnPlay`, `OnPause` ve `OnSkip` pencerenin düğmelerini iletir, `PausedFunc`, `PositionFunc` ve `DurationFunc` oynatmayı tanımlar. Web görünümleri ve shader'lar orada görünmez. App Store incelemesi videoyla ilgisi olmayan kullanımları reddedebilir.

İkisini de `nsgo dev -target ios examples/pip` ile deneyin.

## Test

`nsgotest.PictureInPictureSupport(supported, possible)` sistemin sunduğunu ayarlar; `app.ReportPictureInPicture` ve `app.PictureInPictureControl` sistem gibi davranır.
