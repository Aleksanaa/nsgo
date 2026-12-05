---
title: Bileşen kopyalama
description: chat ve file-picker gibi bileşenleri nsgo add ile uygulamanıza kopyalayın ve güncel tutun.
group: Bileşenler
order: 53
---

Bir bileşeni yapılandırmak yerine değiştirmeniz gerektiğinde onu uygulamanıza kopyalayın. Kopya artık sizin Go kodunuzdur.

## Bir bileşen kopyalamak

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

NSGo'nun kopyalanabilir bileşenleri `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` ve `terminal`'dir. Her modül kendi bileşenlerini `nsgo-module.yaml` içinde bildirebilir; onları `nsgo add <module>#<component>` ile kopyalayın.

Kopyalar `nsgo.yaml`'ın yanındaki `components/<package>` içine gider. Klasörü `nsgo.yaml`'da değiştirin:

```yaml
components:
  dir: ui/components
```

`nsgo add` yazmadan önce planını gösterir. İndirmeyi doğrular, riskli kodu reddeder, içe aktarmaları kopyanın yoluna yeniden yazar, çevirilerini üretir ve gerekenleri `go.mod`'a ekler.

## Neyi değiştirdiğinizi görmek

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Her kopya, nereden geldiğini kaydeden ve `nsgo diff`'in karşılaştırdığı bir `nsgo-copy.yaml` içerir.

## Bir kopyayı güncellemek

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` düzenlemelerinizi korur: yalnızca yazarın değiştirdiği dosyalar güncellenir, yalnızca sizin değiştirdikleriniz kalır. İkiniz de bir dosyayı değiştirdiyseniz yazmadan durur; düzenlemelerinizi elle taşıyın:

1. `nsgo diff chat > chat.patch` düzenlemelerinizi kaydeder.
2. Çakışan dosyadaki düzenlemelerinizi geri alın.
3. `nsgo add chat@v0.5.0` yeni sürümü alır.
4. `chat.patch`'i yeniden uygulayın, ardından `nsgo diff chat` ve `nsgo check` çalıştırın.

## NSGo güncellendiğinde

NSGo API'sini değiştirdikten sonra bir kopya derlenmeyebilir. `nsgo add`, bir kopyayı bozacak bir yükseltmeden önce uyarır. `nsgo check`, bir kopyanın sürümü `go.mod`'un gerektirdiğinden farklıysa uyarır ve derlenemeyen kopyayı, güncelleme komutlarıyla birlikte adlandırır.

## Lisanslar

Lisans dosyaları kopyayla birlikte gider ve `nsgo build` kopyayı `THIRD_PARTY_NOTICES.txt` içinde listeler. `chat` gibi Apache-2.0 bileşenlerinde değiştirdiğiniz dosyaları işaretleyin; `nsgo diff -stat` onları listeler.
