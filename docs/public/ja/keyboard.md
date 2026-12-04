---
title: キーボードとポインター
description: キーボードショートカットとその記録、キーのポーリング、マウスボタン、ポインターロック。
group: プラットフォーム機能
order: 66
---

## ショートカット

アプリケーションメニューの編集ロールは、`OnSelect` のフォールバックより先に、フォーカスのあるエディターを対象にします。macOS では、「取り消す」と「やり直す」はそのエディターの履歴に従い、「カット」はその選択範囲に従います。アプリが非アクティブな間も同様です。エディターがない場合、フォールバックは有効なままです。

iOS では、`cx.OnKeyWith` に `core.KeyOptions.Title` 関数を渡すと、バインディングが発火可能な間、システムのキーボードメニューにショートカットが表示されます。`Group` は iPadOS 26 以降でメニューの名前を指定します。これらの関数はアプリのカタログを読めるので、ショートカットのタイトルを言語に追従させられます。現在のリストを調べるには、テストで `app.KeyCommands()` を使います。

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

ショートカットレコーダーを使うと、ユーザーはそのようなキーを選べます。`Focusable` なビューの `OnKeyDown` は、フォーカスがある間に押されたキーを、アプリのバインディングより先に、押されている修飾キー（修飾キー単独の押下も含む）とともに受け取ります。`true` を返すとキーがバインディングに届かなくなるので、Command+S を記録しても保存は実行されません。`KeyEvent.Shortcut` は、`OnKey` や `RegisterHotKey` が受け取る形式で押下を書き出し、各修飾キーを名前で表します（"ctrl+shift+k"、"alt+space"、Command+Shift+K なら "shift+meta+k"）。修飾キー単独の場合は "" になります。`OnKeyUp` は、`OnKeyDown` がキーを消費した後やフォーカスが移った後でも、それらのキーが離されたことを、まだ押されている修飾キーとともに受け取ります。どちらも macOS、Windows、Linux、Web（ブラウザーはページに渡さないショートカットを保持します）、Apple TV、`nsgotest` で動作します。Android はハードウェアキーボードのイベントをフォーカスのあるビューに非同期に届けるため、`OnKeyDown` の戻り値でキーを消費することはできません。iPhone と iPad はハードウェアキーのポーリングに対応しています。アプリがグローバルに登録したショートカットはビューより先にキーを受け取るので、レコーダーは記録中にそれを登録解除します。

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

ゲームやキャンバスは、代わりにキーをポーリングします。`core.KeysDown(cx)` はウィンドウで押されているキーを一覧し、`core.KeyHeld(cx, "left")` はあるキーが押されているかどうかを示します。これらは追跡される読み取りで、`RequestAnimationFrame` のループからも読めます。最初の読み取りで、プラットフォームはそれ以降すべてのキーを報告するようになるので、すでに押されているキーは、もう一度押されるまで不明のままです。フィールドや Web ビューに入力されたキー、およびインプットメソッドの変換中に入力されたキーは押されている扱いにならず、ウィンドウがフォーカスを失ったときにまだ押されているキーは、その時点で離された扱いになります。これらは `OnKeyUp` が動作する環境と、ハードウェアキーボードを接続した iPhone と iPad で動作します。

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

物理的な位置に結び付いた操作には、`KeyEvent.Code`、`core.KeyCodesDown(cx)`、`core.KeyCodeHeld(cx, "KeyW")` を読み取ります。コードは `KeyboardEvent.code` の名前を使います。AZERTY では、QWERTY の W の位置は `Code: "KeyW"` かつ `Key: "z"` になります。`core.KeyCodeLabel(cx, "KeyW")` は、操作説明に使うための、アクティブなレイアウトでの表示ラベルを返します。iOS、Android、HarmonyOS、レイアウトマップのないブラウザーでは、その位置で最後に報告されたキー名を使い、キーが観測されるまでは空文字列を返します。HarmonyOS では ArkUI がスキャンコードを報告しないため、位置とキーの両方を InputKit の `KeyCode` から名付けます。そのため、そこではキー名はまだ QWERTY 以外のレイアウトに追従しません。

マウスボタンについては、`View.OnMouseDown` と `View.OnMouseUp` が、macOS、Windows、Linux、Web、`nsgotest` で、すべてのボタン（`core.MouseButtonLeft`、`core.MouseButtonRight`、`core.MouseButtonMiddle`、`core.MouseButtonBack`、`core.MouseButtonForward`）について `core.MouseButtonEvent` を届けます。ビューをキーボードのフォーカス停止位置にすることはありません。`core.MouseButtonsDown(cx)` と `core.MouseButtonHeld(cx, core.MouseButtonRight)` は、ウィンドウで押されているボタンの追跡される読み取りで、ウィンドウがフォーカスを失うと自動的にクリアされます。

## ポインターロック

ゲームのカメラや、画面の端でも続ける必要があるドラッグでは、ref を持つビューへのプレスから `ref.LockPointer()` を呼び出します。ポインターはその場に留まって非表示になり、ビューは `OnPointerDelta(dx, dy)` で相対的な移動量を受け取ります。正の値は右と下への移動です。

ロックを解除するには、返された関数を呼び出します。Escape、ウィンドウのフォーカス喪失、ビューの非表示や削除でも解除されます。サーフェスが対応しているかどうかは `cx.Env().CanLockPointer()` で確認します。Web ではプレスのようなユーザー操作が必要です。Wayland 上の Linux では、ポインター制約と相対移動に対応したコンポジターが必要です。
