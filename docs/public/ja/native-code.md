---
title: ネイティブコード
description: 純粋な Go から Objective-C、Win32、GTK、Java、DOM まで、各プラットフォームでシステム API を呼び、ライブラリを同梱し、独自のビューを表示する方法と、アプリを独自のネイティブプロジェクトに入れる方法。
group: ツールチェーン
order: 23
---

NSGo には独自のプラグイン形式はありません。プラットフォームのコードを書く前に、まず NSGo の API からそのサービスを探し（[プラットフォームサービス](services.md)）、次にそれを行う純粋な Go のライブラリを探します。残ったものは、ターゲットごとにビルドされるファイルに書き、そのターゲットの Go プログラムが届く手段で実装します。

| ターゲット | システム呼び出し | 独自のライブラリ | 独自のビュー（`core.Native`） |
| --- | --- | --- | --- |
| macOS、iOS、tvOS | purego とその `objc` パッケージ | [`nsgo-natives.yaml`](native-libraries.md) に宣言した dylib またはフレームワーク | `NSView` または `UIView` |
| Windows | `syscall`、COM | `nsgo-natives.yaml` に宣言した DLL | 子ウィンドウ |
| Linux | purego | `nsgo-natives.yaml` に宣言した `.so` | `GtkWidget` |
| Android | Java クラス経由 | [`android.classes`](building/configuration.md#android-ネイティブクラス) の Java | `View` クラス |
| Web | `syscall/js`、ページのホストモジュール | ホストモジュールが読み込む JavaScript | DOM 要素 |
| HarmonyOS、watchOS、ミニプログラム、ターミナル | 純粋な Go のみ | — | — |

権限以外の Android マニフェスト項目や NSGo が書かない Apple の entitlement のように、どの方法でもできないことは、アプリを[組み込む](embedding.md)独自のネイティブプロジェクトの役目です。

## 純粋な Go

Go プログラムはどのターゲットでもアプリのプロセスで動き、Android では Java ランタイムの隣の専用プロセスで動きます。どちらでもアプリのネットワーク権限を持ちます。標準ライブラリと純粋な Go パッケージだけを使う Go ライブラリは、NSGo が関知しなくてもすべてのターゲット向けにビルドできるので、プロトコル、ファイル形式、コーデックの処理ではこれを優先してください。

たとえば DLNA コントローラーは純粋な Go で書けます。SSDP の `M-SEARCH` を UDP マルチキャストで送って応答を読むことでレンダラーを見つけ、HTTP 上の SOAP リクエストで操作し、再生するメディアを `net/http` で配信できます。それでも次の 2 つのプラットフォームの規則があります。

- iOS と macOS 15 以降では、ユーザーがアプリのローカルネットワークへのアクセスを許可する必要があります。最初の検索の前に [`core.PermissionLocalNetwork`](permissions.md) を要求し、`apple.info` の `NSLocalNetworkUsageDescription` で用途を説明します。iOS アプリからマルチキャストを送るには Apple の `com.apple.developer.networking.multicast` entitlement も必要ですが、単体ビルドはまだこれを書きません。組み込みホストが自分のターゲットに追加します。
- Android は、アプリが Wi-Fi のマルチキャストロックを持っている間だけマルチキャストを届けますが、Go プロセスはこのロックを取得できません。`M-SEARCH` への応答はユニキャストで届くのでロックは不要です。レンダラー自身のアナウンスにはロックが必要で、Java クラスで取得できます（[Android](#android)）。

## プラットフォームのコード

各ターゲットのコードは、`cast_darwin.go`、`cast_windows.go`、`cast_android.go` のようにビルドタグで選ばれるファイルに置き、アプリが呼ぶ 1 つの Go API の背後に隠します。どのターゲットでもアプリのコードは cgo を使えません。

アプリ自身のコードはプラットフォームのメインスレッドではなくエンジンの goroutine で動くので、メインスレッドからしか呼べない API はネイティブコンポーネントを通します。そのファクトリとメソッドはメインスレッドで動きます。`nsgo.Run(root, nsgo.Component(name, factory))` で登録し、`core.Native` で表示します。`Props` は変わったときに `SetProp` に届き、`Ref.Command` は `Command` に届き、コンポーネントが `NativeContext.Emit` で送ったものは `OnEvent` に届きます。表示するものがないコンポーネントはサイズ 0 にします。ターゲットごとに違うのは `View` が返すものだけで、ギャラリーの [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) は各ターゲットでスライダーを 1 つずつ作っています。

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS、iOS、tvOS

Objective-C のクラスには purego の `objc` パッケージで届きます。Go プログラムがアプリのプロセスです。

```go
//go:build darwin

import "github.com/ebitengine/purego/objc"

var sel = objc.RegisterName

func newLabel(cx *core.NativeContext) core.NativeComponent {
	view := objc.ID(objc.GetClass("UILabel")).Send(sel("new")) // NSTextField on macOS
	cx.SetSize(core.Size{Width: 220, Height: 28})
	return &label{view: view, cx: cx} // View returns view
}
```

コールバックに必要なターゲットやデリゲートは `objc.RegisterClass` で作ります。Swift でしか届かないものは、`@_cdecl` で C 関数をエクスポートする動的フレームワークを Xcode でビルドし、Go パッケージの `nsgo-natives.yaml` でそのバイナリを `ios` と `ios_simulator`（macOS では dylib として `macos_arm64`）に宣言して、実行ファイルの隣にあるアプリの `Frameworks` ディレクトリから `purego.Dlopen` で読み込みます（[ネイティブライブラリ](native-libraries.md#パッケージ化と読み込み)）。

### Windows

Win32 は `syscall.NewLazyDLL` で、COM はインターフェースの vtable で呼びます。コンポーネントのビューは、独自のウィンドウクラスで `CreateWindowExW` によって作る子ウィンドウで、要素に追従します。独自の DLL は `nsgo-natives.yaml` の `windows_x64` と `windows_arm64` に置き、実行ファイルの隣から読み込まれます。

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

システムライブラリは `purego.Dlopen` で読み込み、関数を `purego.RegisterLibFunc` で結び付けます。NSGo 自身も GTK 4 をこの方法で読み込んでおり、コンポーネントのビューは `GtkWidget` のポインタです。独自のライブラリは `nsgo-natives.yaml` の `linux_x64` と `linux_arm64` に置き、その `linux` セクションで必要なディストリビューションのパッケージを指定します（[Linux パッケージ](native-libraries.md#linux-パッケージ)）。

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go プログラムは Java を直接呼べません。Java のコードは、Java ランタイムがリフレクションで作る `View` のサブクラスとして Go に届きます。その Go コンポーネントの `View` はクラス名を返します。

```java
package com.example.cast;

public final class CastView extends android.view.View {
	public interface OnFoundListener { void onFound(String location); }

	public CastView(android.content.Context context) { super(context); }

	public void setOnFoundListener(OnFoundListener l) { /* keep it, call it */ }
	public void setRenderer(String location) { /* a prop */ }
	public void search(double seconds) { /* a command */ }
}
```

```go
//go:build android

type castView struct{}

func (castView) View() any           { return "com.example.cast.CastView" }
func (castView) SetProp(string, any) {}
func (castView) Command(string, any) {}
func (castView) Close()              {}
```

- prop は、クラスにある同じ名前の 1 引数の `set` メソッドを呼びます。`renderer` なら `setRenderer` です。値は JSON と同じように渡ります。
- `ref.Command("search", []any{5.0})` は、引数を受け取れる公開メソッド `search` を呼びます。
- クラスが宣言する各 `setOn…Listener` にはリスナーが設定され、そのコールバックはメソッド名で `OnEvent` に届き、引数はリストになります。`onFound` なら `[]any{location}` です。
- クラスには `Context` を受け取る公開コンストラクタが必要で、その要素がツリーにある間だけ存在します。

クラスとそれが使う Java ライブラリを D8（`--min-api 28`）で `.dex` または DEX JAR にコンパイルし、`nsgo.yaml` の `android.classes` に列挙します。ランタイム以外に必要なマニフェスト権限は `android.permissions` に書きます。マルチキャストロックに必要な `CHANGE_WIFI_MULTICAST_STATE` はランタイムがすでに宣言しています。DEX の準備には Android のツールチェーンが必要ですが、アプリのビルドには不要です。

```yaml
android:
  classes: [java/cast.jar]
```

[Android ネイティブの例](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native)は、Go の prop を持つクラスを示しています。

### Web

アプリはページ内の WebAssembly なので、`syscall/js` でブラウザの API に届き、コンポーネントのビューは DOM 要素です。独自の JavaScript は `nsgo.yaml` の `web.host` が指すモジュールに書きます。その `createHost(player)` が、`cx.CallHost` と `cx.PostHost` に応えるホストを返します。アプリを組み込むページと同じです（[組み込み](embedding.md#web)）。

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS、watchOS、ミニプログラム、ターミナル

これらのターゲットは、アプリ独自のネイティブコンポーネントを載せず、アプリが宣言するライブラリも読み込みません。NSGo の API がカバーしないものは、ここでは純粋な Go で書きます。ミニプログラムの `core.Native` は `OnError` で `errors.ErrUnsupported` を報告します。

## アプリを包むネイティブプロジェクト

単体ビルドでは宣言できないものがアプリに必要なときは、`-embed` でビルドし、独自の Xcode、Gradle、Go のプロジェクトや Web ページに入れます。ホストは自分の言語でネイティブコードを書き、各ビューにネイティブコンポーネントを登録し、[ホストチャネル](embedding.md#ホストチャネル)でアプリに応えます。`cx.CallHost` と `cx.PostHost` はホストのハンドラを呼び、`cx.OnHostEvent` はホストが送るものを受け取ります。各ホストは[組み込み](embedding.md)のページにあります。
