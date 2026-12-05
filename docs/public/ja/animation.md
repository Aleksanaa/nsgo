---
title: アニメーション
description: トランジション、アニメーション値、レイアウトアニメーション、モーションのプリセット。
group: コアコンセプト
order: 30
---

アニメーションはプラットフォームのフレームクロックで動くので、エンジンにはフレームごとの負荷がかかりません。システムで視差効果を減らす設定がオンなら、アニメーションは最後の状態に飛びます。

## トランジション

いちばん簡単なアニメーションです。`Transition` はビューのスタイルが変わったときにアニメーションします。

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` で動かすものを指定します。0 はサイズと位置以外のすべてです。

## レイアウトアニメーション

`cx.AnimateLayout` は次の変更での移動、挿入、削除をアニメーションします。React Native の `LayoutAnimation` と同じです。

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

`core.LayoutEaseInEaseOutPreset` などのプリセットがよく使う曲線をカバーします。

## アニメーション値

`AnimatedValue` はプラットフォームが動かす数値です。`Style.Animated` で不透明度、位置、拡大縮小、回転、色をそれに結び付けます。

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`、`Spring`、`Decay` が値を動かし、`Sequence`、`Parallel`、`Stagger`、`Loop` で組み合わせます。
- `cx.StartAnimation` は `Stop` や `Reset` できる実行を返します。
- `core.Interpolate` は値を別の範囲や色に変換します。

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

テキストの数字をアニメーションするには、`cx.Tween` が各ステップの値で関数を呼びます。

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB can be freed", freed.Get()) }}
```

`cx.RequestAnimationFrame` は次のフレームで関数を実行し、ゲームループに使います。`cx.SetPreferredFrameRate` でペースを設定します。

## モーションのプリセット

`core.Motion` は `core.SlideInUp` や `core.FadeOut` などの既製の登場、退場、強調の効果を再生します。

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

`core.Presence` の中では、ビューは退場アニメーションを再生してから消えます。`core.MotionPresets()` で一覧できます。

## キーフレーム

`KeyframeAnimation` は Tailwind の spin、ping、pulse、bounce などのキーフレームを繰り返します。

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes: core.KeyframesPulse,
	Duration:  2 * time.Second,
	Iterations: 0, // forever
}}}
```

ジェスチャーでも値を動かせます。`View.PanValues`、`PinchValue`、`RotationValue` は指の動きに合わせて値を動かします。
