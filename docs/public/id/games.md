---
title: Game
description: Tandai aplikasi sebagai game, baca gamepad, dan gunakan layanan Game Center dan Play Games.
group: Fitur platform
order: 72
---

Tetapkan `game: true` di `nsgo.yaml` untuk sebuah gim. Android mengklasifikasikan aplikasi sebagai gim dan memakai pengoptimalan Game Mode sistem. macOS dan iOS ikut serta dalam Game Mode, macOS secara bawaan masuk kategori Games, dan Linux menambahkan `Game` ke entri desktop. `macos.category` eksplisit atau kunci Game Mode di `apple.info` diutamakan.

Tetapkan `gamepad: true` apabila aplikasi Anda menangani gamepad perangkat keras. Android mendeklarasikan baik gamepad maupun layar sentuh sebagai opsional. macOS, iOS, dan tvOS mendeklarasikan profil Extended Gamepad, dan tvOS juga mendeklarasikan Micro Gamepad milik Siri Remote, dengan kunci kontroler di `apple.info` lebih diutamakan.

## Gamepad

Paket `gamepad` membaca pengontrol game yang terhubung dalam tata letak W3C Standard Gamepad (`ButtonSouth`/`ButtonA` hingga `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` melaporkan apakah target mendukung pengontrol (macOS, iOS, Windows, Linux, Android, dan peramban dengan Gamepad API).

`gamepad.Pads(cx)` adalah pembacaan reaktif terlacak yang merender ulang cakupan saat pengontrol terhubung atau terputus tanpa merender ulang pada perubahan tombol atau stik. Setiap `gamepad.Pad` menyediakan `Family`-nya (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo`, atau `FamilyGeneric`, juga diklasifikasikan melalui `gamepad.DetectFamily`), `VendorID` dan `ProductID` USB jika platform melaporkannya, serta `CanRumble` untuk dukungan motor haptik. Di dalam loop `RequestAnimationFrame`, `gamepad.State(cx, id)` mengembalikan tombol pengontrol (`[0, 1]`, dengan `Pad.Pressed` bernilai true pada `>= 0.5`) dan sumbu (`[-1, 1]`, negatif ke kiri/atas dan positif ke kanan/bawah) yang di-snapshot sekali per frame layar.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` menggerakkan motor getar frekuensi rendah (berat/kiri) dan frekuensi tinggi (ringan/kanan) dengan intensitas yang dijepit ke `[0, 1]`, menggantikan getaran yang sedang berjalan pada pengontrol tersebut dan berhenti otomatis setelah `duration`, saat aplikasi masuk ke latar belakang atau kehilangan fokus (`cx.Env().Lifecycle() != core.LifecycleActive`), saat `cx` dibuang, atau saat pengontrol terputus. `gamepad.StopRumble(cx, id)` menghentikan getaran lebih awal; pengontrol dengan `CanRumble == false` mengabaikan panggilan getar dengan rapi.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Panggil `gamepad.EnableFocusNavigation(cx)` untuk ikut serta dalam navigasi hentian fokus native dengan pengontrol (D-pad dan stik kiri memindahkan fokus, `ButtonSouth` mengaktifkan kontrol yang terfokus, dan `ButtonEast` memicu kembali). Tampilan gameplay aktif memanggil `gamepad.CaptureInput(cx)` untuk menjeda navigasi fokus selama tampilan tersebut terpasang.

## Layanan game

Paket `gameservices` menyediakan API netral penyedia untuk masuk pemain, pencapaian, papan peringkat, dan overlay native Game Center / Play Games jika `cx.Env().CanUseGameServices()` bernilai true. Setiap callback berjalan di goroutine engine sehingga dapat mengatur signal secara langsung tanpa memblokir frame.

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

`gameservices.ReportAchievement` menjepit progres ke `0..100` (`100` membuka pencapaian). `gameservices.LoadScores` membaca baris `gameservices.ScoreEntry` yang berperingkat untuk `Global` atau `Friends` selama `AllTime`, `Week`, atau `Today`, dan `gameservices.ShowAchievements` serta `gameservices.ShowLeaderboard` membuka overlay native platform. macOS, iOS, dan tvOS menjangkau GameKit melalui purego; Android akan menjangkau Play Games Services melalui hook runtime Java yang belum ada di runtime, sehingga untuk saat ini melaporkan `CanUseGameServices() == false`; Windows, Linux, web, watchOS, dan mini program melaporkan `CanUseGameServices() == false` dan menjawab `gameservices.ErrUnsupported`.

Dalam pengujian, aktifkan layanan game dengan `nsgotest.Environment(core.Environment{CanUseGameServices: true})` dan kendalikan tiruan terisolasi setiap aplikasi dengan `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements`, dan `App.GameServicesShownLeaderboards`.
