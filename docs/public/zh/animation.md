---
title: 动画
description: 过渡、动画值、布局动画和动效预设。
group: 核心概念
order: 30
---

动画运行在平台自己的帧时钟上，引擎每帧不需要做任何工作。系统开启减弱动态效果时，动画直接跳到终点。

## 过渡

最简单的动画：`Transition` 在视图样式变化时做动画。

```go
core.View{Style: core.Style{
	Background:  core.RGB(0xffffff),
	CornerRadius: 12,
	Transition:  core.Transition{Duration: 200 * time.Millisecond, Properties: core.TransitionBackground | core.TransitionTransform},
	Transform:   core.Transform{Scale: 1},
	Hover:       &core.Style{Transform: core.Transform{Scale: 1.02}, Background: core.RGB(0xf5f5f5)},
}}
```

`Properties` 指定哪些属性动；0 表示除尺寸和位置外的所有属性。

## 布局动画

`cx.AnimateLayout` 让下一次变化中的移动、插入和删除带上动画，类似 React Native 的 `LayoutAnimation`：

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

`core.LayoutEaseInEaseOutPreset` 等预设覆盖常用的曲线。

## 动画值

`AnimatedValue` 是由平台推动的数值。`Style.Animated` 把不透明度、位置、缩放、旋转和颜色绑定到它。

```go
fade := core.NewAnimatedValue(cx, 0)
cx.StartAnimation(core.Timing(fade, 1, core.TimingConfig{
	Duration: 300 * time.Millisecond,
	Easing:   core.EaseOut,
}), nil)

core.View{Style: core.Style{Animated: &core.AnimatedStyle{Opacity: fade}}}
```

- `Timing`、`Spring` 和 `Decay` 推动一个值；`Sequence`、`Parallel`、`Stagger` 和 `Loop` 组合它们。
- `cx.StartAnimation` 返回一次运行，可以 `Stop` 或 `Reset`。
- `core.Interpolate` 把一个值映射到另一个范围或颜色：

```go
angle := core.Interpolate(scroll, core.Interpolation{
	Input:  []float64{0, 240},
	Output: []float64{0, 90},
	Easing: core.EaseOut,
})
```

要让文本中的数字动起来，`cx.Tween` 会用每一步的值调用函数：

```go
freed := core.NewSignal(cx, 0.0)
cx.Tween(0, 18.7, core.TimingConfig{Duration: 600 * time.Millisecond, Easing: core.BezierEasing(core.EaseOut)}, freed.Set, nil)

core.Text{ContentFunc: func() string { return fmt.Sprintf("%.1f GB 可释放", freed.Get()) }}
```

`cx.RequestAnimationFrame` 在下一帧运行函数，用于游戏循环；`cx.SetPreferredFrameRate` 设置帧率。

## 动效预设

`core.Motion` 播放现成的入场、出场和强调效果，比如 `core.SlideInUp` 和 `core.FadeOut`：

```go
enter := core.SlideInUp.Spec()
motion := core.NewMotion(cx, &enter)
motion.Exit(core.FadeOut.Spec())

core.View{Style: core.Style{Animated: motion.Style()}, Children: content}
```

在 `core.Presence` 中，视图会先播放出场动画再离开。`core.MotionPresets()` 列出全部预设。

## 关键帧

`KeyframeAnimation` 重复播放关键帧，比如 Tailwind 的 spin、ping、pulse 和 bounce：

```go
core.View{Style: core.Style{Animation: core.KeyframeAnimation{
	Keyframes:  core.KeyframesPulse,
	Duration:   2 * time.Second,
	Iterations: 0, // 永远
}}}
```

手势也能推动数值：`View.PanValues`、`PinchValue` 和 `RotationValue` 随手指移动它们。
