---
title: Tata letak
description: Flexbox, grid, ukuran, dan posisi, dengan area aman dan keyboard.
group: Konsep inti
order: 21
---

## Kotak

Setiap elemen adalah kotak dalam flexbox, secara bawaan berupa kolom, seperti di React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row`, atau bentuk `Reverse`-nya; `Wrap` mengalirkan anak ke baris berikutnya.
- `JustifyContent` menempatkan anak di sepanjang sumbu, `AlignItems` melintang, `AlignSelf` untuk satu anak.
- `Gap` memberi jarak. `Padding` dan `Margin` menerima `core.All`, `core.Symmetric`, atau `core.Edges`.

## Ukuran

`Width`, `Height`, serta `Min` dan `Max`-nya menerima `core.Pt` untuk poin atau `core.Pct` untuk persentase induk. `FlexGrow` mengambil ruang kosong.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Tanpa ukuran, kotak mengambil ukuran isinya.
- Kotak yang membesar juga bisa menyusut, begitu pula scroll view dan kotak di sekitarnya, sehingga daftar tetap bisa digulir seberapa pun dalamnya.
- Agar teks dalam baris bisa terbungkus, beri `FlexGrow: 1` atau `FlexShrink: core.Shrink(1)`.
- `AspectRatio` adalah lebar dibagi tinggi. `AutoMargin` mendorong kotak ke satu sisi.
- Layar yang mengisi jendela memakai `FlexGrow: 1`.

## Grid

`DisplayGrid` memakai CSS grid, dengan sintaks track CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` membuat kolom sebanyak yang muat.

## Posisi

`Absolute` mengeluarkan kotak dari alur dan menempatkannya dengan `Top`, `Right`, `Bottom`, dan `Left` di leluhur terposisi terdekat. `Fixed` menempatkannya di jendela, apa pun yang digulir; `Sticky` menyematkannya di scroll view terdekat.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` menumpuk saudara. `Overflow` memotong anak. `DisplayNone` menghapus kotak dari tata letak.

## Area aman dan keyboard

`PaddingEnv` menambahkan area aman atau keyboard ke satu sisi, sehingga konten menghindari notch dan tetap di atas keyboard saat keyboard bergerak.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` mencakup semua sisi. `cx.Env().SafeArea()` dan `cx.Env().KeyboardHeight()` membaca nilainya di kode.

Di perangkat lipat, `cx.Env().Geometry()` mendaftar area yang dibagi lipatan pada jendela, dan seberapa terbuka perangkat. Tidak ada yang berubah sendiri: aplikasi memilih panelnya.

## Kanan ke kiri

`LayoutDirection` menata subpohon dari kanan ke kiri. Kiri dan kanan di padding, margin, dan posisi berarti awal dan akhir, sehingga bertukar; `PhysicalEdges` menjaganya tetap.

## Kelas Tailwind

`Class` menerima kelas Tailwind, dengan breakpoint yang mengikuti jendela:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` hingga `2xl:` berlaku mulai lebar 40 hingga 96 rem. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:`, dan lainnya mengikuti lingkungan. Kelas digabung di bawah `Style`.
