---
title: Mini oyunlar
description: Go oyunlarını WeChat ve Douyin mini oyunları olarak çalıştırın.
group: Derleme ve yayınlama
order: 90
---

Deneysel. Bir mini oyunun sayfası yoktur: Go tüm uygulamayı bir tuvale boyar, bu da gerçek zamanlı oyunlara uyar. Henüz hiçbir platform aracı bir mini oyun çalıştırmadı.

## Çalıştırmak

```sh
nsgo dev -target minigame_wechat
```

Douyin için `minigame_douyin`, ikisini birden derlemek için `minigame` kullanın. Bu, oyunu platformun geliştirici aracında açar. Onu [bir mini program](mini-programs.md#önizleme-ve-yükleme) gibi yükleyin.

## Ayarlamak

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # veya varsayılan portrait
  subpackages:                # 4 MB'lık ana paketin dışındaki varlıklar
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Bir mini oyunun kendi AppID'si vardır, mini programınınki değil. WeChat'in aracı AppID olmadan bir oyunu açmaz; o zamana kadar [sandbox](https://developers.weixin.qq.com/sandbox)'tan bir test AppID'si işinizi görür.

## Neler çalışır

- Atalet ve sekmeyle dokunmalar, uzun basışlar ve kaydırma
- Tuvaller, görseller, platform klavyesiyle metin alanları, ses, yazı tipleri, dokunsal geri bildirim, pano ve bağlantılar
- `net/http`, `fetch` ve `WebSocket`

Henüz değil: anında geçiş yapan geçişler; maskeler ve filtreler; geri düğmesi; tema değişiklikleri; `core.Download`; ve Douyin'de `Scope.Secrets`.

## Kapsülden kaçının

Ana makinenin menü ve kapat düğmeleri sağ üst köşeyi kaplar ve oradaki dokunmaları alır. Düğmelerinizi onların çerçevesi olan `miniprogram.MenuButton(cx)`'ın dışında tutun.

## Boyut

Ana paket en fazla 4 MB, oyunun tamamı WeChat'te 30 MB veya Douyin'de 20 MB tutar. `build` neyin fazla büyük olduğunu söyler.

Büyük varlıkları dosya, klasör veya `resources/` altındaki desene göre `subpackages`'a taşıyın. Bir alt paket, oyun dosyalarından birini ilk kez okuduğunda veya `preload: true` ile başlamadan önce yüklenir.

## Shader

Shader derleyen veya `gpu` kullanan bir oyun WebGL 2 ile çizer. Diğerleri 2B çizer ve yaklaşık 0,5 MB daha küçüktür. Kendiniz seçmek için `webgl: false` veya `true` ayarlayın.

- iOS'taki WeChat'te WebGL 2 yalnızca yüksek performans modunda vardır: MP konsolunda oyun için açın, `ios_high_performance: true` ayarlayın ve bir iPhone'da test edin.
- WebGL 2'nin başarısız olduğu yerde shader'lar hiçbir şey çizmez ve `Env.SupportsGPU()` false olur.

## Ağ

`net/http`, `fetch` ve `WebSocket` değişiklik olmadan çalışır. `https` ve `wss` alan adlarınızı MP konsolunda oyunun izin listesine ekleyin. WeChat `PATCH` göndermez ve en fazla 5 soket açık tutar.

## Arkadaş sıralaması

`minigame.friend_ranking: true` ayarlayın. Her oyuncunun skorunu `SetCloudStorage` ile kaydedin ve arkadaşlarınınkileri `ShowRanking` ile bir görsele çizin:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Oyunun kendi tuvallerini okumasını engellediği için varsayılan olarak kapalıdır. Douyin `wxgame` yerine `ttgame` kullanır. Reklamlar ve ödemeler gibi diğer ana makine API'leri [Mini programlar](mini-programs.md#mini-program-ve-mini-oyun-ana-makine-apileri) bölümündedir.
