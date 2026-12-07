---
title: Bileşenler ve durum
description: Öğeler, bileşenler, sinyaller ve stiller.
group: Temel kavramlar
order: 20
---

## Öğeler

Ekran, düz Go yapıları olan öğelerden oluşan bir ağaçtır. `core`, `View`, `Text`, `Image`, `Scroll` ve `Input` gibi temel öğeleri içerir. `ui`, `Button` ve `Select` gibi stilli denetimleri içerir.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Diğer öğeler [web sayfalarını, videoyu ve kamerayı](web-views.md) gösterir.

## Bileşenler

Bileşen, bir kapsam alıp bir öğe döndüren bir fonksiyondur. **Bir kez** çalışır; sonradan değişenleri sinyaller yönetir.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Özellikleri olan bir bileşen, `Render` metoduna sahip bir türdür:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Sinyaller

Bir sinyal bir değer tutar. Onu okuyan bir fonksiyon, örneğin `ContentFunc`, değer değişince yeniden çalışır ve ekranın yalnızca o kısmı güncellenir.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

Bir liste için `core.NewCollection` her öğeyi kendi sinyalinde tutar; böylece bir öğeyi değiştirmek tek bir satırı günceller:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Sinyaller üzerine kurulu diğer durumlar:

- `core.NewSelector`: hangi anahtarın seçili olduğu; yalnızca değişen satırları günceller.
- `core.NewHistory`: geri alma ve yineleme içeren bir değer.
- `core.NewPersisted`: uygulamanın deposuna kaydedilen bir değer.
- `core.From`: dışarıdan gelen bir değer, örneğin başka bir goroutine'deki bir abonelik.

## Bağlam değerini okuma

`core.NewKey` bir bağlam anahtarı oluşturur. `key.Provide(cx, value)` değeri şu anda çalışan scope'a ve altındaki her şeye verir; `key.Use(cx)` çalışan scope'un üstündeki en yakın değeri, hiçbiri çalışmıyorsa `cx`'in üstündekini, o da yoksa anahtarın varsayılan değerini döndürür.

Başka bir scope alan bir fonksiyon, örneğin bir eklentininkini, ağacın başka bir bölümü çizilirken çalışabilir. O scope'tan okumak için `Use`'u onun `Run`'ı içinde çağırın:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` okumaları izlemez: anahtar bir sinyal tutuyorsa, çağıranın değişikliklerle güncellenmesi için `Run` döndükten sonra onun `Get`'ini çağırın.

## Stiller

`core.Style` CSS'i izler: flexbox ve grid, iç boşluk, köşeler, kenarlıklar, gölgeler ve daha fazlası. Öğeler Tailwind sınıflarını da alır:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

[Yerleşim](layout.md) ve [Stiller ve temalar](styles.md) bölümlerine bakın.

## Masaüstü uygulamaları

`nsgo.Run(Root)` tek bir pencere gösterir. Kendi pencerelerini, panellerini ve tepsi simgelerini açan bir masaüstü uygulaması bunun yerine uygulamaya ait bir fonksiyon geçirir: [Pencereler ve paneller](windows.md) bölümüne bakın.

## Terminal

`base/terminal` bir terminal çalıştırır: [Terminal](terminal.md) bölümüne bakın.
