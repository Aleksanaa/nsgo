---
title: Komponen dan state
description: Elemen, komponen, sinyal, dan gaya.
group: Konsep inti
order: 20
---

## Elemen

Layar adalah pohon elemen, yaitu struct Go biasa. `core` memiliki elemen dasar, seperti `View`, `Text`, `Image`, `Scroll`, dan `Input`. `ui` memiliki kontrol bergaya, seperti `Button` dan `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Elemen lain menampilkan [halaman web, video, dan kamera](web-views.md).

## Komponen

Komponen adalah fungsi yang menerima scope dan mengembalikan elemen. Ia berjalan **sekali**; sinyal mengendalikan apa yang berubah kemudian.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Komponen dengan props adalah tipe dengan metode `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Sinyal

Sinyal menyimpan sebuah nilai. Fungsi yang membacanya, seperti `ContentFunc`, berjalan lagi saat nilainya berubah, dan hanya bagian layar itu yang diperbarui.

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

Untuk daftar, `core.NewCollection` menyimpan setiap item dalam sinyalnya sendiri, sehingga mengubah satu item hanya memperbarui satu baris:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

State lain yang dibangun di atas sinyal:

- `core.NewSelector`: kunci mana yang dipilih, hanya memperbarui baris yang berubah.
- `core.NewHistory`: nilai dengan urungkan dan ulangi.
- `core.NewPersisted`: nilai yang disimpan di penyimpanan aplikasi.
- `core.From`: nilai dari luar, seperti langganan di goroutine lain.

## Membaca nilai konteks

`core.NewKey` membuat kunci konteks. `key.Provide(cx, value)` memberikan nilai ke scope yang sedang berjalan dan semua di bawahnya; `key.Use(cx)` mengembalikan nilai terdekat di atas scope yang sedang berjalan, atau di atas `cx` bila tidak ada yang berjalan, atau nilai bawaan kunci.

Fungsi yang menerima scope lain, misalnya milik ekstensi, bisa berjalan saat bagian lain dari pohon sedang dirender. Untuk mencari dari scope itu, panggil `Use` di dalam `Run`-nya:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` tidak melacak pembacaan: jika kunci menyimpan sinyal, panggil `Get`-nya setelah `Run` kembali agar pemanggil diperbarui saat nilainya berubah.

## Gaya

`core.Style` mengikuti CSS: flexbox dan grid, padding, sudut, garis tepi, bayangan, dan lainnya. Elemen juga menerima kelas Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Lihat [Tata letak](layout.md) dan [Gaya dan tema](styles.md).

## Aplikasi desktop

`nsgo.Run(Root)` menampilkan satu jendela. Aplikasi desktop yang membuka jendela, panel, dan ikon tray sendiri memberikan fungsi aplikasi sebagai gantinya: lihat [Jendela dan panel](windows.md).

## Terminal

`base/terminal` menjalankan terminal: lihat [Terminal](terminal.md).
