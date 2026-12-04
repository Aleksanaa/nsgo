---
title: Oyunlar
description: Bir uygulamayı oyun olarak işaretleyin, oyun kumandalarını okuyun, Game Center ve Play Games hizmetlerini kullanın.
group: Platform özellikleri
order: 72
---

Bir oyun için `nsgo.yaml` içinde `game: true` ayarlayın. Android uygulamayı oyun olarak sınıflandırır ve sistemin Oyun Kipi iyileştirmelerini kullanır. macOS ve iOS Oyun Kipini etkinleştirir, macOS varsayılan olarak Games kategorisini kullanır ve Linux masaüstü girdisine `Game` ekler. Açık bir `macos.category` veya `apple.info` içindeki Oyun Kipi anahtarı öncelik kazanır.

Uygulamanız bir donanım oyun kumandasını işlediğinde `gamepad: true` ayarlayın. Android hem oyun kumandasını hem de dokunmatik ekranı isteğe bağlı olarak bildirir. macOS, iOS ve tvOS Extended Gamepad profilini, tvOS ayrıca Siri Remote'un Micro Gamepad profilini bildirir; `apple.info` içindeki denetleyici anahtarları öncelik kazanır.

## Oyun kumandaları

`gamepad` paketi, bağlı oyun kumandalarını W3C Standard Gamepad düzeninde okur (`ButtonSouth`/`ButtonA`'dan `ButtonHome`'a, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` hedefin kumandaları destekleyip desteklemediğini bildirir (macOS, iOS, Windows, Linux, Android ve Gamepad API'sine sahip tarayıcılar).

`gamepad.Pads(cx)`, kumandalar bağlandığında veya bağlantısı kesildiğinde kapsamları yeniden oluşturan, ancak düğme veya çubuk değişikliklerinde yeniden oluşturmayan izlenen bir tepkisel okumadır. Her `gamepad.Pad`; `Family` değerini (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` veya `FamilyGeneric`; `gamepad.DetectFamily` ile de sınıflandırılır), platformun bildirdiği yerde USB `VendorID` ve `ProductID` değerlerini ve dokunsal motor desteği için `CanRumble`'ı sunar. Bir `RequestAnimationFrame` döngüsü içinde `gamepad.State(cx, id)`, ekran karesi başına bir kez anlık görüntüsü alınan kumandanın düğmelerini (`[0, 1]`, `>= 0.5` değerinde `Pad.Pressed` true) ve eksenlerini (`[-1, 1]`, negatif sol/yukarı ve pozitif sağ/aşağı) döndürür.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)`, düşük frekanslı (ağır/sol) ve yüksek frekanslı (hafif/sağ) titreşim motorlarını `[0, 1]` aralığına sınırlanmış yoğunluklarla çalıştırır; o kumandada çalışan herhangi bir titreşimin yerini alır ve `duration` sonunda, uygulama arka plana geçtiğinde veya odağı kaybettiğinde (`cx.Env().Lifecycle() != core.LifecycleActive`), `cx` atıldığında ya da kumandanın bağlantısı kesildiğinde otomatik olarak durur. `gamepad.StopRumble(cx, id)` titreşimi erken durdurur; `CanRumble == false` olan kumandalar titreşim çağrılarını sorunsuzca yoksayar.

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

Yerel odak duraklarında bir kumandayla gezinmeyi etkinleştirmek için `gamepad.EnableFocusNavigation(cx)`'i çağırın (D-pad ve sol çubuk odağı taşır, `ButtonSouth` odaklanmış denetimi etkinleştirir ve `ButtonEast` geri gitmeyi tetikler). Etkin oynanış görünümleri, bağlı oldukları sürece odak gezinmesini duraklatmak için `gamepad.CaptureInput(cx)`'i çağırır.

## Oyun hizmetleri

`gameservices` paketi, `cx.Env().CanUseGameServices()`'in true olduğu yerde oyuncu oturum açma, başarımlar, liderlik tabloları ve yerel Game Center / Play Games katmanları için sağlayıcıdan bağımsız bir API sağlar. Her geri çağırma motor goroutine'inde çalışır; böylece kareleri engellemeden sinyalleri doğrudan ayarlayabilir.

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

`gameservices.ReportAchievement` ilerlemeyi `0..100` aralığına sınırlar (`100` başarımın kilidini açar). `gameservices.LoadScores`, `AllTime`, `Week` veya `Today` süresi boyunca `Global` ya da `Friends` için sıralı `gameservices.ScoreEntry` satırlarını okur; `gameservices.ShowAchievements` ve `gameservices.ShowLeaderboard` ise platformun yerel katmanlarını açar. macOS, iOS ve tvOS GameKit'e purego aracılığıyla ulaşır; Android, Play Games Services'e henüz çalışma zamanında bulunmayan bir Java çalışma zamanı kancası aracılığıyla ulaşacaktır, bu nedenle şimdilik `CanUseGameServices() == false` bildirir; Windows, Linux, web, watchOS ve mini programlar `CanUseGameServices() == false` bildirir ve `gameservices.ErrUnsupported` yanıtını verir.

Testlerde oyun hizmetlerini `nsgotest.Environment(core.Environment{CanUseGameServices: true})` ile etkinleştirin ve her uygulamanın yalıtılmış sahte uygulamasını `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` ve `App.GameServicesShownLeaderboards` ile yönetin.
