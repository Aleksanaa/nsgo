---
title: Uzantılar ve eklentiler
description: nsgo'ya komut ekleyin, eklentilerle derlemelerine katılın ve bir modülün sabitlediği nsgo'yu çalıştırın.
group: Araç zinciri
order: 60
---

## Uzantılar

`nsgo X`, `X` yerleşik bir komut değilse git ve cargo gibi bir uzantı çalıştırır:

1. Modülün `go.mod`'unda, gerektirdiği sürümde `X` veya `nsgo-X` adlı bir araç.
2. Yoksa `PATH` içinde bir `nsgo-X` programı.

Bir kitaplık uzantıyı, komutun adını taşıyan bir Go main paketi olarak dağıtır. Uygulamalar onu `go get -tool example.com/maps/cmd/maps@latest` ile ekler, ardından `nsgo maps` çalıştırır. `nsgo help` bulduğu uzantıları listeler.

## Eklentiler

Bir eklenti `nsgo build`, `dev`, `check` ve `test`'e katılır: derlemelere dosya ekleyebilir, kendi dosyalarını yeniden yükleyebilir, denetimler ve testler ekleyebilir. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) bunlardan biridir. Onu modüle ekleyin ve `nsgo.yaml`'da etkinleştirin:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` bir çalıştırma için bir ayar belirler. `Handle`'ı `nsgo`'nun JSON isteklerini yanıtlayan `toolplugin` paketiyle bir eklenti yazın.

## Modülün nsgo'su

`go.mod`, projenin NSGo'sunu sabitler. Proje içinde başka bir sürümün kurulu `nsgo`'su sabitlenmiş olanı çalıştırır; böylece herkes aynı şekilde derler. `nsgo version` hangisinin çalıştığını söyler. `NSGO_NO_DELEGATE=1` bunun yerine kurulu olanı çalıştırır.
