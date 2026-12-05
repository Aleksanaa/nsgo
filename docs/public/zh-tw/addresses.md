---
title: 應用程式網址
description: 透過瀏覽器歷史讀取和更新 Web 應用程式的地址。
group: 核心概念
order: 34
---

## 讀取和設定地址

`cx.AppURL()` 讀取應用程式的地址，比如 `/films/42`。在 Web 上它就是頁面的 URL，所以重新整理或分享的連結能開啟同一個檢視。地址顯示哪個檢視由應用程式決定。

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // 按應用常規方式顯示錯誤。
            }
        }},
    }}
}
```

- `SetAppURL` 替換瀏覽器的當前記錄；`HistoryPush` 新增一條記錄。
- `cx.OnAppURLChange` 接收後退、前進和位址列的修改。
- 瀏覽器的後退按鈕仍然會關閉模態框、彈出頁面。

在其他平台上，`AppURL` 儲存開啟應用程式的最後一個連結。

## 支援深層連結

對於 `/films/42` 這樣的路徑，設定應用程式的部署位置，並讓伺服器對應用程式路由返回 `index.html`：

```yaml
web:
  base: /        # 部署在該子目錄下時設為 /my-app/
```
