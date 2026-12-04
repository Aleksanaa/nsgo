---
title: HarmonyOS
description: Bir Go uygulamasının HarmonyOS önizlemesini derleyin ve HAP’ını imzalayın.
group: Derleme ve yayınlama
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos`, `dist/releases` içine `<name>-<version>-harmonyos.hap` yazar. Motor ArkWeb içinde WebAssembly olarak çalışır ve bir ArkTS konağı bağladıklarını ArkUI görünümleriyle çizer; böylece metin, alanlar, kaydırma ve iletişim kutuları sistemin kendisininkiler olur. `PATH` üzerinde `hdc` varken `-run` HAP'ı bağlı cihaza veya öykünücüye kurar ve başlatır; `nsgo test -target harmonyos` bir uygulamanın testlerini bir öykünücüde imzasız bir HAP'tan ayrı bir `.nsgotest` paket kimliği altında çalıştırır ve kurulu uygulamanın kullanılabilir kalması için çalıştırmadan sonra o test HAP'ını kaldırır.

ArkTS konağını şablonlardan derlemek ve paket adı olarak uygulamanın `id` değerini kullanmak için `PATH` üzerine `hvigorw` koyun ve `OHOS_BASE_SDK_HOME` değişkenini şablonların derleme ve hedef SDK sürümü olan API 26 (`26.0.0`) içeren bir OpenHarmony SDK'sına ayarlayın. `build.harmonyos_bundles` varsayılan `auto`, SDK gerektiren `exact` veya kimliği işlenmiş (committed) konağın sabit uzunluğuna dolduran ve SDK gerektirmeyen `padded` seçeneğini seçer. Hedef testler aynı ayarı kullanır ve hangi konağı paketlediklerini yazdırır. `harmonyos.permissions` uygulamanın istediği `MICROPHONE` ve `CAMERA` gibi `ohos.permission` adlarını listeler ve `widget.title` ana ekran kartının gösterdiği başlıktır.

HarmonyOS bir önizlemedir. Öykünücüler imzasız HAP'lar kurabilir. [Mimari notları](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) önizlemenin çizdiği ArkUI özelliklerini listeler.

## İmzalı HAP'lar

Bir HAP'ı AppGallery Connect materyallerinizle imzalamak için `harmonyos.signing` ayarlayın. Bir Huawei telefona doğrudan kurulum o cihaz için bir hata ayıklama sertifikası ve profili gerektirir. Dağıtım için sürüm materyallerini kullanın. [Huawei imzalama kılavuzu](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Yollar `nsgo.yaml`'a göredir. Ortamda `NSGO_HARMONY_KEYSTORE_PASSWORD` ve `NSGO_HARMONY_KEY_PASSWORD` ayarlayın. İmzalama SDK'nın `hap-sign-tool.jar` aracını ve `JAVA_HOME` veya `PATH`'ten Java'yı kullanır. Derleme profille eşleşmesi için uygulamanın tam `id`'sini korur; dolayısıyla imzalama `auto` kipinde bile SDK ve `hvigorw` gerektirir. Uygulama dizininde çalıştırılan `go tool nsgo doctor`, parolalar olmadan imzalama yapılandırmasını ve profil paket adını denetler. `build -run` imzalı HAP'ı `hdc`'ye verir.
