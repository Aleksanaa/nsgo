---
title: Menulis komponen
description: Buat komponen yang dipasang orang lain di aplikasi mereka, seperti base dan ui milik NSGo dibuat.
group: Menulis komponen
order: 100
---

Halaman-halaman ini untuk penulis pustaka komponen, design system, atau satu view kompleks yang diimpor aplikasi sebagai paket Go. Baca dulu [Komponen dan state](../components.md) dan [Gaya dan tema](../styles.md).

## Sebuah komponen

Komponen adalah tipe dengan metode `Render`. Jadikan nilai nol setiap field sebagai kasus umum, karena aplikasi membiarkan field tidak diatur:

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

Aplikasi memakainya seperti elemen apa pun: `chips.Chip{Text: "New"}`.

## Perilaku dan tampilan

NSGo menyimpan setiap kontrol dalam dua lapisan, dan pustaka juga bisa:

- Komponen **tanpa gaya** menangani tekanan, keyboard, fokus, dan aksesibilitas, serta mengambil gaya setiap bagian dari aplikasi, seperti `base.Switch` ([Bagian dan state](parts.md)).
- Komponen **bergaya** membungkusnya dan hanya memilih gaya dari tema, seperti `ui.Switch` ([Tampilan dan tema](looks.md)).

Komponen tanpa perilaku, seperti badge, bisa hanya ada dalam bentuk bergaya.

## Sebuah paket

- Satu komponen per file, dinamai sesuai komponennya (`chip.go`).
- Komponen kompleks mendapat paket sendiri, yang API-nya tidak menyertakan namanya, seperti `dock.Area` di `base/dock`.
- Kata-kata masuk ke `locales/` milik paket ([Kata-kata, tes, dan penerbitan](shipping.md)).
- Jangan mengubah apa pun berdasarkan perangkat atas inisiatif sendiri: ukuran untuk ponsel adalah field yang diatur aplikasi.
