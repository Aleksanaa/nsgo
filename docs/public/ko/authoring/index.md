---
title: 컴포넌트 작성
description: NSGo의 base와 ui처럼, 다른 사람의 앱에서 쓰는 컴포넌트를 만듭니다.
group: 컴포넌트 작성
order: 100
---

이 페이지들은 앱이 Go 패키지로 임포트하는 컴포넌트 라이브러리, 디자인 시스템, 복잡한 뷰의 작성자를 위한 것입니다. 먼저 [컴포넌트와 상태](../components.md)와 [스타일과 테마](../styles.md)를 읽으세요.

## 컴포넌트

컴포넌트는 `Render` 메서드가 있는 타입입니다. 앱은 필드를 비워 두는 일이 많으니 각 필드의 0값을 흔한 경우로 만드세요.

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

앱은 다른 요소처럼 씁니다: `chips.Chip{Text: "New"}`.

## 동작과 외형

NSGo는 각 컨트롤을 두 층으로 나누며, 라이브러리도 그렇게 할 수 있습니다.

- **스타일 없는** 컴포넌트는 누름, 키보드, 포커스, 접근성을 맡고, 각 부분의 스타일은 앱에서 받습니다. `base.Switch`처럼요([부분과 상태](parts.md)).
- **스타일 있는** 컴포넌트는 그것을 감싸 테마에서 스타일만 고릅니다. `ui.Switch`처럼요([외형과 테마](looks.md)).

배지처럼 동작이 없는 컴포넌트는 스타일 있는 것만 만들어도 됩니다.

## 패키지

- 컴포넌트 하나에 파일 하나, 이름은 컴포넌트에서(`chip.go`).
- 복잡한 컴포넌트는 자기 패키지를 갖고, API에서 이름을 뺍니다. `base/dock`의 `dock.Area`처럼요.
- 문구는 패키지의 `locales/`에 둡니다([문구, 테스트, 게시](shipping.md)).
- 기기에 따라 혼자 무언가를 바꾸지 마세요. 휴대폰용 크기는 앱이 정하는 필드입니다.
