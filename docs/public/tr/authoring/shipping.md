---
title: Sözcükler, testler ve yayınlama
description: Bir bileşenin söylediklerini çevirin, onu bir kullanıcı gibi test edin ve diğer uygulamalara sunun.
group: Bileşen yazma
order: 104
---

## Sözcükler

Bir bileşen, ekran okuyucu etiketleri gibi sözcüklerini dize sabitleriyle değil, paketinin katalogları üzerinden söyler:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` mesaj başına bir fonksiyon yazar: `locales.Clear(cx)` onu uygulamanın dilinde söyler. Uygulamaların yalnızca Go ile derlenmesi için `catalog_gen.go`'yu commit'leyin ve çevirdiğiniz her dil için bir dosya ekleyin. Uygulamalar başka diller sağlayabilir ([NSGo'nun kendi sözcükleri](../localization.md#nsgonun-kendi-sözcükleri)).

## Testler

Bileşeni küçük bir köke bağlayın ve onu rol ve metinle kullanın:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

Kitaplığın kökünden `nsgo test` her paketi test eder; `-target macos` aynısını bir pencerede yapar. Koda sabitlenmiş renkleri ve sözcükleri yakalamak için iki görünümü ve `-lang en-XA`'yı test edin.

## Yayınlama

Bir kitaplık bir Go modülüdür; uygulamalar onu `nsgo add <module>` ile ekler. Kendi görünümü olan uygulamalar stil içe aktarmasın diye stilsiz ve stilli biçimleri ayrı paketlerde tutun.

`nsgo add <name>`'in bulması için NSGo'nun dizininde listelemek istiyorsanız onu [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml)'a ekleyen bir pull request açın. Etiketli bir sürüm, yönlendirmesiz bir modül yolu, uygulamaları yayınlanmış bir NSGo'da tutan bağımlılıklar ve bir SPDX lisansı gerekir. Haftalık bir iş akışı her girdiyi denetler. Ekipler kendi [kayıt defterlerini](../libraries.md#özel-kayıt-defterleri) çalıştırabilir.

### Modül manifesti

`go.mod`'un yanındaki isteğe bağlı bir `nsgo-module.yaml`, uygulamaların bilmesi gerekenleri `nsgo add` ve `nsgo check`'e söyler:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: uygulamaların içe aktardığı paketler; `nsgo add` onların içe aktarma satırlarını yazdırır.
- `targets`: kitaplığın çalıştığı yerler; `nsgo check` diğer hedefler için uyarır.
- `notes`: `nsgo add`'in gösterdiği, lisans yükümlülükleri gibi düz metin.
- `components`: uygulamaların [kopyalayabileceği](../copying-components.md) paketler.

### Kopyalanabilir bileşenler

`nsgo check`, bildirilen her bileşene `nsgo add`'in kopyalarken uyguladığı kuralları uygular:

- **Dosyalar**: kökte ve `locales/` içinde Go, kataloglar, görseller, yazı tipleri, sesler, lisanslar ve bir README. Assembly, C, WebAssembly veya iç içe modül yok.
- **Sınırlar**: 256 dosya, her biri 1 MiB, toplam 4 MiB, UTF-8 metin.
- **Go**: cgo yok, bir kopyanın ulaşamayacağı `internal` içe aktarmaları yok ve `locales/` içindeki `go tool nsgo i18n` dışında `//go:generate` yok.
- **İşaretlenenler**, `nsgo add -y`'nin reddettiği: görünmez denetim karakterleri, ASCII olmayan tanımlayıcılar ve `unsafe`, `syscall`, `purego`, `os/exec` veya `plugin` içe aktarmaları.
