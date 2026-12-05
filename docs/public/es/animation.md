---
title: Animación
description: Transiciones, valores animados, animación de diseño y presets de movimiento.
group: Conceptos básicos
order: 30
---

Las animaciones se ejecutan en el reloj de fotogramas de la plataforma, así que no le cuestan nada al motor por fotograma. Con el ajuste del sistema de reducir movimiento, saltan a su final.

## Transiciones

La animación más sencilla: una `Transition` anima el estilo de una vista cuando cambia.

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` dice qué se mueve; 0 significa todo menos tamaño y posición.

## Animación de diseño

`cx.AnimateLayout` anima los movimientos, inserciones y eliminaciones del siguiente cambio, como `LayoutAnimation` de React Native:

```go
cx.AnimateLayout(core.LayoutAnimation{
	Update: &core.LayoutTransition{
		Curve:        core.LayoutSpring,
		Response:     280 * time.Millisecond,
		DampingRatio: 0.85,
	},
})
open.Set(!open.Get())
```

`core.LayoutEaseInEaseOutPreset` y los demás presets cubren las curvas habituales.

## Valores animados

Un `AnimatedValue` es un número que mueve la plataforma. `Style.Animated` le vincula opacidad, posición, escala, rotación y colores.

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`, `Spring` y `Decay` mueven un valor; `Sequence`, `Parallel`, `Stagger` y `Loop` los combinan.
- `cx.StartAnimation` devuelve una ejecución que puedes detener con `Stop` o reiniciar con `Reset`.
- `core.Interpolate` convierte un valor a otro rango o a un color:

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

Para animar un número en un texto, `cx.Tween` llama a una función con cada paso:

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB can be freed", freed.Get()) }}
```

`cx.RequestAnimationFrame` ejecuta una función en el siguiente fotograma, para bucles de juego; `cx.SetPreferredFrameRate` fija el ritmo.

## Presets de movimiento

`core.Motion` reproduce entradas, salidas y efectos de atención ya hechos, como `core.SlideInUp` y `core.FadeOut`:

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

Dentro de un `core.Presence`, una vista reproduce su salida antes de irse. `core.MotionPresets()` los lista todos.

## Fotogramas clave

`KeyframeAnimation` repite fotogramas clave, como spin, ping, pulse y bounce de Tailwind:

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes: core.KeyframesPulse,
	Duration:  2 * time.Second,
	Iterations: 0, // forever
}}}
```

Los gestos también mueven valores: `View.PanValues`, `PinchValue` y `RotationValue` los mueven con el dedo.
