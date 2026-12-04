---
title: 네이티브 코드
description: 순수 Go부터 Objective-C, Win32, GTK, Java, DOM까지 각 플랫폼에서 시스템 API를 호출하고, 라이브러리를 함께 배포하고, 자신의 뷰를 표시하는 방법, 또는 앱을 자신의 네이티브 프로젝트에 넣는 방법.
group: 툴체인
order: 23
---

NSGo에는 자체 플러그인 형식이 없습니다. 플랫폼 코드를 작성하기 전에 먼저 NSGo의 API에서 그 서비스를 찾고([플랫폼 서비스](services.md)), 다음으로 그 일을 하는 순수 Go 라이브러리를 찾으세요. 남은 부분은 대상별로 빌드되는 파일에, 그 대상의 Go 프로그램이 닿을 수 있는 수단으로 작성합니다.

| 대상 | 시스템 호출 | 자신의 라이브러리 | 자신의 뷰(`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego와 그 `objc` 패키지 | [`nsgo-natives.yaml`](native-libraries.md)에 선언한 dylib 또는 프레임워크 | `NSView` 또는 `UIView` |
| Windows | `syscall`, COM | `nsgo-natives.yaml`에 선언한 DLL | 자식 창 |
| Linux | purego | `nsgo-natives.yaml`에 선언한 `.so` | `GtkWidget` |
| Android | Java 클래스를 통해 | [`android.classes`](building/configuration.md#android-네이티브-클래스)의 Java | `View` 클래스 |
| 웹 | `syscall/js`, 페이지의 호스트 모듈 | 호스트 모듈이 가져오는 JavaScript | DOM 요소 |
| HarmonyOS, watchOS, 미니 프로그램, 터미널 | 순수 Go만 | — | — |

권한이 아닌 Android 매니페스트 항목이나 NSGo가 쓰지 않는 Apple entitlement처럼 이 방법들로 할 수 없는 것은 앱을 [임베딩](embedding.md)하는 자신의 네이티브 프로젝트가 맡습니다.

## 순수 Go

Go 프로그램은 모든 대상에서 앱의 프로세스에서 실행되고, Android에서는 Java 런타임 옆의 별도 프로세스에서 실행되며, 어느 쪽이든 앱의 네트워크 권한을 가집니다. 표준 라이브러리와 순수 Go 패키지만 쓰는 Go 라이브러리는 NSGo가 몰라도 모든 대상용으로 빌드되므로, 작업이 프로토콜, 파일 형식, 코덱이라면 이런 라이브러리를 우선하세요.

예를 들어 DLNA 컨트롤러는 순수 Go입니다. SSDP의 `M-SEARCH`를 UDP 멀티캐스트로 보내고 응답을 읽어 렌더러를 찾고, HTTP 위의 SOAP 요청으로 제어하며, 재생할 미디어를 `net/http`로 제공할 수 있습니다. 그래도 두 가지 플랫폼 규칙이 적용됩니다.

- iOS와 macOS 15부터는 사용자가 앱의 로컬 네트워크 접근을 허용해야 합니다. 첫 검색 전에 [`core.PermissionLocalNetwork`](permissions.md)를 요청하고 `apple.info`의 `NSLocalNetworkUsageDescription`에 용도를 설명하세요. iOS 앱에서 멀티캐스트를 보내려면 Apple의 `com.apple.developer.networking.multicast` entitlement도 필요한데, 단독 빌드는 아직 이를 쓰지 않습니다. 임베딩 호스트가 자신의 타깃에 추가합니다.
- Android는 앱이 Wi-Fi 멀티캐스트 잠금을 가진 동안에만 멀티캐스트를 전달하는데, Go 프로세스는 이 잠금을 얻을 수 없습니다. `M-SEARCH`에 대한 응답은 유니캐스트로 오므로 잠금이 필요 없습니다. 렌더러 자체의 알림에는 잠금이 필요하며, Java 클래스가 얻을 수 있습니다([Android](#android)).

## 플랫폼 코드

각 대상의 코드는 `cast_darwin.go`, `cast_windows.go`, `cast_android.go`처럼 빌드 태그가 고르는 파일에 두고, 앱이 호출하는 하나의 Go API 뒤에 둡니다. 어떤 대상에서도 앱 코드는 cgo를 쓸 수 없습니다.

앱 자신의 코드는 플랫폼의 메인 스레드가 아니라 엔진의 goroutine에서 실행되므로, 메인 스레드에서만 호출할 수 있는 API는 네이티브 컴포넌트를 거칩니다. 그 팩토리와 메서드는 메인 스레드에서 실행됩니다. `nsgo.Run(root, nsgo.Component(name, factory))`로 등록하고 `core.Native`로 표시하세요. `Props`는 바뀔 때 `SetProp`에 닿고, `Ref.Command`는 `Command`에 닿으며, 컴포넌트가 `NativeContext.Emit`으로 보낸 것은 `OnEvent`에 닿습니다. 보여 줄 것이 없는 컴포넌트는 크기 0으로 둡니다. 대상마다 다른 것은 `View`가 반환하는 값뿐이며, 갤러리의 [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery)는 각 대상에서 슬라이더를 하나씩 만듭니다.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS, tvOS

Objective-C 클래스에는 purego의 `objc` 패키지로 닿습니다. Go 프로그램이 곧 앱의 프로세스입니다.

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

콜백에 필요한 타깃과 델리게이트는 `objc.RegisterClass`로 만듭니다. Swift로만 닿는 기능은 `@_cdecl`로 C 함수를 내보내는 동적 프레임워크를 Xcode로 빌드하고, Go 패키지의 `nsgo-natives.yaml`에서 그 바이너리를 `ios`와 `ios_simulator`(macOS에서는 dylib으로 `macos_arm64`)에 선언한 뒤, 실행 파일 옆 앱의 `Frameworks` 디렉터리에서 `purego.Dlopen`으로 불러옵니다([네이티브 라이브러리](native-libraries.md#패키징-및-로드)).

### Windows

Win32는 `syscall.NewLazyDLL`로, COM은 인터페이스의 vtable로 호출합니다. 컴포넌트의 뷰는 자신의 창 클래스로 `CreateWindowExW`를 써서 만든 자식 창이며, 요소를 따라갑니다. 자신의 DLL은 `nsgo-natives.yaml`의 `windows_x64`와 `windows_arm64`에 두며 실행 파일 옆에서 불러옵니다.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

시스템 라이브러리는 `purego.Dlopen`으로 불러오고 함수는 `purego.RegisterLibFunc`로 연결합니다. NSGo도 GTK 4를 이 방식으로 불러오며, 컴포넌트의 뷰는 `GtkWidget` 포인터입니다. 자신의 라이브러리는 `nsgo-natives.yaml`의 `linux_x64`와 `linux_arm64`에 두며, 그 `linux` 섹션에 필요한 배포판 패키지를 적습니다([Linux 패키지](native-libraries.md#linux-패키지)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go 프로그램은 Java를 직접 호출할 수 없습니다. Java 코드는 Java 런타임이 리플렉션으로 만드는 `View` 하위 클래스로 Go에 닿습니다. 그 Go 컴포넌트의 `View`는 클래스 이름을 반환합니다.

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

- prop은 클래스에서 같은 이름을 가진 인자 하나짜리 `set` 메서드를 호출합니다. `renderer`는 `setRenderer`를 호출합니다. 값은 JSON처럼 전달됩니다.
- `ref.Command("search", []any{5.0})`는 그 인자를 받을 수 있는 공개 메서드 `search`를 호출합니다.
- 클래스가 선언한 각 `setOn…Listener`에는 리스너가 붙고, 그 콜백은 메서드 이름으로 `OnEvent`에 닿으며 인자는 목록이 됩니다. `onFound`는 `[]any{location}`을 가져옵니다.
- 클래스에는 `Context`를 받는 공개 생성자가 있어야 하며, 그 요소가 트리에 있는 동안만 존재합니다.

클래스와 그것이 쓰는 Java 라이브러리를 D8(`--min-api 28`)로 `.dex` 또는 DEX JAR로 컴파일해 `nsgo.yaml`의 `android.classes`에 나열하고, 런타임 외에 필요한 매니페스트 권한은 `android.permissions`에 적습니다. 멀티캐스트 잠금에 필요한 `CHANGE_WIFI_MULTICAST_STATE`는 런타임이 이미 선언합니다. DEX를 준비하려면 Android 툴체인이 필요하지만 앱 빌드에는 필요 없습니다.

```yaml
android:
  classes: [java/cast.jar]
```

[Android 네이티브 예제](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native)는 Go prop을 받는 클래스를 보여 줍니다.

### 웹

앱은 페이지 안의 WebAssembly이므로 `syscall/js`로 브라우저의 API에 닿고, 컴포넌트의 뷰는 DOM 요소입니다. 자신의 JavaScript는 `nsgo.yaml`의 `web.host`가 가리키는 모듈에 둡니다. 그 `createHost(player)`가 `cx.CallHost`와 `cx.PostHost`에 응답하는 호스트를 반환하며, 앱을 임베딩하는 페이지와 같습니다([임베딩](embedding.md#웹)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, 미니 프로그램, 터미널

이 대상들은 앱 자신의 네이티브 컴포넌트를 담지 않고 앱이 선언한 라이브러리도 불러오지 않습니다. NSGo의 API가 다루지 않는 것은 여기서 순수 Go로 작성합니다. 미니 프로그램의 `core.Native`는 `OnError`로 `errors.ErrUnsupported`를 보고합니다.

## 앱을 감싸는 네이티브 프로젝트

단독 빌드로 선언할 수 없는 것이 앱에 필요하면 `-embed`로 빌드해 자신의 Xcode, Gradle, Go 프로젝트나 웹 페이지에 넣으세요. 호스트는 자신의 언어로 네이티브 코드를 쓰고, 각 뷰에 네이티브 컴포넌트를 등록하며, [호스트 채널](embedding.md#호스트-채널)로 앱에 응답합니다. `cx.CallHost`와 `cx.PostHost`는 호스트의 핸들러를 호출하고, `cx.OnHostEvent`는 호스트가 보내는 것을 받습니다. 각 호스트는 [임베딩](embedding.md) 페이지에 있습니다.
