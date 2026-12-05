---
title: 다른 프레임워크와 비교
description: NSH, MyGo 등 다른 UI 프레임워크 사이에서 NSGo의 위치와 포기한 것.
order: 2
---

NSGo는 세 가지를 선택했습니다. 앱은 Go로 작성하고, 각 플랫폼이 자체 뷰로 그리며, 하나의 코드베이스로 휴대폰, 데스크톱, 웹을 다룹니다.

## 한눈에 보기

| 프레임워크 | 언어 | 렌더링 방식 | 대상 플랫폼 |
| --- | --- | --- | --- |
| NSGo | Go; TSX ([NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)) | 각 플랫폼의 네이티브 뷰 | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, 웹; HarmonyOS, 미니 프로그램, 미니 게임(실험적) |
| [NSH](https://nsh.dev) | Rust, TSX | 각 플랫폼의 네이티브 뷰 | iOS, Android, macOS, Windows, Linux, 웹, GPUI 앱, 터미널; 커뮤니티 플랫폼을 통한 HarmonyOS 및 위챗 미니 프로그램 |
| [MyGo](https://github.com/egoist/mygo) | Go, 웹 페이지 | 자체 GPU 렌더러 또는 시스템 웹뷰 | macOS, Windows, Linux, 웹 |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | 자체 렌더러 | 데스크톱, 휴대폰, 웹 |
| [Wails](https://wails.io) | Go, 웹 페이지 | 시스템 웹뷰 | 데스크톱 |
| [Flutter](https://flutter.dev) | Dart | 자체 렌더러 | 휴대폰, 데스크톱, 웹 |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | 자체 렌더러; Android의 Compose | 휴대폰, 데스크톱, 웹 |
| [React Native](https://reactnative.dev) | JavaScript, TSX | 각 플랫폼의 네이티브 뷰 | iOS, Android; 커뮤니티 플랫폼을 통한 기타 플랫폼 |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | 각 플랫폼의 컨트롤 | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | 자체 렌더러 | 데스크톱, 휴대폰, 웹 |
| [Qt](https://www.qt.io) | C++, QML | 자체 렌더러 | 데스크톱, 휴대폰, 임베디드 기기 |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | 웹 페이지; Tauri는 Rust | 번들된 Chromium; Tauri는 시스템 웹뷰 | 데스크톱; Tauri는 휴대폰 포함 |

## 강점

- **네이티브 뷰**: 텍스트, 입력, 선택, 스크롤, 접근성, 메뉴가 플랫폼의 것입니다.
- **작고 빠름**: [벤치마크](https://nsgo.dev/benchmarks/)에서 카운터 앱은 데스크톱에서 약 8 MB로 패키징되고 가장 빨리 시작합니다.
- **Go뿐**: C도, cgo도, JavaScript 엔진도 없습니다.
- **Mac 한 대로 모든 플랫폼**: Go와 Xcode로 모든 타깃을 빌드하며, Android SDK나 Windows 툴체인이 필요 없습니다.
- **명령 하나로 모든 릴리스 파일**: 서명된 설치 프로그램, 스토어 패키지, [업데이트](building/publishing.md#업데이트)([빌드](building/index.md)).
- 기존 iOS, Android, 데스크톱, 웹 앱에 **임베드 가능**([임베딩](embedding.md)).
- **빠른 반복**: 저장하면 앱이 다시 빌드되고 재시작됩니다([실행과 디버깅](debugging.md)).
- **하나의 테스트 세트**가 사용자처럼 조작하며, 창 없이 또는 각 플랫폼에서 실행됩니다([테스트](testing.md)).
- **기본 제공**: [지역화](localization.md), [Go로 쓰는 셰이더](canvas.md#셰이더), [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)를 통한 TSX.

## 약점

- **초기 단계**: API가 아직 안정되지 않았습니다. [로드맵](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)을 보세요.
- **작은 생태계**: 컴포넌트, 예제, 답변이 적습니다.
- **플랫폼마다 조금씩 다름**은 네이티브 뷰의 특성이므로 각 플랫폼에서 앱을 확인하세요.
- **TSX는 인터프리터로 실행**되어 React Native나 Electron의 엔진보다 느립니다.

## NSH

NSGo는 NSH의 설계를 옮긴 것입니다([현황](index.md#현황)).

- **NSGo를 선택**: Rust나 TSX 대신 Go로 쓰고 싶을 때, Mac 한 대로 모두 빌드하고 싶을 때, 또는 NSGo가 더한 것(Go 셰이더, 아이콘, 터미널, 창, 트레이 아이콘, 스타일이 있는 `ui`)이 필요할 때.
- **NSH를 선택**: 더 성숙한 프로젝트, GPUI 백엔드, 32비트 Android가 필요할 때.

## MyGo

둘 다 cgo 없는 Go입니다. MyGo는 매 프레임 GPU에서 자체 UI를 그리고, NSGo는 네이티브 뷰를 업데이트합니다.

- **MyGo를 선택**: 모든 데스크톱에서 똑같아 보이는 앱이나 Go를 호출하는 웹 페이지 창이 필요할 때.
- **NSGo를 선택**: 휴대폰도 다루고 네이티브 텍스트, 입력, 접근성이 필요할 때.

## 기타

- **Fyne과 Gio**(Go)는 모든 것을 직접 그리며 네이티브처럼 보이지 않습니다.
- **Wails**(Go)는 시스템 웹 뷰에서 웹 페이지를 보여 주며 데스크톱 전용입니다.
- **Flutter와 Compose Multiplatform**은 모든 픽셀을 그립니다. 성숙하고 어디서나 같지만 네이티브는 아닙니다.
- **React Native**도 네이티브 뷰를 구동하며 생태계가 가장 크지만, 휴대폰과 JavaScript 중심입니다.
- **.NET MAUI**는 네이티브 컨트롤을 C#으로 감싸며 Linux와 웹을 지원하지 않습니다. **Avalonia**는 직접 그립니다.
- **Qt**는 성숙하고 임베디드 기기까지 가며 C++나 QML로 씁니다.
- **Electron과 Tauri**는 웹 페이지를 보여 주며, 메모리와 웹 같은 느낌이라는 대가가 있습니다.

## 선택하기

하나의 Go 코드베이스로 휴대폰, 데스크톱, 웹의 네이티브 앱을 만들고 싶고 초기 프로젝트여도 괜찮다면 NSGo를 고르세요. 안정된 API로 곧 출시해야 한다면 성숙한 프레임워크를 고르세요. 휴대폰은 Flutter나 React Native, 데스크톱은 Wails나 Tauri입니다.
