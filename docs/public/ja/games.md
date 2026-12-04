---
title: ゲーム
description: アプリをゲームとして指定し、ゲームパッドを読み、Game Center と Play Games のサービスを使う。
group: プラットフォーム機能
order: 72
---

ゲームの場合は `nsgo.yaml` で `game: true` を設定してください。Android はアプリをゲームとして分類してシステムの Game Mode 最適化を使用し、macOS と iOS は Game Mode にオプトインします。また macOS はデフォルトで Games カテゴリーになり、Linux はデスクトップエントリに `Game` を追加します。明示的な `macos.category` や `apple.info` 内の Game Mode キーが指定されている場合はそちらが優先されます。

アプリがハードウェアゲームパッドに対応する場合は `gamepad: true` を設定してください。Android はゲームパッドとタッチスクリーンの両方を任意機能として宣言します。macOS、iOS、tvOS は Extended Gamepad プロファイルを宣言し、tvOS はさらに Siri Remote の Micro Gamepad も宣言します（`apple.info` 内のコントローラーキーが優先されます）。

## ゲームパッド

`gamepad` パッケージは、接続されたゲームコントローラーを W3C Standard Gamepad のレイアウト（`ButtonSouth`／`ButtonA` から `ButtonHome` まで、`AxisLeftX`／`AxisLeftY`／`AxisRightX`／`AxisRightY`）で読み取ります。`cx.Env().SupportsGamepads()` は、ターゲットがコントローラーに対応しているかどうかを報告します（macOS、iOS、Windows、Linux、Android、Gamepad API を持つブラウザー）。

`gamepad.Pads(cx)` は追跡されるリアクティブな読み取りで、コントローラーの接続や切断でスコープを再レンダリングしますが、ボタンやスティックの変化では再レンダリングしません。各 `gamepad.Pad` は、`Family`（`FamilyXbox`、`FamilyPlayStation`、`FamilyNintendo`、`FamilyGeneric` のいずれかで、`gamepad.DetectFamily` でも分類できます）、プラットフォームが報告する場合は USB の `VendorID` と `ProductID`、振動モーターへの対応を示す `CanRumble` を公開します。`RequestAnimationFrame` のループ内では、`gamepad.State(cx, id)` が、表示フレームごとに 1 回スナップショットされたコントローラーのボタン（`[0, 1]`、`>= 0.5` で `Pad.Pressed` が true）と軸（`[-1, 1]`、負が左／上、正が右／下）を返します。

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` は、低周波（重い／左）と高周波（軽い／右）の振動モーターを `[0, 1]` に丸めた強度で駆動します。そのコントローラーで実行中の振動を置き換え、`duration` の経過後、アプリがバックグラウンドに移るかフォーカスを失ったとき（`cx.Env().Lifecycle() != core.LifecycleActive`）、`cx` が破棄されたとき、またはコントローラーが切断されたときに自動的に停止します。`gamepad.StopRumble(cx, id)` は振動を早めに停止します。`CanRumble == false` のコントローラーは振動の呼び出しを問題なく無視します。

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

`gamepad.EnableFocusNavigation(cx)` を呼び出すと、コントローラーでネイティブのフォーカス停止位置を移動できるようになります（十字キーと左スティックでフォーカスを移動し、`ButtonSouth` でフォーカスのあるコントロールを実行し、`ButtonEast` で戻ります）。ゲームプレイ中のビューは、マウントされている間 `gamepad.CaptureInput(cx)` を呼び出してフォーカスナビゲーションを一時停止します。

## ゲームサービス

`gameservices` パッケージは、`cx.Env().CanUseGameServices()` が true の環境で、プレイヤーのサインイン、実績、リーダーボード、ネイティブの Game Center／Play Games のオーバーレイのための、プロバイダーに依存しない API を提供します。すべてのコールバックはエンジンのゴルーチンで実行されるので、フレームをブロックせずにシグナルを直接設定できます。

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

`gameservices.ReportAchievement` は進捗を `0..100` に丸めます（`100` で実績がアンロックされます）。`gameservices.LoadScores` は、`Global` または `Friends` について、`AllTime`、`Week`、`Today` の期間で、順位付けされた `gameservices.ScoreEntry` の行を読み取ります。`gameservices.ShowAchievements` と `gameservices.ShowLeaderboard` はプラットフォームのネイティブのオーバーレイを開きます。macOS、iOS、tvOS は purego 経由で GameKit を使います。Android はランタイムにまだ入っていない Java ランタイムフックを通じて Play Games Services を使う予定のため、現在は `CanUseGameServices() == false` を報告します。Windows、Linux、Web、watchOS、ミニプログラムは `CanUseGameServices() == false` を報告し、`gameservices.ErrUnsupported` を返します。

テストでは、`nsgotest.Environment(core.Environment{CanUseGameServices: true})` でゲームサービスを有効にし、`App.SetGameServicesPlayer`、`App.SetGameServicesFriends`、`App.SeedLeaderboardScores`、`App.SetGameServicesError`、`App.GameServicesAchievements`、`App.GameServicesScores`、`App.GameServicesShownAchievements`、`App.GameServicesShownLeaderboards` で各アプリの独立したフェイクを操作します。
