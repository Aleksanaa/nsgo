---
title: Bagian dan state
description: Jangan simpan state milik aplikasi, beri gaya setiap bagian, dan beri tahu teknologi bantu apa komponennya.
group: Menulis komponen
order: 101
---

Halaman ini membangun `Toggle`, pil yang menyala atau mati, dengan cara `base` membangun kontrolnya.

## Nilai terkendali

Kontrol tidak menyimpan nilai milik aplikasi: aplikasi meneruskannya sebagai fungsi dan mengaturnya di callback.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Aplikasi menyimpan nilainya di sinyal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Bagian

Setiap bagian menerima `Class`, `Style`, dan `StyleFunc`, yang dinamai sesuai bagiannya (`DotClass`, `DotStyle`, `DotStyleFunc`). Bagian menerima state kontrol lewat `PartStates`, sehingga kelas `checked:` berlaku padanya sementara pembaca layar melihat satu kontrol:

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Aplikasi bisa memberinya gaya hanya dengan kelas:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Aksesibilitas

Akar kontrol menyatakan apa ia: `Role`, `Label`, `Hint`, dan `Checked`, `Selected`, `Disabled`, `Invalid`, atau `Expanded`. Bagian-bagiannya diam. Kontrol yang ditelusuri dengan tombol panah adalah satu perhentian Tab. Lihat [Aksesibilitas](../accessibility.md).

## Yang diteruskan

Teruskan `OnLayout`, `Tooltip`, dan `TestID` ke view akar, agar aplikasi bisa mengukur, menjelaskan, dan mengujinya. Jadikan callback opsional: `OnChange` bernilai nil menampilkan nilai tanpa mengubahnya.
