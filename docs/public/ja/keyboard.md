---
title: キーボードとポインタ
description: キーボードショートカット、ショートカットの記録、キーのポーリング、マウスボタン、ポインタロック。
group: プラットフォーム機能
order: 64
---

## ショートカット

`cx.OnKey` は所有者が表示されているあいだショートカットを割り当てます。複数ストロークの並びも使えます。

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` は Apple プラットフォームでは Command、ほかでは Control です。
- `cx.OnKeyWith` はオプションを取り、`Title` は iPad のキーボードメニューにショートカットを載せます。
- `cx.KeyLabel` は `⌘K` や `Ctrl+K` のようにプラットフォームの書き方でショートカットを書きます。
- アプリケーションメニューの編集項目はフォーカス中のフィールドに作用します。

## ショートカットの記録

`Focusable` なビューの `OnKeyDown` は最初に各キーを受け取り、`true` を返すとアプリのショートカットに渡しません。`KeyEvent.Shortcut()` は押されたキーを `OnKey` の形式で書きます。

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## キーとマウスボタン

ゲームはキーをポーリングします。フレームループで `core.KeyHeld(cx, "left")` と `core.KeysDown(cx)` で押されているキーを読みます。

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `core.KeyCodeHeld(cx, "KeyW")` はレイアウトに関係なく物理的な位置を読み、`core.KeyCodeLabel` はユーザーのキーボードでのラベルを返します。
- `View.OnMouseDown` と `OnMouseUp` はデスクトップと Web ですべてのマウスボタンを報告し、`core.MouseButtonHeld` でポーリングします。

## ポインタロック

ゲームの視点操作では、押下時に `ref.LockPointer()` を呼びます。ポインタは隠れて止まり、`OnPointerDelta(dx, dy)` が動きを報告します。返された関数を呼ぶと解放し、Esc でも解放されて `OnPointerUnlock` が呼ばれます。`cx.Env().CanLockPointer()` で対応状況がわかります。
