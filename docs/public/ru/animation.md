---
title: Анимация
description: Переходы, анимированные значения, анимация раскладки и готовые движения.
group: Основные концепции
order: 30
---

Анимации идут по собственным часам кадров платформы, поэтому ничего не стоят движку на каждом кадре. При системной настройке «уменьшить движение» они сразу переходят к концу.

## Переходы

Простейшая анимация: `Transition` анимирует стиль представления, когда он меняется.

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` указывает, что движется; 0 означает всё, кроме размера и позиции.

## Анимация раскладки

`cx.AnimateLayout` анимирует перемещения, вставки и удаления следующего изменения, как `LayoutAnimation` в React Native:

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

`core.LayoutEaseInEaseOutPreset` и другие предустановки покрывают обычные кривые.

## Анимированные значения

`AnimatedValue` — число, которое двигает платформа. `Style.Animated` привязывает к нему прозрачность, позицию, масштаб, поворот и цвета.

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`, `Spring` и `Decay` двигают значение; `Sequence`, `Parallel`, `Stagger` и `Loop` их комбинируют.
- `cx.StartAnimation` возвращает запуск, который можно `Stop` или `Reset`.
- `core.Interpolate` отображает значение в другой диапазон или цвет:

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

Чтобы анимировать число в тексте, `cx.Tween` вызывает функцию на каждом шаге:

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB can be freed", freed.Get()) }}
```

`cx.RequestAnimationFrame` выполняет функцию на следующем кадре, для игровых циклов; `cx.SetPreferredFrameRate` задаёт темп.

## Готовые движения

`core.Motion` проигрывает готовые появления, исчезновения и эффекты внимания, например `core.SlideInUp` и `core.FadeOut`:

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

Внутри `core.Presence` представление проигрывает исчезновение перед уходом. `core.MotionPresets()` перечисляет их все.

## Ключевые кадры

`KeyframeAnimation` повторяет ключевые кадры, например spin, ping, pulse и bounce из Tailwind:

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes: core.KeyframesPulse,
	Duration:  2 * time.Second,
	Iterations: 0, // forever
}}}
```

Значения могут вести и жесты: `View.PanValues`, `PinchValue` и `RotationValue` двигают их вместе с пальцем.
