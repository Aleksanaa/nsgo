---
title: Yerelleştirme
description: Bir uygulamanın mesajlarını çevirin ve gösterdiği dili izleyin.
group: Temel kavramlar
order: 33
---

## Mesajlar

Her dil için bir YAML dosyasını `nsgo.yaml`'ın yanındaki `locales/` dizinine ICU MessageFormat ile koyun:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` ve `test` her mesajı, uygulamanın dili değiştikçe onu izleyen `locales.Greeting(cx, "Ada")` gibi bir Go fonksiyonuna dönüştürür. `nsgo i18n` yalnızca bu adımı yapar.

- Mesajlar çoğulları, sayıları ve tarihleri biçimlendirir: `{d, date, medium}`.
- Bir `description` çevirmenlere yardımcı olur.
- `appName` uygulamayı her dilde adlandırır; `NSCameraUsageDescription` gibi bir anahtar o izin metnini çevirir ([izinler](permissions.md#kullanım-açıklamaları)).

## Dil

`cx.SetLocale("de")` bir dil seçer ve sağdan sola diller yerleşimi çevirir. `cx.SetLocale("")` yeniden sistemi izler.

Çevrilmemiş veya kesilmiş metni bulmak için bir sözde yerel ayar çalıştırın:

```sh
nsgo dev -lang en-XA
```

Her derleme `--nsgo-lang=en-XA` da alır.

## Haftalar, saatler ve ölçüler

`i18n.Regional(cx)`, kullanıcının haftanın ilk gününü, 12 veya 24 saatlik saatini ve birimlerini verir. Tarih seçiciler ve saat alanları onu izler. `i18n.RegionalOf(lang)`, takvim oluşturmak için ay ve gün adlarıyla birlikte bir dilin varsayılanlarını verir.

## NSGo'nun kendi sözcükleri

NSGo'nun bileşenleri zaten çevrilmiştir. Başka bir dil için, paket adını taşıyan bir anahtarı, örneğin `github.com/nsgo-dev/nsgo/base/locales`, mesajlarıyla birlikte kendi dosyanıza ekleyin. Bir bağımlılıkta dillerinizden biri eksik olduğunda `nsgo` uyarır; `nsgo.yaml` içindeki `i18n: { coverage: off }` bunu kapatır.
