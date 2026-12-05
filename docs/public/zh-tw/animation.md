---
title: 動畫
description: 過渡、動畫值、版面配置動畫和動效預設。
group: 核心概念
order: 30
---

動畫執行在平台自己的幀時鐘上，引擎每幀不需要做任何工作。系統開啟減弱動態效果時，動畫直接跳到終點。

## 過渡

最簡單的動畫：`Transition` 在檢視樣式變化時做動畫。

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` 指定哪些屬性動；0 表示除尺寸和位置外的所有屬性。

## 版面配置動畫

`cx.AnimateLayout` 讓下一次變化中的移動、插入和刪除帶上動畫，類似 React Native 的 `LayoutAnimation`：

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

`core.LayoutEaseInEaseOutPreset` 等預設覆蓋常用的曲線。

## 動畫值

`AnimatedValue` 是由平台推動的數值。`Style.Animated` 把不透明度、位置、縮放、旋轉和顏色繫結到它。

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`、`Spring` 和 `Decay` 推動一個值；`Sequence`、`Parallel`、`Stagger` 和 `Loop` 組合它們。
- `cx.StartAnimation` 返回一次執行，可以 `Stop` 或 `Reset`。
- `core.Interpolate` 把一個值對映到另一個範圍或顏色：

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

要讓文字中的數字動起來，`cx.Tween` 會用每一步的值呼叫函式：

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB 可釋放", freed.Get()) }}
```

`cx.RequestAnimationFrame` 在下一幀執行函式，用於遊戲迴圈；`cx.SetPreferredFrameRate` 設定幀率。

## 動效預設

`core.Motion` 播放現成的入場、出場和強調效果，比如 `core.SlideInUp` 和 `core.FadeOut`：

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

在 `core.Presence` 中，檢視會先播放出場動畫再離開。`core.MotionPresets()` 列出全部預設。

## 關鍵幀

`KeyframeAnimation` 重複播放關鍵幀，比如 Tailwind 的 spin、ping、pulse 和 bounce：

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes:  core.KeyframesPulse,
	Duration:   2 * time.Second,
	Iterations: 0, // 永遠
}}}
```

手勢也能推動數值：`View.PanValues`、`PinchValue` 和 `RotationValue` 隨手指移動它們。
