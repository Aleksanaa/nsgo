---
title: 应用地址
description: 通过浏览器历史读取和更新 Web 应用的地址。
group: 核心概念
order: 34
---

## 读取和设置地址

`cx.AppURL()` 读取应用的地址，比如 `/films/42`。在 Web 上它就是页面的 URL，所以刷新或分享的链接能打开同一个视图。地址显示哪个视图由应用决定。

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // 按应用常规方式显示错误。
            }
        }},
    }}
}
```

- `SetAppURL` 替换浏览器的当前记录；`HistoryPush` 新增一条记录。
- `cx.OnAppURLChange` 接收后退、前进和地址栏的修改。
- 浏览器的后退按钮仍然会关闭模态框、弹出页面。

在其他平台上，`AppURL` 保存打开应用的最后一个链接。

## 支持深层链接

对于 `/films/42` 这样的路径，设置应用的部署位置，并让服务器对应用路由返回 `index.html`：

```yaml
web:
  base: /        # 部署在该子目录下时设为 /my-app/
```
