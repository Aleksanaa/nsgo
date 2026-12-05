---
title: Kitaplıklar
description: nsgo add ve nsgo remove ile Go kitaplıkları ekleyin ve kaldırın.
group: Araç zinciri
order: 57
---

## Kitaplık eklemek

`nsgo add`, önce planını gösteren bir `go get`'tir:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Plan, her modülün sürümünü, sahibini ve lisanslarını, yerel kitaplıklarını ve `go.mod` ile `go.sum`'ın alacağı satırları gösterir:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Yazmadan önce sorar; `-y` sormadan uygular.
- `media` gibi kısa adlar NSGo'nun yerleşik dizininden gelir.
- Lisansı uygulamanın `licenses` politikasını ihlal eden, daha yeni bir Go gerektiren kitaplıkları ve NSGo'yu yayınlanmış sürümlerinin dışına taşımayı reddeder.
- Kesilirse hiçbir şey yazmaz.

### Özel kayıt defterleri

Ekibinizin kitaplıklarını `nsgo.yaml`'da adlandırın:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Bir kayıt defteri, her biri `name`, `module`, `description` ve `license` içeren `items`'tan oluşan bir YAML dosyasıdır. Uzak olanlar çevrimdışı kullanım için önbelleğe alınır.

## Kitaplık kaldırmak

Bir kitaplığı artık hiçbir şey içe aktarmıyorsa kaldırın:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

`go mod tidy`'yi önizler ve bir paket kitaplığı hâlâ içe aktarıyorsa reddeder.

## Go paketlerinden kitaplıklar

Uygulamalar cgo olmadan derlenir. Yerel bir kitaplığa ihtiyaç duyan bir kitaplık onu `nsgo-natives.yaml` ile önceden derlenmiş olarak dağıtır; NSGo da uygulama yazarına adım bırakmadan kopyalar, imzalar ve paketler ([Yerel kitaplıklar](native-libraries.md)).
