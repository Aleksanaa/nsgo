---
title: プラットフォームサービス
description: アラート、クリップボード、リンクとファイルを開く、メニューアイコン、アプリのライフサイクル、バッテリー、画面の向き、システムジェスチャー。
group: プラットフォーム機能
order: 64
---

## アラートとクリップボード

`cx.ShowAlert` はプラットフォームのアラートまたはアクションシートを表示します。`Actions` の結果はインデックスで返され、ロールを指定するとキャンセルボタンや破壊的操作のボタンがプラットフォーム流に描画されます。macOS では、ウィンドウが表示されている間、アラートとファイルピッカーはシートを使います。ウィンドウが非表示、最小化、画面外にある場合や、ウィンドウのないトレイアプリの場合は、代わりにダイアログを独立して開きます。要求元のウィンドウを閉じると、そのダイアログはキャンセルされます。

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` はテキストを、`SetClipboardImage` は画像を書き込みます。`ReadClipboard`、`ReadClipboardImage`、`ReadClipboardFiles` は非同期に応答し、`HasClipboardText` と `HasClipboardImage` はペースト通知を出さずにクリップボードの中身を調べます。`core.FileFromURL` は、`ReadClipboardFiles` と `View.OnFileDrop` が渡す URL（`file:` URL、Web では `blob:` URL）を `core.File` として開きます。

tvOS には公開ペーストボードがありません。クリップボードへの書き込みは無視され、読み取りは内容を返さず、有無の確認は false を返します。

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

macOS と Windows では、`ReadClipboardItems` が利用可能なすべてのバイト表現のスナップショットを最大 48 MiB まで返します。各アイテムは、ネイティブの `Type` と生の `Data` を持つ順序付きの `ClipboardRepresentation` 値を保持し、データが空で存在だけを示すフォーマットも含みます。`ClipboardFormats` はペイロードをコピーせずにネイティブのフォーマット名を一覧します。スナップショットを復元するには、書き込みエラーを受け取る任意のコールバックとともに `WriteClipboardItems` に渡します。空のスライスを渡すとクリップボードがクリアされます。`ClipboardChangeCount` の値を等価比較すると、コピーされたテキストが同一の場合も含めて、新しいコピーを検出できます。

macOS はアイテムの境界とペーストボードの型名を保持します。Windows は 1 つのアイテムを使い、`CF_HDROP` のようなバイトで表される Win32 名や `Rich Text Format` のような登録済みフォーマットを保持します。書き込み時にはフォーマットが異なるアイテムを結合し、空のペイロードには 0 バイトを 1 つ使います。GDI ハンドル、オーナー描画フォーマット、プライベートな数値フォーマット ID は省かれます。その他のプラットフォームでは、読み取りと書き込みのコールバックは `CodeUnavailable` を受け取り、カウントのコールバックは `-1` を受け取ります。

## リンクとファイルを開く

`cx.OpenURL` は URL をシステムのブラウザやアプリで開きます。`core.CheckURL` は拒否する URL を示します。スキームがないもの、16 KiB を超えるもの、空白を含むもの、ホストのない Web アドレス、そして `javascript:`、`data:`、`blob:`、`file:`、`about:`、`asset:` です。

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` はアプリが持つファイルをその種類に関連付けられたアプリで開き、`cx.Share` はファイル、テキスト、またはその両方に対してシステムの共有シートを表示します。対象は macOS、iOS、Android、Windows、Linux（デスクトップポータルまたはファイルマネージャー経由）、Web（`navigator.share`）です。`core.SharedFile` はディスク上のパス（Web での `Share` や、ファイルをメモリに保持している場合はその `Data` バイト）と、相手のアプリから見える名前と種類です。デスクトップでは、`desktop.RevealFile` はファイルやフォルダーを Finder、エクスプローラー、ファイルマネージャーで選択した状態で表示し、`desktop.TrashFile` はそれをゴミ箱に移動します。完全に削除することはなく、ボリュームにゴミ箱がない場合や、ごみ箱より大きいファイルのようにゴミ箱が保持できない場合は、`core.ErrNoTrash` を返してアイテムをその場に残します。

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` は、[`android.share_types`](building/integration.md#android-での共有の受け取り) または [`apple.share_types`](building/integration.md#ios-での共有の受け取り) に対するテキストとファイルを受け取ります。Android の共有はアプリを起動できます。iOS はアプリがアクティブになるか、ユーザーが次にアプリを開くまで、共有を App Group にキューイングします。保留中の共有は最初のハンドラーを待ちます。iOS はコールバックが戻るまで受信箱のバッチを保持し、プロセス終了をまたいでも少なくとも 1 回は配信されます。テキストは `Text` に届き、ファイルは `Path`、`Name`、`MIME` を持つ読み取り可能なキャッシュのコピーとして届きます。キャッシュより長く残す必要があるファイルは、永続ストレージに移動またはコピーしてください。

`desktop.LookUp` は、macOS で 3 本指タップをしたときと同じように、テキストに対するシステムの辞書パネルをビュー内のボックスの上に表示します。渡すのは選択範囲のテキストとボックス、そしてその `Selectable` ビューの `Ref` です。`desktop.CanLookUp` は表示できるかどうかを示し、表示できるのは macOS のウィンドウ内です。Windows、Linux、Web にはそのようなパネルはありません。テストでは、`nsgotest.Environment` が `CanLookUp` を設定している場合、表示されたパネルを `nsgotest.App.LookUps` が一覧します。

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` はインデックスを起点にファイルのプレビューを要求し、パネルが開いている間に再度呼び出すとファイルを更新します。`desktop.CanQuickLook` は、macOS と Windows ではアプリ自身のウィンドウ内で、Linux ではセッションが GNOME Sushi の実行中またはアクティベート可能な D-Bus サービスを公開している場合に、利用可能であることを報告します。Windows はファイルの種類に登録されたプレビューハンドラーを使うため、対応フォーマットはインストールされているハンドラーやプレビューアーに依存します。true の結果はプラットフォームに要求したことを意味し、ファイルが描画されたことを意味するわけではありません。

Space または Escape でパネルが閉じます。矢印キーは、Windows と、X11 上で選択と所有者を報告する Sushi のバージョンで、要求内のファイルを選択します。Wayland では、Linux は現在親を持たないプレビューを開くため、所有者による自動クローズや矢印キーでの選択は利用できません。KDE 固有のプレビューアーと Web には対応していません。

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## ネイティブメニューのアイコン

`desktop.MenuItem.Icon` は、macOS、Windows、Linux のアプリケーションメニュー、Dock メニュー、トレイメニュー、ポップアップメニューで、項目の横にアイコンを表示します。`desktop.MenuIcon` には、パース済みのベクターアイコン（`SVG`、例えば `lucide.Folder()`）、エンコード済みの画像バイト（`Data`、PNG、JPEG、GIF、WebP、SVG）、またはローカル／アセット／ピクセルの `core.ImageSource`（`Source`）を渡します。`Template` を設定すると、モノクロ画像がメニューのテキスト色で着色され、ライト／ダークの外観（macOS ではハイライト状態も）に追従します。モノクロの `SVG` アイコンはデフォルトでテンプレートとして扱われます。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

アイコンはローカルのソースから同期的に読み込まれます。リモート URL や不正な画像の場合、項目はアイコンなしになります。メニューのラベル、ショートカット、チェック／ラジオのインジケーターはネイティブの動作を保ちます。

テストでは、`nsgotest.MenuItem.Icon` が `app.Menu`、`app.DockMenu`、`app.PopupMenu` の各項目のアイコンを記録します。

## ライフサイクルとデバイス

`cx.Env().Lifecycle()` は、アプリがアクティブ、非アクティブ、バックグラウンドのいずれであるかを示します。デスクトップでは `cx` が属するウィンドウについての状態なので、別のウィンドウが表示されている間に最小化されたウィンドウの内容を一時停止できます。アプリ自身のスコープでは、すべてのウィンドウをまとめた状態です。`desktop.Minimized(cx)` はそのウィンドウが最小化されているかどうかを示し、`desktop.FrontmostApp(cx)` は、デスクトップペットやタイムトラッカーが追従するように、デスクトップで最前面にあるアプリケーション（アプリ自身を含む）と、そのウィンドウがフルスクリーンかどうかを示します。`desktop.CanReadFrontmostApp(cx)` は追従できるかどうかを示し、対象は macOS、Windows、X11、対応する Wayland コンポジターです。`cx.OnQuit` は、どのような終了の仕方であっても、終了時に 200 ms の作業時間で後始末をします。`desktop.OnQuitRequest` は、デスクトップの「終了」メニュー項目や `desktop.RequestQuit(cx)` をキャンセルまたは延期できます。macOS、Windows、Linux では、ウィンドウを閉じるとアプリが終了する場合、`OnClosing` の後にも実行されます。`desktop.RequestRestart(cx)` は再起動の前に同じハンドラーに確認します。`desktop.Restart(cx)` は引き続き即座に再起動します。Linux と Windows でのアップデーターによる再起動も確認を行うので、保存処理でそれをキャンセルまたは延期できます。システムがログアウト、再起動、シャットダウンを報告した場合、`q.Forced()` は true になり、アプリは `OnQuit` を経て終了に進みます。ユーザーに判断を求める前に `Forced()` を確認してください。`cx.SetAppearance` はライトまたはダークを強制し、`cx.SetLocale` は言語を選び、`cx.OnKey` はキーボードショートカットをバインドします。このバインディングは、所有者が表示しているものが非表示になっているかダイアログの下にある間は休止します（`core.KeyOptions{OverModals: true}` で維持する場合を除く）。また、アプリケーションメニューより先にキーを受け取ります（`YieldsToMenu` を指定すると、フォーカスのある場所で同じショートカットを持つ有効なメニュー項目にキーを譲ります。テキストフィールドや Web ビューにフォーカスがある間は、`MenuNotEditing` の項目はバインディングにキーを渡し、同じショートカットを持つ後続の項目にはキーを渡しません。また Linux のメニューは Control、Alt、ロゴキーなしで押されたキーを受け取らないため、そこではバインディングがそのようなキーを保持します）。バインディングは `cx` が属するウィンドウで動作しますが、`AllSurfaces` を指定するとアプリ全体のショートカットとして、後から開かれるものも含めてアプリのすべてのウィンドウとパネルでバインドされます。その場合、バインドされたウィンドウで所有者が表示しているものが非表示の間は、すべてのウィンドウで休止します。さらに、`core.KeyAlways` または `core.KeyNotEditing` でバインドしない限り、フォーカスのあるコントロールが使うキー（ボタンの Return と Space、スライダー、タブバー、ラジオグループの矢印キー）はそのコントロールに残します。`cx.OnOpenFiles` は、macOS、Windows、Linux、iOS で開かれたドキュメントを受け取ります。iOS は通常のファイルをアプリが所有する一時ストレージにインポートします。保持するには `cx.DataDir()` に移動してください。macOS では、アプリケーションメニューを提供していたウィンドウを閉じると、残っているウィンドウのうち最も新しいもののメニューが復元され、残っていない場合はデフォルトのメニューになります。

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Wayland では、最前面アプリの追跡にはコンポジターの wlr foreign-toplevel プロトコルのバージョン 2 以降が必要です。その他のコンポジターでは `CanReadFrontmostApp` が false になります。ID は Wayland のアプリケーション ID で、名前は可能であればデスクトップエントリから取得し、PID は 0 です。パッケージ化された Windows アプリは、フレームホストのパスの代わりに AUMID を使います。macOS は、ウィンドウサイズから推測するのではなく、AppKit のフルスクリーン表示状態に従います。

`cx.Env().DeviceName()` はユーザーがデバイスに付けた名前、`cx.Env().DeviceModel()` は `Mac15,7`、`iPhone15,2`、`Google Pixel 8` のようなハードウェアモデルで、アプリはペアリングされた 2 台のデバイスを区別できます。macOS、Android、Windows、Linux は両方を返します。iOS はモデルを返し、名前は Apple のユーザー割り当てデバイス名エンタイトルメントを持つアプリにのみ返します。watchOS はハードウェア識別子を、HarmonyOS は市場名または製品モデルを、ミニプログラムはプラットフォームのブランドとモデルを返します。これらのターゲットでは、ユーザーが付けた名前は空になります。Web はどちらも返しません。テストでは `nsgotest.Environment` で設定します。

`cx.Env().ThermalState()` は、Apple プラットフォームと Android API 29 以降で `core.ThermalNominal`、`ThermalFair`、`ThermalSerious`、`ThermalCritical` のいずれかを報告します。`cx.Env().LowPowerMode()` は、Apple プラットフォーム、Android、Windows、power-profiles-daemon のある Linux セッションで `core.LowPowerOn` または `LowPowerOff` を報告します。システムが値を返さない場合、読み取りは `ThermalUnknown` と `LowPowerUnknown` を返します。それぞれの読み取りは独立して変化に追従するので、アプリは実行中に処理量を調整できます。テストでは、`nsgotest.Environment` または `app.SetEnvironment` を通じて `core.Environment` の `ThermalState` と `LowPowerMode` を設定します。

## ディスプレイのスリープ防止

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` は、返された解放関数が実行されるか、現在のスコープが破棄されるまで、ディスプレイをオンに保ちます。Android では、アプリが表示されている間だけ保持が有効です。Web では Screen Wake Lock に対応したセキュアコンテキストで動作し、ページが表示状態になると再度ロックを要求します。Safari では、最初の要求を許可する前にプレスやキー入力が必要な場合があります。コンピューターのみの保持は、これら 2 つのプラットフォームでは効果がありません。

## 画面の向き

フルスクリーンプレーヤーのスコープで `cx.RequestOrientation(core.OrientationLandscape)` を呼び出すと、iOS、Android、HarmonyOS、ブラウザーに横向きを要求します。スコープが生きている最新の要求が有効になります。そのスコープが終了すると、以前の要求が再開されるか、アプリは通常の向きのポリシーに戻ります。

iOS 16 以降では、要求によってインターフェイスを即座に回転させられます。それより前の iOS では、次のシステムによる回転を制限します。表示中のモーダルの `IOS.SupportedOrientations` が優先されます。Android と HarmonyOS では、システムが表現できない縦向きと横向きの組み合わせは、すでに表示されている向きを優先して、許可される 1 つの向きに絞り込まれます。Android は、大画面モードやマルチウィンドウモードでは向きの要求を無視することがあります。

Web アプリでは、プレーヤーのスコープを開くプレスのハンドラーから `desktop.ToggleFullScreen(cx)` を呼び出します。ブラウザーはそのプレスでフルスクリーンに入り、その後 NSGo がプレーヤーの向きの要求を適用します。フルスクリーンを抜けるとロックが解除されます。未対応の操作や拒否はブラウザーのコンソールに報告されます。

`nsgotest.App.Orientation` は最新の要求されたマスクを記録し、通常の向きのポリシーでは 0 になります。

## システムの端のジェスチャー

画面の端にタッチ操作を持つゲームは、その操作がアクティブな間 `mobile.DeferSystemGestures` を呼び出せます。要求を早めに解除するには、返された関数を使います。要求はスコープが後始末されたときにも終了します。同じウィンドウ内の複数のスコープからの要求は結合されます。

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS は物理的な画面の端を使います。Android 10 以降は、左上から測ったサーフェスのポイント単位の矩形を使います。矩形は、それを必要とする操作部分の周囲に限定してください。Android はホームジェスチャーを予約しており、アプリが「戻る」ジェスチャーから除外できる領域に上限を設けています。`nsgotest.App.SystemGestures` は、メインのサーフェスにおける現在の結合された要求をテストに渡します。別のウィンドウには `Surface.SystemGestures()` を使います。

## Android のオーバーレイ

`mobile.OpenOverlay` は、Android で他のアプリの上にアプリのビューを表示します。これはアプリのシグナルを共有する独自のツリーで、表示中はフォアグラウンドサービスがアプリを実行し続けます。アプリは `android.permissions` に `SYSTEM_ALERT_WINDOW` を記述し、ユーザーがシステムの設定でそれを許可します。設定は `mobile.RequestOverlayPermission` で開きます。許可がない場合、オーバーレイはすぐに終了し、`OnEnd` がその理由を受け取ります。オーバーレイはタッチを受け取りますが、`Focusable` または `Passive` でない限り、キーと周囲のタッチは前面のアプリに残します。また、コンテンツから `desktop.SetWindowFrame` で移動できます。その他のプラットフォームでは何も開きません。

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## 次へ

- [通知](notifications.md)：権限、バッジ、プレス。
- [フォーム](forms.md)：テキストフィールドとキーボード。
- [埋め込み](embedding.md)：ホストアプリが埋め込みアプリに提供するサービス。
- [ビルドと配布](building/index.md)：パッケージに必要な権限とファイル。
