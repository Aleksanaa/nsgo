---
title: Slider
description: Um valor, ou um intervalo, ao longo de um trilho.
group: Componentes
order: 47
---

`ui.Slider` escolhe um valor arrastando ou com as setas.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Um intervalo

`High` e `OnHighChange` adicionam um segundo botão:

```go preview=slider/range
price := core.NewSignal(cx, 20.0)
ceiling := core.NewSignal(cx, 80.0)
ui.Slider{
	Value: price.Get, OnChange: price.Set,
	High: ceiling.Get, OnHighChange: ceiling.Set,
	Min: 0, Max: 100, Step: 1,
	Label: "Price", LowLabel: "Minimum", HighLabel: "Maximum",
}
```

## Passos e rótulos

`Step` arredonda o valor; 0 permite qualquer valor. `ValueText` é o que os leitores de tela dizem:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` e `MinFunc` seguem sinais, como a duração de um vídeo depois de carregado:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertical

`Axis: base.Vertical` o deixa em pé; dê a ele uma altura. `Inverted` inverte as pontas.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Precisa de aparência própria? Use [`base.Slider`](../authoring/base.md#slider).
