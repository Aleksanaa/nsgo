---
title: HarmonyOS
description: HarmonyOS için bir Go uygulaması derleyin ve HAP'ini imzalayın.
group: Derleme ve yayınlama
order: 91
---

Deneysel. Uygulama WebAssembly olarak çalışır ve görünümlerini ArkUI çizer; bu yüzden metin, alanlar ve kaydırma sistemindir.

## Çalıştırmak

```sh
nsgo build -target harmonyos -run
```

Bu, `dist/releases` içine bir `.hap` yazar ve `PATH`'te `hdc` varsa onu bağlı cihaza veya öykünücüye kurup başlatır. `nsgo test -target harmonyos` testleri bir öykünücüde çalıştırır.

- Uygulamanın `id`'sini paket adı olarak kullanmak için `hvigorw`'u `PATH`'e koyun ve `OHOS_BASE_SDK_HOME`'u API 26'lı bir OpenHarmony SDK'sına yönlendirin. Olmazsa `build.harmonyos_bundles` kimliği SDK olmadan tamamlar.
- `harmonyos.permissions`, uygulamanın istediklerini, örneğin `MICROPHONE`'u listeler.
- [Mimari notları](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) ArkUI'nin neleri çizdiğini listeler.

## İmzalı HAP'ler

Öykünücüler imzasız HAP'leri kurar; telefonlar onların AppGallery Connect'ten alınan malzemelerle imzalanmasını gerektirir ([Huawei'nin kılavuzu](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

`NSGO_HARMONY_KEYSTORE_PASSWORD` ve `NSGO_HARMONY_KEY_PASSWORD`'u ayarlayın. İmzalama SDK'yı, `hvigorw`'u ve Java'yı gerektirir. `nsgo doctor` kurulumu denetler.
