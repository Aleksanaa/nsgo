---
title: 앱 주소
description: 브라우저 기록을 통해 웹 앱의 주소를 읽고 바꿉니다.
group: 핵심 개념
order: 34
---

## 주소 읽고 쓰기

`cx.AppURL()`은 `/films/42` 같은 앱의 주소를 읽습니다. 웹에서는 페이지의 URL이므로 새로고침이나 공유한 링크로 같은 뷰를 열 수 있습니다. 주소가 어떤 뷰를 보여 줄지는 앱이 정합니다.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL`은 브라우저의 현재 기록을 바꾸고, `HistoryPush`는 새 기록을 추가합니다.
- `cx.OnAppURLChange`는 뒤로, 앞으로, 주소창 편집을 받습니다.
- 브라우저의 뒤로 버튼은 여전히 모달을 닫고 스택을 되돌립니다.

다른 플랫폼에서 `AppURL`은 앱을 연 마지막 링크를 기억합니다.

## 딥 링크 제공

`/films/42` 같은 경로에는 앱이 배포된 위치를 설정하고, 서버가 앱 경로에 `index.html`을 주게 합니다.

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
