---
title: Picture in Picture
description: Putar video dalam Picture in Picture di platform Apple, Android, dan web, atau tampilkan view sendiri di iOS.
group: Fitur platform
order: 72
---

## Sebuah video

Di iOS, deklarasikan pemutaran latar belakang lebih dulu:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Aktifkan `PictureInPicture`, simpan `Ref`, dan mulai dari tombol Anda sendiri setelah `Possible` bernilai true:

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

- `AutoPictureInPicture` masuk ke mode ini saat aplikasi iOS atau Android pindah ke latar belakang.
- `OnPictureInPictureRestore` mengembalikan pemutar saat pengguna kembali.
- Biarkan video tetap terpasang selama diputar di jendela.
- Tangani `Error`: sistem bisa menolak bahkan saat `Possible` bernilai true.

Ini berfungsi di iOS, tvOS, macOS, Android, dan browser dengan API standar; `Supported: false` di tempat lain. Di web, mulai dari sebuah tekanan.

Host Android yang menyematkan NSGo mendeklarasikan `android:supportsPictureInPicture="true"` dan meneruskan `onPictureInPictureModeChanged` dan `onUserLeaveHint` ke `NsgoView`.

## View sendiri, di iOS

`mobile.PictureInPicture` menampilkan pohon milik Anda di jendela, secara bawaan 320 × 180 poin, seperti video dengan teks yang digambar aplikasi. `Ref`-nya memulai dan menghentikan; `OnPlay`, `OnPause`, dan `OnSkip` meneruskan tombol jendela, dan `PausedFunc`, `PositionFunc`, serta `DurationFunc` menjelaskan pemutaran. Tampilan web dan shader tidak tampil di sana. Peninjauan App Store bisa menolak pemakaian yang tidak terkait video.

Coba keduanya dengan `nsgo dev -target ios examples/pip`.

## Pengujian

`nsgotest.PictureInPictureSupport(supported, possible)` mengatur apa yang ditawarkan sistem; `app.ReportPictureInPicture` dan `app.PictureInPictureControl` bertindak sebagai sistem.
