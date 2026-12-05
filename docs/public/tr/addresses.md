---
title: Uygulama adresleri
description: Bir web uygulamasının adresini tarayıcı geçmişi üzerinden okuyun ve güncelleyin.
group: Temel kavramlar
order: 34
---

## Adresi okumak ve ayarlamak

`cx.AppURL()`, uygulamanın `/films/42` gibi adresini okur. Web'de bu sayfanın URL'sidir; böylece yeniden yükleme veya paylaşılan bir bağlantı aynı ekranı açabilir. Bir adresin hangi ekranı göstereceğine uygulama karar verir.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` geçerli tarayıcı girdisini değiştirir; `HistoryPush` bir girdi ekler.
- `cx.OnAppURLChange` geri, ileri ve adres düzenlemelerini dinler.
- Tarayıcının geri düğmesi yine modalları kapatır ve yığınlardan sayfa çıkarır.

Diğer platformlarda `AppURL`, uygulamayı açan son bağlantıyı tutar.

## Derin bağlantıları sunmak

`/films/42` gibi yollar için uygulamanın nerede yayınlandığını ayarlayın ve sunucunun uygulama rotalarına `index.html` ile yanıt vermesini sağlayın:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
