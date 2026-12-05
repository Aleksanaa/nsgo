---
title: Bileşen yazma
description: NSGo'nun base ve ui paketlerinin yapıldığı gibi, başkalarının uygulamalarına koyduğu bileşenler yapın.
group: Bileşen yazma
order: 100
---

Bu sayfalar bileşen kitaplıklarının, tasarım sistemlerinin veya uygulamaların Go paketi olarak içe aktardığı karmaşık bir görünümün yazarları içindir. Önce [Bileşenler ve durum](../components.md) ile [Stiller ve temalar](../styles.md) bölümlerini okuyun.

## Bir bileşen

Bir bileşen, `Render` metoduna sahip bir türdür. Uygulamalar alanları ayarlanmamış bıraktığı için her alanın sıfır değerini olağan durum yapın:

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

Bir uygulama onu her öğe gibi kullanır: `chips.Chip{Text: "New"}`.

## Davranış ve görünüm

NSGo her denetimi iki katmanda tutar; bir kitaplık da tutabilir:

- **Stilsiz** bir bileşen basışlara, klavyeye, odağa ve erişilebilirliğe sahiptir ve her parçanın stilini uygulamadan alır; `base.Switch` gibi ([Parçalar ve durumlar](parts.md)).
- **Stilli** bir bileşen onu sarar ve yalnızca temadan stil seçer; `ui.Switch` gibi ([Görünümler ve temalar](looks.md)).

Rozet gibi davranışı olmayan bir bileşen yalnızca stilli olarak var olabilir.

## Bir paket

- Dosya başına bir bileşen, onun adıyla (`chip.go`).
- Karmaşık bir bileşen kendi paketini alır; API'si onun adını içermez, `base/dock` içindeki `dock.Area` gibi.
- Sözcükler paketin `locales/` dizinine gider ([Sözcükler, testler ve yayınlama](shipping.md)).
- Cihaza göre kendiliğinden hiçbir şey değiştirmeyin: telefonlar için bir boyut, uygulamanın ayarladığı bir alandır.
