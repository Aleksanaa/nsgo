---
title: Animasyon
description: Geçişler, animasyonlu değerler, yerleşim animasyonu ve hazır hareketler.
group: Temel kavramlar
order: 30
---

Animasyonlar platformun kendi kare saatinde çalışır, bu yüzden motora kare başına maliyeti yoktur. Sistemin hareketi azaltma ayarı açıkken doğrudan sona atlarlar.

## Geçişler

En basit animasyon: bir `Transition`, bir görünümün stili değiştiğinde onu canlandırır.

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` neyin hareket edeceğini söyler; 0, boyut ve konum dışındaki her şey demektir.

## Yerleşim animasyonu

`cx.AnimateLayout`, sonraki değişikliğin taşımalarını, eklemelerini ve kaldırmalarını React Native'in `LayoutAnimation`'ı gibi canlandırır:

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

`core.LayoutEaseInEaseOutPreset` ve diğer hazır ayarlar yaygın eğrileri kapsar.

## Animasyonlu değerler

Bir `AnimatedValue`, platformun hareket ettirdiği bir sayıdır. `Style.Animated` opaklığı, konumu, ölçeği, dönüşü ve renkleri ona bağlar.

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`, `Spring` ve `Decay` bir değeri hareket ettirir; `Sequence`, `Parallel`, `Stagger` ve `Loop` onları birleştirir.
- `cx.StartAnimation`, `Stop` veya `Reset` yapabileceğiniz bir çalıştırma döndürür.
- `core.Interpolate` bir değeri başka bir aralığa veya renge eşler:

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

Metindeki bir sayıyı canlandırmak için `cx.Tween` her adımda bir fonksiyon çağırır:

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB can be freed", freed.Get()) }}
```

`cx.RequestAnimationFrame` oyun döngüleri için bir fonksiyonu sonraki karede çalıştırır; `cx.SetPreferredFrameRate` hızı ayarlar.

## Hazır hareketler

`core.Motion`, `core.SlideInUp` ve `core.FadeOut` gibi hazır giriş, çıkış ve dikkat efektlerini oynatır:

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

Bir `core.Presence` içinde, bir görünüm ayrılmadan önce çıkışını oynatır. `core.MotionPresets()` hepsini listeler.

## Anahtar kareler

`KeyframeAnimation`, Tailwind'in spin, ping, pulse ve bounce gibi anahtar karelerini tekrarlar:

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes: core.KeyframesPulse,
	Duration:  2 * time.Second,
	Iterations: 0, // forever
}}}
```

Hareketler de değerleri yönetebilir: `View.PanValues`, `PinchValue` ve `RotationValue` onları parmakla birlikte hareket ettirir.
