---
title: 소개
description: NSGo가 무엇이고, 어디서 실행되며, 어디서 시작하는지.
order: 1
---

NSGo는 Go로 작성된 크로스 플랫폼 네이티브 UI 프레임워크입니다. 앱을 Go로 한 번 작성하면 각 플랫폼이 자체 뷰로 그립니다.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

앱은 Go의 main 패키지입니다. 컴포넌트는 뷰, 텍스트, `ui`의 컨트롤 같은 요소를 반환합니다. 상태는 시그널에 두며, 시그널이 바뀌면 그것을 읽는 부분만 업데이트됩니다. 같은 앱을 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)로 TSX와 Tailwind 클래스로도 작성할 수 있습니다.

## 실행 환경

| 플랫폼 | 그리기 방식 |
| --- | --- |
| iOS와 App Clips | UIKit과 Core Text |
| tvOS | UIKit, 리모컨 포커스로 조작 |
| watchOS | SwiftUI와 Core Graphics |
| Android | Android View |
| macOS | AppKit과 Core Text |
| Windows | Direct2D와 DirectWrite |
| Linux | GTK 4, Pango, Cairo |
| Web | WebAssembly로 다루는 DOM 요소 |
| HarmonyOS(실험적) | ArkUI |
| [미니 프로그램](building/mini-programs.md)(실험적) | WeChat, QQ, Alipay, Douyin의 뷰 |
| [미니 게임](building/mini-games.md)(실험적) | Go가 뷰를 그리는 캔버스 |

모든 타깃은 Go가 설치된 Mac에서 빌드되며, Apple 타깃에는 Xcode도 필요합니다. `nsgo` 도구가 앱을 만들고, 실행하고, 테스트하고, 패키징합니다. 미니 프로그램에서는 `nsgo build`가 큰 WebAssembly 모듈을 서브패키지로 자동 분할해 2 MB 메인 패키지 제한 안에 맞춥니다.

2D 및 3D 게임을 위해서는 [NSGo Game](https://nsgo.dev/game/)이 macOS, iOS, Windows, Linux, Android, 웹, 그리고 위챗 및 도우인 [미니 게임](building/mini-games.md)용 멀티 플랫폼 게임을 Go로 빌드합니다.

Go 엔진이 앱의 상태, 스타일, 레이아웃, 텍스트를 관리합니다. 업데이트마다 변경 사항이 한 묶음이 되고, 얇은 백엔드가 그것을 플랫폼의 뷰에 반영합니다.

## 현황

앞으로의 계획은 [로드맵](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)에 있습니다. NSGo는 [Native Shell](https://github.com/longbridge/nsh)의 설계를 Go로 옮긴 것입니다.

## 어디서 시작하나요

이 순서대로 읽으세요. 각 단계는 그 앞의 단계만 전제합니다.

1. **[설정](getting-started.md)**: `nsgo`를 설치하고, 앱을 만들어 실행합니다.
2. **[할 일 앱](tutorials/todo.md)**: 상태, 리스트, 테스트를 약 10분 안에. 이어서 [메모 앱](tutorials/notes.md)과 [네트워크에서 불러오는 리스트](tutorials/repos.md).
3. **핵심 개념**: 먼저 [컴포넌트와 상태](components.md), [레이아웃](layout.md), [스타일](styles.md). 나머지는 필요할 때.
4. **[컴포넌트](ui.md)**: `ui`의 컨트롤과 라이브 데모. `base`는 같은 컨트롤의 외형 없는 형태로, 컴포넌트 작성자용입니다.
5. **[실행과 디버깅](debugging.md)** 및 **[테스트](testing.md)**.
6. **플랫폼 기능**: [파일](files.md), [네트워킹](networking.md), [알림](notifications.md) 등 앱에 필요할 때.
7. **[빌드와 배포](building/index.md)**: 패키지, 서명, 스토어, 웹.

다른 사람의 앱을 위한 컴포넌트는 [컴포넌트 작성](authoring/index.md), NSGo 자체 개발은 [기여하기](contributing.md)를 보세요. [라이브 데모](https://nsgo.dev/gallery/)에서 모든 컴포넌트를 브라우저로 볼 수 있습니다.

코드 예제의 `cx`는 컴포넌트가 받는 `*core.Scope`입니다. 페이지에서 따로 말하지 않으면 코드 블록은 컴포넌트의 일부입니다.
