---
title: 문구, 테스트, 게시
description: 컴포넌트의 문구를 번역하고, 사용자처럼 테스트하고, 다른 앱에 제공합니다.
group: 컴포넌트 작성
order: 104
---

## 문구

컴포넌트는 스크린 리더 레이블 같은 문구를 문자열 리터럴이 아니라 패키지의 카탈로그로 말합니다.

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales`는 메시지마다 함수를 씁니다. `locales.Clear(cx)`는 앱의 언어로 말합니다. 앱이 Go만으로 빌드되도록 `catalog_gen.go`를 커밋하고, 번역하는 언어마다 파일을 더하세요. 앱은 다른 언어를 보탤 수 있습니다([NSGo 자체의 문구](../localization.md#nsgo-자체의-문구)).

## 테스트

컴포넌트를 작은 루트에 올리고 역할과 텍스트로 씁니다.

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

라이브러리 루트에서 `nsgo test`는 모든 패키지를 테스트하고, `-target macos`는 창에서 같은 것을 실행합니다. 하드코딩한 색과 문구를 찾도록 두 외형과 `-lang en-XA`로 시험하세요.

## 게시

라이브러리는 Go 모듈이며, 앱은 `nsgo add <module>`로 추가합니다. 자기 외형이 있는 앱이 스타일을 임포트하지 않도록 스타일 없는 것과 있는 것은 다른 패키지에 두세요.

`nsgo add <name>`으로 찾을 수 있게 NSGo 인덱스에 올리려면 [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml)에 추가하는 풀 리퀘스트를 엽니다. 태그된 릴리스, 리디렉션 없는 모듈 경로, 앱을 NSGo 정식 릴리스에 머물게 하는 의존성, SPDX 라이선스가 필요합니다. 매주 워크플로가 모든 항목을 확인합니다. 팀은 자신의 [레지스트리](../libraries.md#사용자-정의-레지스트리)도 운영할 수 있습니다.

### 모듈 매니페스트

`go.mod` 옆의 선택 사항 `nsgo-module.yaml`은 앱이 알아야 할 것을 `nsgo add`와 `nsgo check`에 알립니다.

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: 앱이 임포트하는 패키지. `nsgo add`가 임포트 문을 보여 줍니다.
- `targets`: 라이브러리가 동작하는 타깃. `nsgo check`는 다른 타깃에서 경고합니다.
- `notes`: `nsgo add`가 보여 주는 일반 텍스트. 라이선스 의무 등.
- `components`: 앱이 [복사](../copying-components.md)할 수 있는 패키지.

### 복사 가능한 컴포넌트

`nsgo check`는 선언된 각 컴포넌트를 `nsgo add`가 복사하는 규칙으로 확인합니다.

- **파일**: 루트와 `locales/`의 Go, 카탈로그, 이미지, 글꼴, 소리, 라이선스, README. 어셈블리, C, WebAssembly, 중첩 모듈은 안 됩니다.
- **한도**: 파일 256개, 하나에 1 MiB, 합계 4 MiB, 텍스트는 UTF-8.
- **Go**: cgo 없음, 복사본이 닿지 못하는 `internal` 임포트 없음, `locales/`의 `go tool nsgo i18n` 외의 `//go:generate` 없음.
- **표시되는 것**(`nsgo add -y`가 거부): 보이지 않는 제어 문자, ASCII가 아닌 식별자, `unsafe`, `syscall`, `purego`, `os/exec`, `plugin` 임포트.
