---
title: Animation
description: Übergänge, animierte Werte, Layout-Animation und Bewegungsvorlagen.
group: Kernkonzepte
order: 30
---

Animationen laufen auf dem eigenen Frame-Takt der Plattform und kosten die Engine daher pro Frame nichts. Mit der Systemeinstellung für reduzierte Bewegung springen sie an ihr Ende.

## Übergänge

Die einfachste Animation: Eine `Transition` animiert den Stil einer View, wenn er sich ändert.

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` sagt, was sich bewegt; 0 bedeutet alles außer Größe und Position.

## Layout-Animation

`cx.AnimateLayout` animiert Verschiebungen, Einfügungen und Entfernungen der nächsten Änderung, wie `LayoutAnimation` in React Native:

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

`core.LayoutEaseInEaseOutPreset` und die anderen Vorlagen decken die üblichen Kurven ab.

## Animierte Werte

Ein `AnimatedValue` ist eine Zahl, die die Plattform bewegt. `Style.Animated` bindet Deckkraft, Position, Skalierung, Drehung und Farben daran.

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`, `Spring` und `Decay` bewegen einen Wert; `Sequence`, `Parallel`, `Stagger` und `Loop` kombinieren sie.
- `cx.StartAnimation` gibt einen Lauf zurück, den du mit `Stop` oder `Reset` steuern kannst.
- `core.Interpolate` bildet einen Wert auf einen anderen Bereich oder eine Farbe ab:

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

Um eine Zahl in einem Text zu animieren, ruft `cx.Tween` bei jedem Schritt eine Funktion auf:

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB can be freed", freed.Get()) }}
```

`cx.RequestAnimationFrame` führt eine Funktion im nächsten Frame aus, für Spielschleifen; `cx.SetPreferredFrameRate` setzt das Tempo.

## Bewegungsvorlagen

`core.Motion` spielt fertige Auftritte, Abgänge und Aufmerksamkeitseffekte, etwa `core.SlideInUp` und `core.FadeOut`:

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

Innerhalb einer `core.Presence` spielt eine View ihren Abgang, bevor sie verschwindet. `core.MotionPresets()` listet alle.

## Keyframes

`KeyframeAnimation` wiederholt Keyframes, etwa Tailwinds spin, ping, pulse und bounce:

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes: core.KeyframesPulse,
	Duration:  2 * time.Second,
	Iterations: 0, // forever
}}}
```

Gesten können ebenfalls Werte steuern: `View.PanValues`, `PinchValue` und `RotationValue` bewegen sie mit dem Finger.
