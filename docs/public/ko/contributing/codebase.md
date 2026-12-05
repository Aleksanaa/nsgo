---
title: 코드베이스
description: NSGo의 각 부분이 어디 있는지와, 그 이유를 설명하는 문서.
group: 기여하기
order: 111
---

NSGo는 하나의 Go 모듈입니다. 앱은 위에서 패키지를 임포트하고, 각 플랫폼의 백엔드는 맨 아래에서 변경을 네이티브 뷰로 바꿉니다.

## 패키지

| 패키지 | 내용 |
| --- | --- |
| `nsgo`(루트) | `nsgo.Run`과 `nsgo.NewView` |
| `core` | 앱의 API: 요소, 스타일, 시그널, 서비스, 레이아웃과 텍스트 |
| `base` | 스타일 없는 컴포넌트 |
| `ui` | 외형이 있는 `base` 컴포넌트 |
| `mobile`, `desktop` | 휴대폰만, 데스크톱만 있는 것 |
| `nsgotest` | 사용자처럼 조작하는 테스트 |
| `internal/engine`, `internal/driver`, `internal/layout` | 엔진, 마운트 프로토콜, 레이아웃 |
| `internal/platform/<target>` | 한 타깃의 백엔드 |
| `cmd/nsgo` | `nsgo` 도구 |
| `examples/` | 갤러리와 다른 예제 |

패키지는 아래로만 임포트하며, `internal/moduletest/layering_test.go`가 확인합니다.

## 설계 문서

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md)는 패키지, 스레드, 데이터 흐름을 그리고 `docs/architecture/`의 주제를 나열합니다. 바꾸려는 부분의 주제를 먼저 읽으세요.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md)에는 모든 변경이 따르는 규칙이 있습니다. 주요한 것:

- 각 API의 자리는 하나: `core`, `base`, `ui`, `mobile`, `desktop`.
- `base`는 외형이 없고, `ui` 컴포넌트는 외형이 있는 `base`입니다.
- `core`와 `base`는 기기에 따라 혼자 아무것도 바꾸지 않습니다.
- 네이티브 뷰로, 모든 플랫폼에서 같게. 한 플랫폼에 있는 것은 다른 플랫폼이 흉내 냅니다.
- C를 손으로 쓰지 않으며, 빌드에는 macOS, Xcode, Go만 필요합니다.

부족한 것은 [로드맵](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)에 있습니다.
