---
title: アプリのアドレス
description: ブラウザの履歴を通じて Web アプリのアドレスを読み書きする。
group: コアコンセプト
order: 34
---

## アドレスを読み書きする

`cx.AppURL()` は `/films/42` のようなアプリのアドレスを読みます。Web ではページの URL なので、再読み込みや共有したリンクで同じビューを開けます。アドレスがどのビューを表示するかはアプリが決めます。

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

- `SetAppURL` はブラウザの現在の履歴を置き換え、`HistoryPush` は新しい履歴を加えます。
- `cx.OnAppURLChange` は戻る、進む、アドレスバーの編集を受け取ります。
- ブラウザの戻るボタンは引き続きモーダルを閉じ、スタックを戻します。

ほかのプラットフォームでは、`AppURL` はアプリを開いた最後のリンクを保持します。

## ディープリンクの配信

`/films/42` のようなパスでは、アプリのデプロイ先を設定し、サーバーがアプリのルートに `index.html` を返すようにします。

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
