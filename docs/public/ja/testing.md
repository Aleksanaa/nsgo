---
title: テスト
description: ウィンドウなし、またはネイティブウィンドウで、ユーザーと同じようにアプリをテストする。
group: ツールチェーン
order: 56
---

## テスト

`nsgotest` はウィンドウなしでアプリを起動します。テストはテキスト、ロール、テスト ID でコントロールを見つけ、人と同じように使います。

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

同じテストを実際のプラットフォームで動かすため、`TestMain` は `nsgotest.Main` を呼ぶ必要があります。前後の準備と後片付けには `MainFunc` を使います。

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

関数で起動するアプリ `nsgo.Run(func(app *core.Scope) {...})` は `nsgotest.StartApp` でテストします。エージェントに[テストを記録](debugging.md#テストを記録する)させることもできます。

## ビューを見つける

| セレクタ | 見つけるもの |
| --- | --- |
| `text:Save` | そのテキストを表示するビュー |
| `id:save` | ビューの `TestID` |
| `role:header Inbox` | 名前つきのロール |
| `label:Delete` | アクセシビリティのラベル |
| `id:list >> text:Milk` | 別の一致の中で |

`app.Find` は唯一の一致を返し、`app.Exists` は存在を確認し、`app.Texts` はテキストを一覧します。

## 操作

- **押す、入力する**：`Press`、`DoublePress`、`LongPress`、`Type`、`Clear`、`Key("mod+a")`。
- **ポインタ**：`Hover`、`RightClick`、`Drag`、`DragTo`、`Pan`、`Pinch`、`Scroll`、`ScrollIntoView`。
- **フォーカス**：`Focus` のあと `Key("Return")`。
- **メニューとアラート**：`ChooseMenu`、`ChoosePopup`。`Alerts()` でアラートを一覧し、`Answer` でアクションを選びます。答えていないアラートにはキャンセルが選ばれます。
- **ウィンドウ**：`Surfaces()` でウィンドウ、パネル、トレイアイコンを一覧し、`Surface("title:Settings")` でその 1 つを操作します。`CloseWindow` と `RequestQuit` で閉じる動作をテストします。
- **システム**：`OpenLinks`、`ReceiveShare`、`DropFiles`、`DragFilesOut`、そしてアプリが出した要求（`app.Shares` など）。
- **ゲームコントローラー**：`ConnectGamepad`、`SetGamepadButton`、`SetGamepadAxis`。
- **アプリ側で**：`app.Post(fn)` はアプリのゴルーチンでコードを実行します。

各操作はアプリが落ち着き、アニメーションが終わるまで待ちます。

### フェイク

- `nsgotest.NewHTTPTransport` はプロセス内で HTTP リクエストに応答し、ウィンドウなしでも Web でも動きます。
- `nsgotest.Storage` は保存データつきで起動し、`nsgotest.Environment` はプラットフォーム、外観、形態などを、`nsgotest.Locale` と `nsgotest.Idiom` は 1 つだけを設定します。
- ウィンドウなしの実行は既定でスマートフォンの形態です。デスクトップのレイアウトには `nsgotest.Idiom(core.IdiomDesktop)` を渡します。

## 時間

アプリは 2026-01-01 から始まるテストの時計で動き、テストが進めたときだけ進みます。`app.Advance(d)` は期限が来たタイマーを実行し、`app.FastForward(d)` は一気に進めます。

- テストで進められるように、アプリでは `time.Now()` ではなく `cx.Now()` と `cx.WallTime()` を使ってください。
- ほかのゴルーチンからの処理は `app.WaitFor`、`WaitForGone`、`WaitUntil` で待ちます。タイムアウトは実時間です。
- `nsgotest.WallTime(t0)` は日付に依存する画面のために今日の日付を設定します。
- `nsgotest.ManualFrames()` はアニメーションを止め、`Advance` で途中の様子を確かめられるようにします。

## テストを実行する

```sh
nsgo test
```

- `-run` でテストを選び、`-failfast` で最初の失敗で止めます。
- `-junit report.xml` でレポートを書き、`-trace` で各操作の更新を表示します。
- `-bench` でベンチマーク、`-json` で `go test` の出力をそのまま流します。
- `nsgo test . ./cmd/...` はパッケージパターンを取り、指定しなければ下にあるすべてをテストします。
- `--` のあとのフラグは `go test` に渡ります：`nsgo test ./pkg -- -count=3`。
- パスの前の `-timeout 20m` は、Go のパッケージごとの制限時間を設定します。`-timeout 0` で無効になり、省略すると Go の既定値が使われます。パスの後の `-- -timeout=30m` が優先されます。
- ファジング：`nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`。

シグナルとスコープにはアプリのゴルーチンからだけ触れ、ワーカーからは `cx.Post` を使ってください。違反はテストが見つけます。

## プラットフォームで実行する

同じテストを実際のウィンドウで、プラットフォームの入力で動かします。

```sh
nsgo test -target macos
```

ターゲット：`macos`、`windows`、`linux`、`web`、`ios`、`ios_simulator`、`tvos_simulator`、`watchos_simulator`、`android`、または `all`。

- `app.Screenshot("en/library")` は `.nsgo/test/screenshots/<target>/` に PNG を保存し、`app.Capture()` は画像を返します。
- テストのウィンドウは作業中のアプリからフォーカスを奪いません。必要なら `-activate` で許可します。
- スマートフォンではテストはアプリの横にインストールされ、終わると削除されます。
- `-timeout` は各テストの期限で、既定は 3 分です。
- `-env KEY=VALUE` はスマートフォンでもテストに環境変数を渡します。
- `nsgotest.Measure()` は速度を測るために実際の時計で動かし、`app.Mark` は計測値に名前を付け、`nsgotest.ProcessMemory()` はメモリを読みます。
- Web ビューの中では `page.SendInput(core.WebClick(...))` が本物のクリックとキーを送ります。`Env.CanSendWebInput` で対応状況がわかります。

NSGo のフラグはディレクトリの前に置きます：`nsgo test -target web ./app`。

## ウィンドウなしの描画

`nsgotest.Render` はキャンバスが記録した描画をウィンドウなしで画像にし、ピクセルを比較できます。

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` はデスクトップでシステムの実際の文字の寸法を使います。
- `GPUReadPixels` は GPU ビューのピクセルを読みます。ソフトウェア GPU は同じアーキテクチャでは完全に一致するので、マシンをまたぐ比較では少し許容差を設けてください。
- `nsgotest.NoGPU()` は GPU がないときの代替をテストします。
- `nsgotest.TranslateShader` はシェーダーがすべてのバックエンド向けにコンパイルできるか確かめます。

## ウィジェットとライブアクティビティ

`nsgotest.Widgets(true)` はアプリが公開した内容を記録し、`app.Widgets()` でタイムラインを読みます。`nsgotest.LiveActivities(true)` はライブアクティビティを記録し、`app.LiveActivities()` で読みます。`false` を渡すと使えない場合をテストします。

## メディアの報告

`app.Play(selector, core.VideoInfo{Duration: time.Second})` は動画の読み込み完了を報告します。`app.NowPlaying()` はアプリがシステムのメディアコントロールに公開した内容を読み、`app.MediaCommand` はそこにコマンドを送ります。

## TSX のテスト

NSGo TSX アプリの `*.test.tsx` ファイルは Go のテストと一緒に動きます。[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) を参照してください。
