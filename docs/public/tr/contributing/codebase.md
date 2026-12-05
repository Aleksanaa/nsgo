---
title: Kod tabanı
description: NSGo'nun her parçasının nerede durduğu ve nedenini açıklayan belgeler.
group: Katkıda bulunma
order: 111
---

NSGo tek bir Go modülüdür. Uygulamalar paketlerini üstten içe aktarır; her platformun arka ucu en altta durur ve değişiklikleri yerel görünümlere dönüştürür.

## Paketler

| Paket | İçeriği |
| --- | --- |
| `nsgo` (kök) | `nsgo.Run` ve `nsgo.NewView` |
| `core` | Uygulamanın API'si: öğeler, stiller, sinyaller ve servisler; yerleşim ve metin |
| `base` | Stilsiz bileşenler |
| `ui` | Görünümü olan `base` bileşenleri |
| `mobile`, `desktop` | Yalnızca telefonların veya masaüstlerinin sahip olduğu şeyler |
| `nsgotest` | Kullanıcı gibi davranan testler |
| `internal/engine`, `internal/driver`, `internal/layout` | Motor, bağlama protokolü ve yerleşim |
| `internal/platform/<target>` | Bir hedefin arka ucu |
| `cmd/nsgo` | `nsgo` aracı |
| `examples/` | Galeri ve diğer uygulamalar |

Paketler yalnızca aşağı doğru içe aktarır; `internal/moduletest/layering_test.go` bunu denetler.

## Tasarım belgeleri

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) paketleri, iş parçacıklarını ve veri akışını haritalar ve `docs/architecture/` içindeki konuları listeler. Önce değiştirdiğiniz şeyin konusunu okuyun.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) her değişikliğin izlediği kuralları içerir. Başlıcaları:

- Her API'nin tek bir evi vardır: `core`, `base`, `ui`, `mobile` veya `desktop`.
- `base`'in görünümü yoktur; bir `ui` bileşeni, görünümü olan `base` biçimidir.
- `core` ve `base` içinde hiçbir şey cihaza göre kendiliğinden değişmez.
- Her platformda aynı yerel görünümler: birinin sahip olduğunu diğerleri taklit eder.
- Elle yazılmış C yok; derlemek için yalnızca macOS, Xcode ve Go.

Eksikler [yol haritasındadır](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
