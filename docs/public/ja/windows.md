---
title: ウィンドウとパネル
description: デスクトップのウィンドウのサイズ・位置・重なりを決め、パネルとトレイアイコンを開き、グローバルショートカットを登録し、ポインター・ディスプレイ・フルスクリーンを扱う。
group: プラットフォーム機能
order: 65
---

## サイズと配置

`desktop.SetWindowConstraints` はコンテンツのサイズを制限し、リサイズ、最小化、最大化を制御します。ウィンドウを開くときに `WindowOptions.Constraints` を設定するか、メインウィンドウには `nsgo.WindowConstraints` を使います。Linux は X11 で固定でない最大サイズを適用し、X11 と Wayland で GTK のネイティブタイトルバーから禁止された最小化／最大化ボタンを取り除きます。Wayland は現在、上限については固定サイズにのみ対応しています。

macOS、Windows、Linux のデスクトップでのリサイズは、描画の前に新しいレイアウトを最大 16 ms 待ちます。レイアウトがその期限に間に合うよう、リアクティブな計算とイベントハンドラーは素早く終わるようにしてください。遅い I/O はゴルーチンで行い、結果は `cx.Post` で戻します。処理中のアプリもリサイズは続け、追いついた時点でレイアウトを表示します。

`desktop.SetWindowFrame` は、`WindowFrame.Move` が true のとき、メインスクリーンの左上を原点とするポイント単位の `X` と `Y` を使ってウィンドウを移動します。設定されていない寸法は現在のサイズを保ちます。`desktop.CanPlaceWindows` を確認してください。macOS、Windows、X11 上の Linux は位置の指定に対応しています。通常の Wayland のトップレベルウィンドウはコンポジターが決めた位置を保ちます。これらのデスクトップでは、`desktop.Frame` がネイティブウィンドウの位置に追従します。

macOS と Windows では、`WindowFrame{Animated: true}` を指定すると、表示中のパネルが新しいフレームへ滑らかに移行します。ドッキングされたパネルのサイズも含みます。非表示のパネルや視差効果を減らす設定の場合は、新しいフレームを即座に適用します。通常の macOS ウィンドウは AppKit のアニメーションを使います。

`desktop.SetWindowLevel` はウィンドウを他のウィンドウより前面に浮かせ、`desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` または `WindowOptions.Workspaces` は、デスクトップペット、HUD、タイマーのように、ウィンドウをすべてのワークスペースに表示し続けます。macOS ではすべての Space と他のアプリのフルスクリーン Space の上に表示され、Cmd-` の対象から外れます。Linux では X11 ウィンドウマネージャーのすべての仮想デスクトップに表示されます。Windows と Wayland では開いたワークスペースに留まり、`desktop.CanSetWindowWorkspaces` が効果があるかどうかを示します。true になるのは macOS と、`_NET_WM_DESKTOP` に対応する X11 ウィンドウマネージャーの下です。メインウィンドウは、そのコンテンツから `desktop.SetWindowWorkspaces` を呼び出すとすべてのワークスペースに表示されます。テストでは、`nsgotest.App.Window` が要求を一覧し、`nsgotest.Environment` が `CanSetWindowWorkspaces` を設定します。

`desktop.WindowOptions.Parent` にアプリの開いているウィンドウを設定すると、親が閉じたときに両方が閉じます。デスクトップでは、子は親の上に表示され続け、親が非表示または最小化されると追従します。明示的に非表示にした子は、親が戻っても非表示のままです。macOS では、`Frame` が設定されていない場合は親の中央に配置され、親がフルスクリーンになると追従します。

`WindowOptions.NoShadow` と `desktop.SetWindowShadow(cx, false)` は、タイトルバーを非表示にして独自のクロームを描画する Windows のウィンドウからも影を取り除きます。システムのタイトルバーを持つウィンドウは枠と影を保ちます。ウィンドウマネージャーが装飾する Linux のウィンドウも同様で、その場合 `NoShadow` は GTK 自身の装飾の影だけを消します。

## タイトルバー

`desktop.TitleBarHidden` を使うと、Windows と Linux では Alt を単独で押して離すか F10 を押したときに、アプリケーションメニューをポップアップとして表示します。Alt とトップレベルのラベルの最初の文字または数字（ラベルの文字体系で）を押すと、そのサブメニューを開くかそのコマンドを選択します。アプリのバインディングはキーを保持します。Shift+F10 は引き続きコンテキストメニューのキーで、その他の Alt の組み合わせはシステムに残ります。Escape でポップアップが閉じ、キーボードフォーカスが戻ります。

## クリックスルーのウィンドウ

`desktop.SetWindowPointerEvents` は、ポインターをウィンドウを通り抜けさせて、その下にある任意のアプリのウィンドウに届けます。`WindowPointerNone` はヘッドアップディスプレイのようにすべての場所で、`WindowPointerPainted` は、自身へのプレス、ドラッグ、右クリックは受け取るデスクトップペットの周囲のように、どのビューも何も描画せずポインターも受け取らない場所で通り抜けさせます。システムが描画するタイトルバーは何も描画していない扱いになります。`WindowOptions.PointerEvents` と `PanelOptions.PointerEvents` はその設定でウィンドウを開きます。`Desktop.WindowDrag` の領域は、押下可能な祖先の内側でも引き続きドラッグできます。より近い押下可能なコントロールや編集コントロールは、ウィンドウをドラッグする代わりに自身の入力を保ちます。ポインターを受け取らないウィンドウはプレスを受け取らないので、アプリはショートカット、トレイアイコン、別のウィンドウから操作を戻せるようにします。`Access` を持つコードには `core.AccessOverlay` が必要です。

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

macOS と Windows では、painted ウィンドウ内の画像で `Image.HitTestAlpha`を 0 より大きく 1 以下の値に設定できます。例えば 0.5 では、少なくとも半分不透明な画像のピクセル上でポインターを受け取ります。このしきい値は画像の `OnPress` にも適用されます。ビューの背景や枠線は引き続き描画済みとして扱われます。0 の場合は画像ビュー全体を使い、Linux の画像も同様です。

macOS の painted ウィンドウでは、`Video.HitTestAlpha`がデコードされたビデオフレームに同じしきい値を適用します。これは `Controls` がオフで、デスクトップペット用のアルファ付き HEVC のような変形されていないビデオトラックで動作します。0 の場合、フレームが利用できない場合、およびその他のデスクトップホストでは、ビデオビューの境界を使います。

## パネル

`desktop.OpenPanel` は、そのようなショートカットやトレイアイコンが表示するパネル、つまり他のウィンドウより前面にある枠なしのウィンドウを開きます。`desktop.OpenWindow`、`desktop.NewTray`、`mobile.OpenOverlay`、`audio.NewPlayer`、`audio.LoadSound`、`core.NewHolder` と同様に、実行中のハンドラーの所有者ではなく、渡した `cx` に直接属します。そのため、ボタンの `OnPress` からアプリのスコープを渡すと、ボタンのスコープがなくなった後もウィンドウ、パネル、プレーヤーは生き続けます。一方、リアクティブなプリミティブ（`Effect`、`Cleanup`、`AfterFunc`、`OnKey`）は実行中の所有者に属し、それは `cx.Run` で切り替わります。ポップアップカードは `Transparent` を指定したパネル上に自身を描画します。このパネルには独自の背景、枠、影がないため、表示されるのはカードの角丸と `BoxShadow` だけで、パネル内には影のための余白を取ります。`FitContent` は、最初に表示する前とコンテンツが変化したときに、`Width` と `Height` を上限としてパネルをコンテンツに合わせたサイズにします。`desktop.Transparent` は、透明なウィンドウの場合のように、パネルが現在独自の描画を何もしていないかどうかを示します。一方 `desktop.CanMakeWindowsTransparent` はウィンドウを透明にできるかどうかだけを示します。これが false の場合（コンポジターのない Linux など）は、コンテンツに背景を付けてください。

macOS では、`Transparent` のないパネルは、どちらかの寸法が 24 ポイント未満のときは角を四角にし、通常のサイズでは角丸に戻します。

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` は、`Show`、`Focus`、`Toggle`、コンテンツのリサイズを通じて、パネルをディスプレイの使用可能な端に沿って中央に保ちます。`Edge` に `core.PlaceTop`、`PlaceBottom`、`PlaceLeft`、`PlaceRight` のいずれかを、`Display` に `Env.Displays` の ID（プライマリディスプレイの場合は空）を、`Margin` にその端からのポイント単位の距離を設定します。ドッキングされたパネルは `ShowAt` や `MoveTo` を使えず、`SetWindowFrame` はサイズだけを変更します。トレイアイコンは、アイコンの下ではなくドックの位置にパネルを表示します。

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` は、任意のウィンドウ配置とは別に、ドッキングへの対応を報告します。macOS、Windows、X11 は対応しています。Wayland では、任意のランタイムライブラリ `libgtk4-layer-shell.so.0` と、`zwlr_layer_shell_v1` を実装したコンポジターが必要です。NSGo はそのライブラリを GTK より先に読み込みます。すでに Wayland を読み込んでいる埋め込みホストは、ホストを開始する前に gtk4-layer-shell をプリロードする必要があります。ライブラリ、プロトコル、選択したディスプレイのいずれかがない場合、パネルは非表示のままになり、`OnPlacementError` が呼ばれます。Wayland のドックはワークスペースを予約せずにトップレイヤーを使います。`NoActivate` を指定するとキーボードは現在のウィンドウに残り、指定しないパネルは非表示になるまでキーボードフォーカスを排他的に取得します。通常の Wayland のウィンドウは、コンポジターによる通常の配置を保ちます。

## トレイアイコン

`desktop.NewTray` は、macOS、Windows、Linux で `TrayOptions.View` を使ってライブアイコンを描画できます。Windows はビューの透過レンダリングを通知領域のアイコンサイズに合わせ、Linux は KDE Plasma や GNOME の AppIndicator 拡張機能などの StatusNotifierItem ホストが使うアイコンサイズで描画します。どちらもビューが変わるか画像の読み込みが完了すると更新します。アクションには `TrayOptions.OnClick`、`Panel`、`Menu` を使います。

`desktop.NewTray` は、macOS で画像または描画されたビューの横に `TrayOptions.Title` を表示します。カスタムのポップアップには、`OnClick` または `Menu` の中で `tray.ClickBounds()` を読み、利用可能な矩形を `panel.ShowAt(bounds, core.PlaceBottom)` に渡します。これは `Env.Displays` と同じスクリーンのポイントを使い、タイトルを含みます。境界は、最初のクリックの前、削除の後、Linux、および Windows シェルが提供できない場合には利用できません。クリックのたびに以前の境界が置き換えられるので、利用できない結果で古い矩形が再利用されることはありません。代わりに `TrayOptions.Panel` を設定すると、組み込みのクリックによる表示切り替えの動作が保たれます。

## グローバルショートカット

`desktop.RegisterHotKey` はグローバルショートカットをバインドします。これはどのアプリが最前面にあっても動作し、対象は macOS、Linux、`nsgo.Run(App)` で実行する Windows アプリです。ハンドルの `State` はシステムがそれを受け付けたかどうかを示します。応答があるまでは `HotKeyPending`、その後は `HotKeyRegistered`、別の登録がその組み合わせを保持している場合は `HotKeyTaken`、グローバルショートカットのないキーやプラットフォームでは `HotKeyUnsupported` になるので、ショートカットレコーダーは別の組み合わせを求めることができます。macOS では、アプリがすでに保持しているか、別のアプリが排他的に登録している場合にのみ、組み合わせが使用中とみなされます。Wayland ではコンポジターがユーザーにショートカットのバインドを求めます。ユーザーがバインドすると登録済みになり、ユーザーまたはコンポジターがそれを外すと使用中になります。テストでは、`nsgotest.HotKeyTaken` と `nsgotest.HotKeyUnsupported` で組み合わせにそのように応答させます。

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## ポインターとアイドル時間

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` は、macOS、Windows、X11 で、アプリのウィンドウの外にあってもポインターの位置を読み取ります。1 回の呼び出しで 1 回サンプリングします。座標は `desktop.Monitors(cx)` や `Window.ShowAt` と同じスクリーン座標です。Wayland やその他の非対応ターゲット、またはスコープが `core.AccessCursorPoint` を持たない場合、`available` は false になります。

## フルスクリーン

`desktop.SetFullScreen(cx, true, displayID)` は、macOS、Windows、Linux で、`cx.Env().Displays()` で指定したディスプレイ全体に表示します。ID を省略するとウィンドウの現在のディスプレイを使います。不明な ID の場合、ウィンドウはそのままです。同じ要求を繰り返しても効果はありません。`desktop.SetFullScreen(cx, false)` はフルスクリーンを解除し、ウィンドウの以前のフレームを復元します。Web では、プレスのハンドラーから開始してください。ディスプレイはブラウザーが選び、`cx.Env().FullScreen()` は Esc を含む開始と終了に追従します。

## ディスプレイ

`cx.Env().Display()` はウィンドウの現在の `core.DisplayInfo` を返し、ウィンドウが別のディスプレイに移動するとバインディングを更新します。`cx.Env().Displays()` はプラットフォームが報告するディスプレイを一覧します。`RefreshRate` と `MaxRefreshRate` は Hz 単位で、利用できないレートは 0 です。iOS はパネルの最大値を報告します。HarmonyOS はウィンドウのディスプレイ、その現在のレート、対応する最大のレートを報告します。Web は現在のスクリーンを報告し、フレームコールバックによる測定値には `RefreshRateEstimated` を付けます。テストでは `nsgotest.Environment` を通じて `Displays` と `DisplayID` を設定します。
